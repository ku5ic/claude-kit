package bashguard

import (
	"iter"
	"slices"
	"strings"
)

// nameIndex is every name a command spells, read once: each variable it uses
// would otherwise scan the whole command again.
type nameIndex struct {
	// uses are the names outside the words and values the command passes as
	// written, and spelled how often each is NAME= anywhere in it.
	uses    map[string]nameUse
	spelled map[string]int
	// from holds "NAME INNER" for each NAME=$INNER, bare or in double
	// quotes: '$S' and \$S set the text $S.
	from map[string]bool
	// looped are the names a for or select sets, and splits is true when the
	// command names IFS.
	looped map[string]bool
	splits bool
	// values are what the command's bare assignments give each name.
	values map[string][]string
	// sets is values with where each is given, and fills the segments with a
	// call that may give a variable text the command doesn't show.
	sets  map[string][]setAt
	fills []int
	// hidden are the names given a value the parser leaves out: an array's
	// words, a default assigned as it's expanded (${D:=x}), or what a for with
	// no words takes.
	hidden map[string]bool
	// unseen is true when the command may set a name it doesn't spell.
	unseen bool
}

// nameUse is how often a name appears, and of those how often as NAME= and
// as $NAME, ${NAME}, or ${NAME:?}.
type nameUse struct{ all, sets, refs int }

// names is st's nameIndex, made on first use.
func (st *shellVars) names() *nameIndex {
	if st.index == nil {
		st.index = indexNames(st.cmd, st.segs)
	}
	return st.index
}

// indexNames is the nameIndex of cmd, parsed as segs.
func indexNames(cmd string, segs []Segment) *nameIndex {
	x := &nameIndex{uses: map[string]nameUse{}, spelled: map[string]int{}, from: map[string]bool{}, looped: map[string]bool{}, values: map[string][]string{}, sets: map[string][]setAt{}, hidden: map[string]bool{}}
	x.spell(cmd)
	x.count(blankWritten(cmd, segs))
	for i, seg := range segs {
		for name, value := range assigned(seg) {
			x.values[name] = append(x.values[name], value)
			adds := slices.ContainsFunc(seg.Calls, func(c Call) bool { return slices.Contains(c.appends, name) })
			x.sets[name] = append(x.sets[name], setAt{at: i, value: value, adds: adds})
		}
		for _, call := range seg.Calls {
			if call.takes != nil {
				value := strings.Join(values(call.takes.words), " ")
				x.sets[call.takes.name] = append(x.sets[call.takes.name], setAt{at: i, value: value, adds: value == ""})
				// With no words, it takes the shell's parameters.
				x.hidden[call.takes.name] = x.hidden[call.takes.name] || len(call.takes.words) == 0
			}
		}
		if slices.ContainsFunc(seg.Calls, func(c Call) bool { return c.fillsSome() }) {
			x.fills = append(x.fills, i)
		}
	}
	x.unseen = arithAssigns(blankPatterns(cmd, segs)) || x.setsUnseen(segs)
	return x
}

// blankWritten is cmd with spaces over each call word and assigned value
// of segs that the shell passes as written: a name there is text, and no
// call setOnly allows can make it set a variable.
func blankWritten(cmd string, segs []Segment) string {
	return blank(cmd, segs, func(call Call) [][2]int { return append(literalSpans(call), call.plainValues...) })
}

// blankPatterns is cmd with spaces over each word passed as written to git or
// a program that takes a pattern, where (( is text. A builtin can still read
// one as arithmetic, as [ -v 'a[((S=0))]' ] does, and so can a function.
func blankPatterns(cmd string, segs []Segment) string {
	if slices.ContainsFunc(segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.Calls, func(call Call) bool { return len(call.defines) > 0 })
	}) {
		return cmd
	}
	return blank(cmd, segs, func(call Call) [][2]int {
		if len(call.Words) == 0 || !call.Words[0].literal {
			return nil
		}
		if name := commandName(call.Words[0].Value); name != "git" && patternFirst[name] == 0 {
			return nil
		}
		return literalSpans(call)
	})
}

// literalSpans is where each of call's words that the shell passes as written
// sits in its source.
func literalSpans(call Call) [][2]int {
	var spans [][2]int
	for _, w := range call.Words {
		if w.literal {
			spans = append(spans, [2]int{w.end - len(w.Raw), w.end})
		}
	}
	return spans
}

// blank is cmd with spaces over the spans of each call in segs.
func blank(cmd string, segs []Segment, spans func(Call) [][2]int) string {
	b := []byte(cmd)
	for _, seg := range segs {
		// A heredoc's commands sit at offsets into its body.
		if seg.src != cmd {
			continue
		}
		for _, call := range seg.Calls {
			for _, span := range spans(call) {
				for i := span[0]; i < span[1]; i++ {
					b[i] = ' '
				}
			}
		}
	}
	return string(b)
}

// spell records what cmd's text alone shows: each NAME= and what it's set
// from, each for or select name, and IFS.
func (x *nameIndex) spell(cmd string) {
	loop := -1 // where a for or select ends, when it's the last run
	for from, to := range nameRuns(cmd) {
		name := cmd[from:to]
		if loop >= 0 && strings.TrimSpace(cmd[loop:from]) == "" {
			x.looped[name] = true
		}
		loop = -1
		if name == "for" || name == "select" {
			loop = to
		}
		x.splits = x.splits || name == "IFS"
		array, expands := strings.TrimPrefix(cmd[to:], "+"), strings.HasSuffix(cmd[:from], "{")
		if strings.HasPrefix(array, "=(") || expands && strings.HasPrefix(strings.TrimPrefix(cmd[to:], ":"), "=") {
			x.hidden[name] = true
		}
		if value, ok := strings.CutPrefix(cmd[to:], "="); ok {
			x.spelled[name]++
			if inner := leadingRef(value); inner != "" {
				x.from[name+" "+inner] = true
			}
		}
	}
}

// count records each name's nameUse in written, a command with what it
// passes as written blanked.
func (x *nameIndex) count(written string) {
	for from, to := range nameRuns(written) {
		name, before, after := written[from:to], written[:from], written[to:]
		use := x.uses[name]
		use.all++
		use.sets += boolInt(strings.HasPrefix(after, "="))
		braced := strings.HasSuffix(before, "${") && (strings.HasPrefix(after, "}") || strings.HasPrefix(after, ":?}"))
		use.refs += boolInt(braced || strings.HasSuffix(before, "$"))
		x.uses[name] = use
	}
}

// leadingRef is the name value opens with as $NAME, ${NAME, or either after
// a double quote, "" for none.
func leadingRef(value string) string {
	ref, ok := strings.CutPrefix(strings.TrimPrefix(value, `"`), "$")
	if !ok {
		return ""
	}
	ref = strings.TrimPrefix(ref, "{")
	end := 0
	for end < len(ref) && nameByte(ref[end]) {
		end++
	}
	return ref[:end]
}

// setsUnseen is whether a call in segs could set a name it doesn't spell: a
// builtin outside inertBuiltins but printf without -v, a declaration that
// sets a name it doesn't spell, or a command word it computes.
func (x *nameIndex) setsUnseen(segs []Segment) bool {
	for _, seg := range segs {
		for _, call := range seg.Calls {
			if call.declOpaque {
				return true
			}
			i := lead(call.Words)
			if i >= len(call.Words) {
				continue
			}
			// A bare [ is the test builtin, though its name reads as a glob.
			if !call.Words[i].literal && call.Words[i].Raw != "[" {
				if !x.fixedProgram(call.Words[i]) {
					return true
				}
				continue
			}
			name := commandName(call.Words[i].Value)
			// A trap's action is checked as commands of its own (trapAction).
			if name != "trap" && bashBuiltins[name] && !inertBuiltins[name] && !plainPrintf(name, call.Words[i+1:]) {
				return true
			}
		}
	}
	return false
}

// fixedProgram is true for a command word that is one variable the command
// sets once, to a plainWord naming no builtin ($KIT run-checks), or a path
// under a variable ("$V/x", or $V/x with V set so). It runs as a child
// process, which can't set the shell's variables.
func (x *nameIndex) fixedProgram(w Word) bool {
	// A path one word long runs a file, never a builtin.
	if m := quotedVar.FindStringSubmatch(w.Raw); m != nil && m[4] != "" {
		return true
	}
	m := programRef.FindStringSubmatch(w.Value)
	if m == nil {
		return false
	}
	name, path := m[1]+m[2], m[3] != ""
	values := x.values[name]
	return len(values) == 1 && x.spelled[name] == 1 && plainWord.MatchString(values[0]) && (path || !bashBuiltins[commandName(values[0])])
}

// nameByte is whether b can be part of a variable's name.
func nameByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// nameRuns yields the bounds of each run of name characters in s.
func nameRuns(s string) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i < len(s); i++ {
			if !nameByte(s[i]) {
				continue
			}
			from := i
			for i < len(s) && nameByte(s[i]) {
				i++
			}
			if !yield(from, i) {
				return
			}
		}
	}
}
