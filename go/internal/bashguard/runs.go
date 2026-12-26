package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/ku5ic/claude-kit/go/internal/classify"
)

// runs blocks what a find -exec, xargs, or fd -x runs where the rules block
// that command typed alone. An ask in it is dropped, so it passes as if
// unread.
func (c *command) runs() error {
	for _, r := range runsOf(c.name, c.args) {
		if err := c.run(r.words, c.appends(values(r.options), values(r.words))); err != nil {
			return err
		}
	}
	return nil
}

// execRun is a command that a find, xargs, or fd runs, and the words before it.
type execRun struct{ options, words []Word }

// runsOf is each command that name, a find, xargs, or fd, runs with args; none
// for any other name.
func runsOf(name string, args []Word) []execRun {
	if name == "fd" || name == "fdfind" {
		args = execSplit(args)
	}
	spans := classify.ExecSpans(append([]string{name}, values(args)...))
	out := make([]execRun, 0, len(spans))
	for _, span := range spans {
		// The spans count the name as word 0.
		out = append(out, execRun{args[:span.From-1], args[span.From-1 : span.To-1]})
	}
	return out
}

// runsOthers is whether some call in segs is a find, xargs, or fd that runs a
// command.
func runsOthers(segs []Segment) bool {
	return slices.ContainsFunc(segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.Calls, func(call Call) bool {
			i := lead(call.Words)
			return i < len(call.Words) && len(runsOf(commandName(call.Words[i].Value), call.Words[i+1:])) > 0
		})
	})
}

// reparse is words, a command another one runs, as its source and that parsed.
// ok is false for a shell's -c string that isn't literal.
func reparse(words []Word, shell string) (cmd string, p *collector, ok bool) {
	i := lead(words)
	if i >= len(words) {
		return "", nil, false
	}
	args := values(words[i+1:])
	if wrap, _ := shellMode(args); wrap && runsC(commandName(words[i].Value)) {
		// sh -c '...' _ {}: the string's $1 is whatever file is found, so
		// the words after it say nothing.
		at := cString(args)
		if at < 0 || !shells[commandName(words[i].Value)] || !words[i+1+at].literal {
			return "", nil, false
		}
		words = words[:i+1+at+1]
	}
	raw := make([]string, 0, len(words))
	for _, w := range words {
		raw = append(raw, w.Raw)
	}
	cmd = strings.Join(raw, " ")
	// The outer command's parse already listed what the words substitute.
	p = &collector{lang: shellLang(shell), skipSubst: true}
	p.parse(cmd, 0)
	return cmd, p, true
}

// fdExecAttached is fd's option to run a command with that command in the
// same word: --exec=cmd, --exec-batch=cmd, -x=cmd, -xcmd, or -Hxcmd.
var fdExecAttached = regexp.MustCompile(`^(?:(--exec|--exec-batch)=|(-[HIsigaLpFlqu01]*[xX])=?)(.+)$`)

// execSplit is fd's args with each fdExecAttached word split in two, so its
// command starts the one fd runs. The split reads the word's value, and a
// literal command is quoted again for the parse that reads it.
func execSplit(args []Word) []Word {
	var out []Word
	for _, w := range args {
		m := fdExecAttached.FindStringSubmatch(w.Value)
		if m == nil {
			out = append(out, w)
			continue
		}
		opt, cmd := m[1]+m[2], m[3]
		raw := cmd
		if quoted, err := syntax.Quote(cmd, syntax.LangBash); err == nil && w.literal {
			raw = quoted
		}
		out = append(out, Word{Value: opt, Raw: opt, literal: true}, Word{Value: cmd, Raw: raw, literal: w.literal})
	}
	return out
}

// appends is whether c, run with options and then cmd, adds a word to cmd
// when it runs it: fd always, find where cmd has a {}, and xargs unless an
// option puts the input in place of a marker.
func (c *command) appends(options, cmd []string) bool {
	switch c.name {
	case "find":
		return slices.Contains(cmd, "{}")
	case "xargs":
		return !slices.ContainsFunc(options, replaces)
	}
	return true
}

// replaces is whether xargs option opt puts the input in place of a marker:
// -I, -J, GNU's -i, and --replace, or a prefix of it.
func replaces(opt string) bool {
	if name, _, _ := strings.Cut(opt, "="); strings.HasPrefix(name, "--") {
		return len(name) > 2 && strings.HasPrefix("--replace", name)
	}
	i := strings.IndexAny(opt, "i"+classify.XargsValueLetters)
	return strings.HasPrefix(opt, "-") && i > 0 && strings.ContainsRune("IJi", rune(opt[i]))
}

// run checks words, a command c runs, in a state of its own: what it sets
// or moves stays in a child process. partial is whether c adds words to it
// when it runs.
func (c *command) run(words []Word, partial bool) error {
	i := lead(words)
	if i >= len(words) {
		return nil
	}
	name, args := commandName(words[i].Value), values(words[i+1:])
	switch {
	case name == "rm" && c.name == "find":
		return c.block("find -exec rm", "find-exec-rm")
	case name == "rm" && c.name == "xargs" && slices.ContainsFunc(args, func(v string) bool { return rmFlag(v, "rRfF") }):
		return c.block(xargsRmBlock, "xargs-rm")
	}
	cmd, p, ok := reparse(words, c.st.h.Shell)
	if !ok {
		return nil
	}
	child := &state{dirs: dirs{home: c.st.home, cwd: c.st.cwd, prev: c.st.prev, lost: c.st.lost}, h: c.st.h, cfg: c.st.cfg, managers: c.st.managers, roots: c.st.roots, shadowed: true, partial: partial, may: places{ds: slices.Clone(c.st.may.ds)}}
	child.inherit(&c.st.shellVars, cmd, p.segs, c.env)
	err := child.checkSegments()
	c.st.may.full = c.st.may.full || child.may.full
	return err
}
