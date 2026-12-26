package design

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

func (p *project) tokenRows() []row {
	rows := make([]row, len(p.tokens))
	for i, t := range p.tokens {
		count, why := p.uses.of(t)
		uses := strconv.Itoa(count)
		if why != "" {
			uses = "?"
		}
		rows[i] = row{kind: "token", token: t.name, value: t.value, theme: t.theme, at: t.at, uses: uses, see: why}
	}
	return rows
}

// shared is t's value to compare, false for a token that has none of its
// own: an alias, a component's property, or a value too plain to mean one.
func (t token) shared() (value string, kind valueKind, ok bool) {
	if !t.file && !themeSelector().MatchString(t.theme) || alias().MatchString(t.value) {
		return "", keyword, false
	}
	value, kind = normalize(t.value)
	return value, kind, value != "" && !trivialValue().MatchString(value)
}

// duplicates is each token whose value equals an earlier one's in every
// theme that sets either. Two that aren't colors must also share the first
// word of their names, because a 16px gap and a 16px font size aren't one
// decision.
func (p *project) duplicates() []row {
	first := map[string]token{}
	themes := map[string]map[string]string{}
	var names []string
	for _, t := range p.tokens {
		value, kind, ok := t.shared()
		if !ok {
			value = t.value // still part of what the name is worth per theme
		}
		if _, seen := first[t.name]; !seen {
			if !ok {
				continue
			}
			first[t.name], themes[t.name] = t, map[string]string{}
			names = append(names, t.name)
		}
		if kind != colored {
			_, part, _ := strings.Cut(strings.TrimPrefix(t.name, "--"), "--") // line-height in --text-lg--line-height
			value = firstWord(t.name) + " " + part + " " + value
		}
		themes[t.name][t.theme] += "\x00" + value
	}
	owner := map[string]string{}
	var rows []row
	for _, name := range names {
		var key strings.Builder
		for _, theme := range slices.Sorted(maps.Keys(themes[name])) {
			key.WriteString(theme + themes[name][theme] + "\n")
		}
		t := first[name]
		if earlier, taken := owner[key.String()]; taken {
			rows = append(rows, row{kind: "duplicate", token: name, value: t.value, theme: t.theme, at: t.at, see: earlier})
		} else {
			owner[key.String()] = name
		}
	}
	return rows
}

// firstWord is what a token's name says it's for: color in --color-ink and
// in color.ink.
func firstWord(name string) string {
	return namespace(strings.ReplaceAll(name, ".", "-"))
}

// undefinedRows is each token used and never defined, at its first use. A
// shade counts only where CSS alone configures Tailwind.
func (p *project) undefinedRows() []row {
	mentions := slices.DeleteFunc(slices.Clone(p.vars), func(m mention) bool { return p.tailwind && tailwindVar(m.name) })
	if p.tailwind && !p.jsConfig {
		mentions = append(mentions, p.shades...)
	}
	counts := map[mention]int{}
	var rows []row
	for _, m := range mentions {
		if p.defines(m.name) {
			continue
		}
		key := mention{name: m.name, note: m.note}
		if counts[key]++; counts[key] > 1 {
			continue
		}
		see := ""
		if !p.definesLike(m.name) {
			see = "nothing like it is defined, so a dependency may set it"
		}
		rows = append(rows, row{kind: "undefined", token: m.name, value: m.note, at: m.at, see: see})
	}
	for i, r := range rows {
		rows[i].uses = strconv.Itoa(counts[mention{name: r.token, note: r.value}])
	}
	return rows
}

// defines is whether the project defines the custom property name, itself or
// through a design token.
func (p *project) defines(name string) bool {
	return p.defined[name] || slices.ContainsFunc(squashes(name), func(s string) bool { return p.made[s] })
}

// definesLike is whether the project defines a token that starts as name
// does: another shade of a color, or the same first word.
func (p *project) definesLike(name string) bool {
	like := "--" + namespace(name)
	if like == "--color" {
		like = name[:strings.LastIndex(name, "-")]
	}
	for d := range p.defined {
		if strings.HasPrefix(d, like+"-") {
			return true
		}
	}
	for made := range p.made {
		if strings.HasPrefix(made, squash(like)) {
			return true
		}
	}
	return false
}

// hardCoded is each value written out that a token holds, whole first and
// then piece by piece, with the colors inside its functions. A length counts only where a spacing, size, or
// radius token fits, and only a token whose name doesn't say it's for
// another.
func (p *project) hardCoded() []row {
	holders := map[string][]string{}
	for _, t := range p.tokens {
		if value, _, ok := t.shared(); ok && !slices.Contains(holders[value], t.name) {
			holders[value] = append(holders[value], t.name)
		}
	}
	var rows []row
	for _, l := range p.literals {
		report := func(value string) bool {
			normal, kind := normalize(value)
			names := holders[normal]
			if kind == length {
				names = slices.DeleteFunc(slices.Clone(names), func(name string) bool { return !l.fits(name) })
			}
			if len(names) == 0 || kind == keyword {
				return false
			}
			rows = append(rows, row{kind: "hard-coded", value: l.show(value), at: l.at, see: strings.Join(names, ", ")})
			return true
		}
		if report(l.value) {
			continue
		}
		parts := append(pieces(l.value), writtenColors(l.value)...)
		slices.Sort(parts)
		for _, part := range slices.Compact(parts) {
			report(part)
		}
	}
	return rows
}

// purposes is what a length is for, by a word in the name of the token,
// property, or class that holds it. The first match wins.
var purposes = []struct {
	name  string
	words func() *regexp.Regexp
}{
	{"radius", lazyre.New(`radius|rounded`)},
	{"font", lazyre.New(`font|text|leading|line-height`)},
	{"other", lazyre.New(`border|ring|width|height|shadow|blur|breakpoint|container|tracking`)},
	{"spacing", lazyre.New(`spac|gap|margin|pad|inset`)},
}

func purpose(name string) string {
	for _, p := range purposes {
		if p.words().MatchString(name) {
			return p.name
		}
	}
	return ""
}

// fits is whether l is a length the token called name could stand for: a
// name that states no purpose fits any.
func (l literal) fits(name string) bool {
	utility, _, isClass := strings.Cut(l.class, "-[")
	if !isClass && !spaced().MatchString(l.prop) || utility == "bg" { // bg-[24px] is a background's size
		return false
	}
	have := purpose(name)
	return have == "" || have == cmp.Or(purpose(l.prop+utility), "spacing")
}

// show is how the report prints value, all or a piece of l's.
func (l literal) show(value string) string {
	switch {
	case l.class != "":
		return l.class
	case l.prop != "":
		return l.prop + ": " + value
	}
	return value
}
