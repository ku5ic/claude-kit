package bashguard

import (
	"slices"
	"strings"
)

// Word is one shell word: Value has quotes removed and escapes resolved,
// with expansions left as their source text ("$HOME/x", "$(kit scratch-dir)").
// Raw is the source.
type Word struct {
	Value string
	Raw   string
	end   int // source offset just past the word
	// literal is whether the shell passes the word as written: no
	// expansion, brace list, or glob character in any part.
	literal bool
}

// values is each word's Value.
func values(words []Word) []string {
	out := make([]string, 0, len(words))
	for _, w := range words {
		out = append(out, w.Value)
	}
	return out
}

// Redir is an output redirect, its operator and target word.
type Redir struct {
	Op     string
	Target Word
}

// Call is one simple command of a pipeline.
type Call struct {
	Assigns []string // leading VAR=value words, the value's quotes removed
	// appends are the names Assigns adds to with +=, each listed there as if
	// it were set to what it adds.
	appends []string
	// defines is the names of the function whose body the call starts, and body
	// that body's source.
	defines []string
	body    string
	// plainValues are the source spans of Assigns' values the shell takes
	// as written.
	plainValues [][2]int
	Words       []Word
	Redirs      []Redir
	Inputs      []Word // < redirect sources
	// Heredocs are the raw bodies of this command's here-documents and
	// here-strings.
	Heredocs []string
	// builtHere is true when an expansion builds one of those, and otherFD
	// when a redirect reads into or from another descriptor.
	builtHere, otherFD bool
	// Exports are the names an export declares, with a value or without.
	Exports []string
	// unexports are the names an export -n or a declare +x takes back.
	unexports []string
	// owns are the names a local, declare, or typeset makes a function's own,
	// and locals those of them it gives no value.
	owns, locals []string
	// decl is true for an export, declare, local, typeset, or readonly, which
	// expands every value before it sets one.
	decl bool
	// declOpaque is true for a declaration that can set a name its words
	// don't spell: a nameref (-n), an integer (-i), whose value is
	// arithmetic, or a word that isn't a plain flag, name, or NAME=value.
	declOpaque bool
	start      int // source offset of the first word
	end        int // source offset where the command and its redirects end
	// shellString is true when a POSIX shell's literal -c string was parsed
	// as commands (shellCString).
	shellString bool
	// env is set on a call the parser adds: what a child process's own
	// environment changes, before anything the child runs.
	env *envChange
	// takes is set on a call the parser adds as a for loop starts: its
	// variable, and the words it takes.
	takes *loopVar
}

// loopVar is a for loop's variable and the words it takes in turn.
type loopVar struct {
	name  string
	words []Word
}

// runsWith is each NAME=value c's command runs with: the call's own, and any
// that a wrapper such as env takes.
func (c Call) runsWith() []string {
	before := values(c.Words[:lead(c.Words)])
	return append(slices.Clone(c.Assigns), slices.DeleteFunc(before, func(w string) bool { return !assignment.MatchString(w) })...)
}

// Segment is one pipeline: the commands between &&, ||, ;, &, or a newline.
type Segment struct {
	Calls []Call
	// sides is how many commands the pipeline joins, a compound one, which
	// isn't in Calls, included. endsNested is one that ends in a compound.
	sides      int
	endsNested bool
	// adrift is one that source runs from a heredoc, where the guard can't
	// tell this shell from a child of it.
	adrift bool
	// flows are the pipelines that end with this segment, each with the
	// calls inside its compound sides.
	flows [][]staged
	end   int // source offset where the pipeline ends
	src   string
	// subshell is a pipeline inside ( ), $( ), backticks, <( ), a
	// backgrounded statement, or a -c string: a cd there moves nothing after
	// the subshell. scopes are the ids of the subshells holding it,
	// outermost first, so a walk can tell where that subshell ends.
	subshell bool
	scopes   []int
	// conditional is a pipeline that may not run: on the right of && or
	// ||, or inside a compound command.
	conditional bool
	// skippable is a pipeline that may not run though nothing before it
	// failed: on the right of ||, or inside a compound but ( ) and { }.
	skippable bool
	// gated is a pipeline a condition decides: on the right of && or ||, or
	// inside a compound but ( ) and { }, all within its own subshell.
	gated bool
	// fn is the outermost function whose body holds the pipeline, 0 for none:
	// the body runs at a call, so what comes after it may be in effect.
	fn int
	// blocks are the ids of the blocks holding the pipeline, outermost first:
	// each subshell, branch, loop body, function body, and right of an && or
	// ||. One in a block runs only after every earlier one in the blocks
	// around it did.
	blocks []int
	// loop is the outermost for, while, until, or repeat loop holding the
	// pipeline, 0 for none: its body reruns, so an assignment anywhere in
	// it may be in effect.
	loop int
	// loopWords is each for variable of that loop, or of one nested in it,
	// and the literal words it takes.
	loopWords map[string][]string
	// forVars are the variables of the for loops holding the pipeline.
	forVars []string
	// shell is the subshell that is a process of its own, such as sh -c, and
	// holds the pipeline, the innermost one; 0 for none. It has only the
	// variables the command exports.
	shell int
}

// piped is whether a cd or assignment in s may move this shell or a child of
// it: s joins more than one command, or is adrift.
func (s Segment) piped() bool { return s.sides > 1 || s.adrift }

// scope is the id of the innermost subshell holding s, 0 for none.
func (s Segment) scope() int {
	if len(s.scopes) == 0 {
		return 0
	}
	return s.scopes[len(s.scopes)-1]
}

// Rest is the normalized source text after call's word, to the end of that
// call and its redirects: what the per-command regexes match on, so a later
// command of the pipeline (| grep -- delete) never reads as this one's
// words. A word index past the end means the text after the whole call.
func (s Segment) Rest(call, word int) string {
	c := s.Calls[call]
	start := c.start
	switch {
	case word < len(c.Words):
		start = c.Words[word].end
	case len(c.Words) > 0:
		start = c.Words[len(c.Words)-1].end
	}
	if start >= c.end || c.end > len(s.src) {
		return ""
	}
	return normalize(s.src[start:c.end])
}

// normalize turns tabs into spaces and squeezes runs of spaces, so every
// rule matches one spacing.
func normalize(s string) string {
	s = strings.ReplaceAll(s, "\t", " ")
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return s
}

// shells are the POSIX-family shells: a heredoc body fed to one is a
// script, and -c runs its string.
var shells = nameSet("sh", "bash", "rbash", "zsh", "dash", "ash", "hush", "ksh", "mksh", "yash")

// runsC is true when name's -c runs a string: every shell, and fish, which
// isn't in shells because its heredoc bodies don't parse as POSIX.
func runsC(name string) bool { return shells[name] || name == "fish" }
