package bashglob

import (
	"regexp"
	"strconv"
	"strings"
)

// maxBraces caps how many {a,b} alternatives Braces expands: each group
// doubles them or more.
const maxBraces = 1024

// Braces is every name glob's {a,b} and {a..e} groups stand for, as a shell
// or rg reads them: a group with one alternative is taken both without its
// braces, as rg does, and with them. Past maxBraces it stops, with ok false
// and the names so far.
func Braces(glob string) (alts []string, ok bool) {
	alts = expandBraces(glob)
	if len(alts) > maxBraces {
		return alts[:maxBraces], false
	}
	return alts, true
}

// expandBraces is Braces before the cap, stopping one or more past it.
func expandBraces(glob string) []string {
	open := strings.IndexByte(glob, '{')
	if open < 0 {
		return []string{glob}
	}
	items, end := braceGroup(glob[open+1:])
	if items == nil {
		return prefixed([]string{glob[:open+1]}, expandBraces(glob[open+1:]))
	}
	var heads []string
	for _, item := range items {
		heads = append(heads, prefixed([]string{glob[:open]}, expandBraces(item))...)
		if len(items) == 1 {
			heads = append(heads, prefixed([]string{glob[:open] + "{"}, prefixed(expandBraces(item), []string{"}"}))...)
		}
		if len(heads) > maxBraces {
			return heads
		}
	}
	return prefixed(heads, expandBraces(glob[open+1+end+1:]))
}

// prefixed is each of heads before each of tails, up to one past maxBraces.
func prefixed(heads, tails []string) []string {
	var out []string
	for _, head := range heads {
		for _, tail := range tails {
			if out = append(out, head+tail); len(out) > maxBraces {
				return out
			}
		}
	}
	return out
}

// braceGroup is the items of the group whose text after its { is s, and where
// its } is. A } that closes no list and no range is text, as in {a},b}, whose
// items are a} and b. With no list and no range, the one item is the text to
// the first }. Nil when no } closes it.
func braceGroup(s string) (items []string, end int) {
	depth, from, first := 0, 0, -1
	for i := range len(s) {
		switch s[i] {
		case '{':
			depth++
		case ',':
			if depth == 0 {
				items, from = append(items, s[from:i]), i+1
			}
		case '}':
			switch {
			case depth > 0:
				depth--
			case items != nil:
				return append(items, s[from:i]), i
			case braceRange.MatchString(s[:i]):
				return alternatives(s[:i]), i
			case first < 0:
				first = i
			}
		}
	}
	if first < 0 {
		return nil, 0
	}
	return []string{s[:first]}, first
}

// braceRange is what {a..e} or {1..5} holds, a step after it included.
var braceRange = regexp.MustCompile(`^(?:([A-Za-z])\.\.([A-Za-z])|(-?\d{1,9})\.\.(-?\d{1,9}))(?:\.\.-?\d+)?$`)

// alternatives is what group, the text of a {a..e} range, stands for. Its
// step is ignored, which only adds alternatives, and it stops one past
// maxBraces.
func alternatives(group string) []string {
	m := braceRange.FindStringSubmatch(group)
	letters := m[1] != ""
	var from, to int
	if letters {
		from, to = int(m[1][0]), int(m[2][0])
	} else {
		from, _ = strconv.Atoi(m[3])
		to, _ = strconv.Atoi(m[4])
	}
	if from > to {
		from, to = to, from
	}
	var out []string
	for n := from; n <= to && len(out) <= maxBraces; n++ {
		if letters {
			out = append(out, string(rune(n)))
		} else {
			out = append(out, strconv.Itoa(n))
		}
	}
	return out
}
