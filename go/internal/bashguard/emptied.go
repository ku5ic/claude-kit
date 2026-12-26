package bashguard

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// wordAt is a word by the source that holds it and where it ends there.
type wordAt struct {
	src string
	end int
}

// emptied are the command names that may expand to nothing, as $SUDO in
// $SUDO rm does, so the word after one may be the name.
type emptied map[wordAt]bool

const (
	// maxEmptied is how many readings without such a name one parse adds, and
	// maxRereads how often a command is parsed again for the names a reading
	// shows. Past either, the command counts as unparsed.
	maxEmptied = 64
	maxRereads = 8
)

// readEmptied is what parse gives once it knows each command name that may be
// empty. vars is the variables of a command, readied for its segments.
func readEmptied(parse func(emptied) *collector, vars func([]Segment) *shellVars) *collector {
	names := emptied{}
	c := parse(names)
	for range maxRereads {
		if !namedByVariable(c.segs) {
			return c
		}
		found := vars(c.segs).emptyNames()
		known := len(names)
		maps.Copy(names, found)
		if len(names) == known {
			return c
		}
		c = parse(names)
	}
	c.unparsed = true
	return c
}

// namedByVariable is whether a variable gives some command in segs its name,
// with a word after it.
func namedByVariable(segs []Segment) bool {
	return slices.ContainsFunc(segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.Calls, func(call Call) bool {
			i := lead(call.Words)
			return i+1 < len(call.Words) && onlyVariables(call.Words[i])
		})
	})
}

// emptyNames is each command name in st's segments that may be empty, and each
// word after it that may be too.
func (st *shellVars) emptyNames() emptied {
	out := emptied{}
	for i, seg := range st.segs {
		st.reach(i)
		for _, call := range seg.Calls {
			first := lead(call.Words)
			for j := first; j+1 < len(call.Words) && j-first <= maxEmptied && st.mayBeNothing(call.Words[j]); j++ {
				out[wordAt{seg.src, call.Words[j].end}] = true
			}
		}
	}
	return out
}

var (
	// mayHoldNothing is one variable or parameter that may hold nothing.
	mayHoldNothing = regexp.MustCompile(`\$(?:` + varName + `|[@*!1-9]|\{[^{}]*\})`)
	onlyExpansions = regexp.MustCompile(`^(?:` + mayHoldNothing.String() + `)+$`)
	// everyArgument is "$@" or "${a[@]}", which quotes keep no word of when empty.
	everyArgument = regexp.MustCompile(`^"\$(?:@|\{(?:@|` + varName + `\[@\])\})"$`)
)

// onlyVariables is whether w is made only of variables, so it may expand to no
// word at all.
func onlyVariables(w Word) bool {
	return !w.literal && (everyArgument.MatchString(w.Raw) || !strings.Contains(w.Raw, `"`) && onlyExpansions.MatchString(w.Value))
}

// mayBeNothing is whether w is made only of variables that may all hold nothing
// here: each may be empty, or is one the command never sets or the guard doesn't
// follow.
func (st *shellVars) mayBeNothing(w Word) bool {
	return onlyVariables(w) && !slices.ContainsFunc(mayHoldNothing.FindAllString(w.Value, -1), func(ref string) bool {
		m := varRef.FindStringSubmatch(ref)
		return m != nil && !slices.ContainsFunc(st.mayBe(st.at, m[1]+m[2], "", refDepth), st.mayVanish)
	})
}

// without is words, from src, less its first n command names, and how many of
// those were in names.
func (names emptied) without(src string, words []Word, n int) (rest []Word, left int) {
	for left < n {
		i := lead(words)
		if i+1 >= len(words) || !names[wordAt{src, words[i].end}] {
			break
		}
		words = slices.Concat(words[:i], words[i+1:])
		left++
	}
	return words, left
}

// pastEmpty collects parts, a pipeline, as it runs where the first of its
// command names are empty: with one of them left out, then two, and so on.
func (c *collector) pastEmpty(src string, parts []*syntax.Stmt) {
	most := 0
	for _, p := range parts {
		if call, ok := p.Cmd.(*syntax.CallExpr); ok && len(c.names) > 0 {
			_, left := c.names.without(src, wordsOf(src, call.Args), maxEmptied+1)
			most = max(most, left)
		}
	}
	if c.leftOut += most; c.leftOut > maxEmptied {
		c.unparsed = true
		return
	}
	for n := range most {
		c.mayNotRun(true, func() { c.whenGated(func() { c.inBlock(func() { c.pipeline(src, parts, n+1) }) }) })
	}
}
