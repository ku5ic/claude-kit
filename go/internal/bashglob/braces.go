package bashglob

import (
	"regexp"
	"slices"
	"strconv"
)

// maxBraces caps how many {a,b} alternatives Braces expands: each group
// doubles them or more.
const maxBraces = 1024

// Braces is every name glob's {a,b} and {a..e} groups stand for, as a shell
// or rg reads them: a group with one alternative is taken both without its
// braces, as rg does, and with them. Past maxBraces it stops, with ok false
// and that many of the names.
func Braces(glob string) (alts []string, ok bool) {
	alts = readBraces(glob).expand(0, len(glob), maxBraces)
	if len(alts) > maxBraces {
		return alts[:maxBraces], false
	}
	return alts, true
}

// braced is a glob with, for each index, the first } and the first comma from
// there that no { after it takes, -1 for none. They're read once, so a { that
// closes no group costs no scan of the rest.
type braced struct {
	glob         string
	close, comma []int
}

func readBraces(glob string) braced {
	n := len(glob)
	b := braced{glob: glob, close: make([]int, n+1), comma: make([]int, n+1)}
	b.close[n], b.comma[n] = -1, -1
	for i := n - 1; i >= 0; i-- {
		b.close[i], b.comma[i] = b.close[i+1], b.comma[i+1]
		switch glob[i] {
		case '}':
			b.close[i] = i
		case ',':
			b.comma[i] = i
		case '{':
			if end := b.close[i+1]; end >= 0 {
				b.close[i], b.comma[i] = b.close[end+1], b.comma[end+1]
			}
		}
	}
	return b
}

// within is whether i, an index close or comma holds, is before to.
func within(i, to int) bool { return i >= 0 && i < to }

// expand is every name glob[from:to] stands for, or limit+1 of them when there
// are more. Each group inside gets only its share of limit, so the work stays
// near the names returned, never the names there are.
func (b braced) expand(from, to, limit int) []string {
	open := from
	for open < to && (b.glob[open] != '{' || !within(b.close[open+1], to)) {
		open++
	}
	if open == to {
		return []string{b.glob[from:to]}
	}
	names, end := b.group(open, to, limit)
	heads := prefixed([]string{b.glob[from:open]}, names, limit)
	return prefixed(heads, b.expand(end+1, to, limit/len(heads)), limit)
}

// group is what the group at open stands for, in a text ending at to, and
// where its } is. A } that closes no list and no range is text, as in {a},b},
// whose items are a} and b. With no list and no range, the one item is the
// text to the first }.
func (b braced) group(open, to, limit int) (names []string, end int) {
	from, end := open+1, b.close[open+1]
	comma := b.comma[from]
	list := within(comma, end)
	ranged := !list && braceRange.MatchString(b.glob[from:end])
	if !list && !ranged && within(comma, to) && within(b.close[comma+1], to) {
		list, end = true, b.close[comma+1]
	}
	if list {
		for ; within(comma, end); comma = b.comma[comma+1] {
			if names = append(names, b.expand(from, comma, limit-len(names))...); len(names) > limit {
				return names, end
			}
			from = comma + 1
		}
		return append(names, b.expand(from, end, limit-len(names))...), end
	}
	var inner []string
	if ranged {
		if inner = alternatives(b.glob[from:end]); len(inner) > 1 {
			return inner, end
		}
	} else {
		inner = b.expand(from, end, limit/2)
	}
	return append(slices.Clone(inner), prefixed([]string{"{"}, prefixed(inner, []string{"}"}, limit), limit)...), end
}

// prefixed is each of heads before each of tails, up to limit+1 of them.
func prefixed(heads, tails []string, limit int) []string {
	var out []string
	for _, head := range heads {
		for _, tail := range tails {
			if out = append(out, head+tail); len(out) > limit {
				return out
			}
		}
	}
	return out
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
