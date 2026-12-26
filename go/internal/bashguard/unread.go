package bashguard

import (
	"regexp"
	"slices"
	"strings"
)

// unread is whether w may hold text the guard can't read here: what a command
// prints, a variable the command never sets or a builtin fills, or a parameter
// of the shell. The values refValues gives leave such text out.
func (st *state) unread(w Word) bool {
	return !w.literal && st.unreadText(w.Value, st.unreadName)
}

// unreadName is unread for the variable name.
func (st *state) unreadName(name string) bool {
	return st.filled(name, st.at, map[string]bool{}) || st.unreadValue(name, map[string]bool{})
}

// unreadValue is whether a value the command gives name holds text the guard
// can't read, past the names in seen, whose own values are being read.
func (st *state) unreadValue(name string, seen map[string]bool) bool {
	if seen[name] {
		return false
	}
	seen[name] = true
	seg := st.segs[st.at]
	h, held := st.holding(name, seg)
	later := st.later(seg, name)
	if !held && len(later) == 0 {
		return !knownName(name)
	}
	if held && h.at == inherited && st.outer != nil && st.outer.unreadName(name) {
		return true
	}
	may := h.any
	if held && st.surely(name, h, st.at) {
		may = h.last
	}
	// What a value still names, the shell had no value for as it set it.
	return slices.ContainsFunc(may, func(value string) bool {
		return strings.Contains(value, tooLong) || st.unreadText(value, func(from string) bool { return !knownName(from) })
	}) || slices.ContainsFunc(later, func(value string) bool {
		return st.unreadText(value, func(from string) bool { return st.unreadValue(from, seen) })
	})
}

// knownName is whether the guard knows variable name when the command doesn't
// set it.
func knownName(name string) bool { return name == "HOME" || name == "PWD" }

var (
	// valueRef is a reference that gives its variable's own value: $NAME,
	// ${NAME}, or ${NAME:?message}.
	valueRef = regexp.MustCompile(`\$(?:(` + varName + `)|\{(` + varName + `)(?::?\?[^{}$` + "`" + `]*)?\})`)
	// numberRef is an expansion that gives a number: $?, $$, $#, $!, ${#NAME}.
	numberRef = regexp.MustCompile(`\$(?:[?$#!]|\{#(?:` + varName + `|[@*])?\})`)
	// otherRef opens any other expansion. A $ before anything else is text.
	otherRef = regexp.MustCompile(`\$[A-Za-z0-9_@*{(\[~=^+'"-]|` + "`")
)

// unreadText is whether text holds an expansion the guard can't read, with
// unread its answer for each variable text names.
func (st *state) unreadText(text string, unread func(name string) bool) bool {
	text, known := st.withoutKnownOutput(text)
	if !known {
		return true
	}
	if st.defers {
		text = st.withoutParams(text)
	}
	missing := false
	text = valueRef.ReplaceAllStringFunc(numberRef.ReplaceAllString(text, " "), func(ref string) string {
		m := valueRef.FindStringSubmatch(ref)
		missing = missing || unread(m[1]+m[2])
		return " "
	})
	return missing || otherRef.MatchString(text)
}

// paramFlags are the signs zsh takes between a $ and the name after it, and
// paramOpen a ${ with any flags in parens.
const (
	paramFlags = `[=~^]*`
	paramOpen  = `\{(?:\([^()]*\))?` + paramFlags
)

var (
	// params is a reference to the shell's own parameters: $1, ${2}, $@, $*, or
	// zsh's $argv, and allParams one to every one of them. paramRef is all of
	// either, up to its } or past its [ ].
	params    = regexp.MustCompile(`\$(?:` + paramOpen + `|` + paramFlags + `)(?:[0-9@*]|argv\b)`)
	allParams = regexp.MustCompile(`\$(?:` + paramOpen + `|` + paramFlags + `)(?:[@*]|argv\b)`)
	paramRef  = regexp.MustCompile(`\$(?:` + paramFlags + `(?:[0-9@*]|argv\b)(?:\[[^\]]*\])?|` + paramOpen + `(?:[0-9@*]|argv\b)[^{}$` + "`" + `]*\})`)
)

// withoutParams is text less each parameter a function's call gives. Outside
// zsh, $argv is a variable like any other.
func (st *state) withoutParams(text string) string {
	return paramRef.ReplaceAllStringFunc(text, func(ref string) string {
		if strings.Contains(ref, "argv") && !st.mayBeZsh() {
			return ref
		}
		return " "
	})
}

// passesAll is whether w is every argument of the shell, or of a function past
// where the guard can follow them. A function's own are read at each call.
func (st *state) passesAll(w Word) bool {
	return !w.literal && allParams.MatchString(w.Value) && !st.inFunction()
}

// unreadProgram is whether word, a command's name, may run a program the guard
// can't tell: the last part of its path is unread. One a function takes from
// its call is read there.
func (st *state) unreadProgram(seg Segment, word Word) bool {
	last := lastPart(word.Value)
	if st.defers = seg.fn != 0; st.defers {
		last = st.withoutParams(last)
	}
	defer func() { st.defers = false }()
	return !word.literal && (st.unreadText(last, st.unreadName) || subscript.MatchString(last))
}

// lastPart is path past its last /, one inside ${ } aside.
func lastPart(path string) string {
	depth, start := 0, 0
	for i := range len(path) {
		switch {
		case strings.HasPrefix(path[i:], "${"):
			depth++
		case path[i] == '}' && depth > 0:
			depth--
		case path[i] == '/' && depth == 0:
			start = i + 1
		}
	}
	return path[start:]
}

// withoutKnownOutput is text less each command substitution whose output the
// guard knows; known is false when it has any other.
func (st *state) withoutKnownOutput(text string) (rest string, known bool) {
	known = true
	rest = eachSubstitution(text, func(call string) string {
		known = known && st.knownOutput(call)
		return " "
	})
	return rest, known
}

// programsNamed is text with each call that prints the path of the program it
// names, such as $(command -v rm), read as that program.
func programsNamed(text string) string {
	return eachSubstitution(text, func(call string) string {
		if name := programNamed(call); name != "" {
			return name
		}
		return call
	})
}

// eachSubstitution is text with read's answer in place of each outermost
// command substitution. One that never closes runs to the end.
func eachSubstitution(text string, read func(call string) string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(text, '`')
		if paren := strings.Index(text, "$("); paren >= 0 && (i < 0 || paren < i) {
			i = paren
		}
		if i < 0 {
			return b.String() + text
		}
		end := closingParen(text, i)
		if text[i] == '`' {
			if end = strings.IndexByte(text[i+1:], '`'); end < 0 {
				end = len(text)
			}
			end += i + 1
		}
		end = min(end+1, len(text))
		b.WriteString(text[:i])
		b.WriteString(read(text[i:end]))
		text = text[end:]
	}
}

// plainCall is the words of call, one whole command substitution, or nil when
// it holds more than one line of plain ones.
func plainCall(call string) []string {
	inner, ok := strings.CutPrefix(call, "$(")
	if ok {
		inner, ok = strings.CutSuffix(inner, ")")
	} else if inner, ok = strings.CutPrefix(call, "`"); ok {
		inner, ok = strings.CutSuffix(inner, "`")
	}
	words := strings.Fields(inner)
	if !ok || strings.Contains(inner, "\n") || slices.ContainsFunc(words, func(w string) bool { return !plainWord.MatchString(w) }) {
		return nil
	}
	return words
}

// programNamed is the program whose path call prints, "" for any other call.
func programNamed(call string) string {
	words := plainCall(call)
	if n := len(words); n == 2 && words[0] == "which" || n == 3 && words[0] == "command" && words[1] == "-v" {
		return words[n-1]
	}
	return ""
}

// knownOutput is whether the guard knows what call, one whole command
// substitution, prints: a number, a fresh temporary path, a directory it reads
// elsewhere, or the path of a program it names.
func (st *state) knownOutput(call string) bool {
	if arithmetic.MatchString(call) || topCommand.MatchString(call) || st.printsScratchDir(call) {
		return true
	}
	if m := cdPwd.FindStringSubmatch(call); m != nil {
		return !st.unreadName(m[1] + m[2])
	}
	words := plainCall(call)
	if len(words) == 0 {
		return false
	}
	return words[0] == "mktemp" || slices.Equal(words, []string{"pwd"}) || slices.Equal(words, []string{"pwd", "-P"}) || programNamed(call) != ""
}

// scratchArgs is the kind and slug a kit scratch-dir call takes, which name a
// file in the folder that call alone prints.
var scratchArgs = regexp.MustCompile(` scratch-dir(?: [A-Za-z0-9_./:@,-]+)+\)$`)

// printsScratchDir is whether call is this kit's scratch-dir, so what it
// prints is in scratch. A write walk's state has no hook, whose paths say which
// kit is this one.
func (st *state) printsScratchDir(call string) bool {
	if st.h == nil {
		return false
	}
	_, rest, ok := st.kitScratchDir(scratchArgs.ReplaceAllString(call, " scratch-dir)"))
	return ok && rest == ""
}

// fillers are the builtins of bash and zsh that give a variable text the
// command doesn't show, each with the letter of the flag that names it, ""
// for one that takes the name as an operand.
var fillers = map[string]string{
	"read": "", "mapfile": "", "readarray": "", "getopts": "", "vared": "", "sysread": "", "zstyle": "", "strftime": "",
	"printf": "v", "print": "v", "wait": "p",
}

// fillerNames are the variables a filler sets when it's given no name.
var fillerNames = nameSet("REPLY", "MAPFILE", "OPTARG", "OPTIND", "reply")

// fillsSome is whether c may give some variable text the command doesn't show:
// a filler, or a declaration that sets a name its words don't spell.
func (c Call) fillsSome() bool {
	cmd := staged{Call: c}.command()
	flag, ok := fillers[cmd.name]
	return c.declOpaque || ok && (flag == "" || slices.ContainsFunc(cmd.values(), func(v string) bool { return shortCluster(v, flag) }))
}

// fills is whether c, for which fillsSome is true, may give it to name: one it
// names, or any when an expansion gives the name.
func (c Call) fills(name string) bool {
	cmd := staged{Call: c}.command()
	flag := fillers[cmd.name]
	return c.declOpaque || fillerNames[name] || slices.ContainsFunc(cmd.args, func(w Word) bool {
		return w.Value == name || flag != "" && shortCluster(w.Value, flag) && strings.HasSuffix(w.Value, flag+name) ||
			!w.literal && strings.ContainsAny(w.Value, "$`")
	})
}

// filled is whether what name holds at segment use may come from a filler, on
// its own or through the variables its value was set from, or is one of
// nameIndex.hidden. seen are the names already followed.
func (st *state) filled(name string, use int, seen map[string]bool) bool {
	if seen[name] {
		return false
	}
	seen[name] = true
	x := st.names()
	return x.hidden[name] || slices.ContainsFunc(x.fills, func(k int) bool {
		return st.lasts(name, k, use) && slices.ContainsFunc(st.segs[k].Calls, func(c Call) bool { return c.fillsSome() && c.fills(name) })
	}) || slices.ContainsFunc(x.sets[name], func(s setAt) bool {
		return st.lasts(name, s.at, use) && slices.ContainsFunc(pinRefs.FindAllString(s.value, -1), func(ref string) bool {
			return st.filled(strings.Trim(ref, "${}"), s.at, seen)
		})
	})
}

// lasts is whether what segment from gives name may still be its value at
// segment use: from runs first, on an earlier pass of their loop at the
// latest, and nothing between them surely sets name anew. What a function's
// body does may come at any time.
func (st *state) lasts(name string, from, use int) bool {
	seg, here := st.segs[from], st.segs[use]
	if seg.fn != here.fn {
		return true
	}
	again := from >= use
	if again && (seg.loop == 0 || seg.loop != here.loop) {
		return false
	}
	return !slices.ContainsFunc(st.names().sets[name], func(s setAt) bool {
		between := s.at > from
		if again {
			between = st.segs[s.at].loop == seg.loop
		}
		return between && s.at < use && !s.adds && st.shellVars.ran(s.at, use)
	})
}
