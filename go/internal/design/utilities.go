package design

import (
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// spacingUtilities and the forms below are each Tailwind v4 theme
// namespace's classes (https://tailwindcss.com/docs/theme).
var spacingUtilities = []string{"p", "px", "py", "ps", "pe", "pt", "pr", "pb", "pl", "m", "mx", "my", "ms", "me", "mt", "mr", "mb", "ml",
	"w", "h", "size", "min-w", "max-w", "min-h", "max-h", "gap", "gap-x", "gap-y", "space-x", "space-y", "inset", "inset-x", "inset-y",
	"start", "end", "top", "right", "bottom", "left", "basis", "indent", "leading", "translate", "translate-x", "translate-y", "translate-z",
	"border-spacing", "border-spacing-x", "border-spacing-y", "scroll-m", "scroll-mx", "scroll-my", "scroll-mt", "scroll-mr", "scroll-mb",
	"scroll-ml", "scroll-p", "scroll-px", "scroll-py", "scroll-pt", "scroll-pr", "scroll-pb", "scroll-pl"}

// namespaces is each theme namespace's class names, * standing for the
// token's own name. The longer of two that share a start comes first.
var namespaces = []struct {
	name  string
	forms []string
}{
	{"color", named(colorUtilities)},
	{"font-weight", []string{"font-*"}},
	{"font", []string{"font-*"}},
	{"text-shadow", []string{"text-shadow-*"}},
	{"text", []string{"text-*"}},
	{"tracking", []string{"tracking-*"}},
	{"leading", []string{"leading-*"}},
	{"tab-size", []string{"tab-*"}},
	{"breakpoint", []string{"*:", "max-*:", "min-*:", "max-w-screen-*"}},
	{"container", []string{"@*:", "@max-*:", "@min-*:", "w-*", "min-w-*", "max-w-*", "columns-*", "basis-*"}},
	{"spacing", named(spacingUtilities)},
	{"radius", named([]string{"rounded", "rounded-s", "rounded-e", "rounded-t", "rounded-r", "rounded-b", "rounded-l", "rounded-ss",
		"rounded-se", "rounded-ee", "rounded-es", "rounded-tl", "rounded-tr", "rounded-br", "rounded-bl"})},
	{"shadow", []string{"shadow-*"}},
	{"inset-shadow", []string{"inset-shadow-*"}},
	{"drop-shadow", []string{"drop-shadow-*"}},
	{"blur", []string{"blur-*", "backdrop-blur-*"}},
	{"perspective", []string{"perspective-*"}},
	{"zoom", []string{"zoom-*"}},
	{"aspect", []string{"aspect-*"}},
	{"ease", []string{"ease-*"}},
	{"animate", []string{"animate-*"}},
}

// bareNamespaces make a class with no name after them, as --radius makes
// rounded.
var bareNamespaces = []string{"radius", "shadow", "inset-shadow", "drop-shadow", "blur"}

func named(utilities []string) []string {
	forms := make([]string, len(utilities))
	for i, u := range utilities {
		forms[i] = u + "-*"
	}
	return forms
}

// readByTailwind is whether Tailwind itself reads the theme variable
// token: --spacing is behind every p-4, and --default-* and the sans and
// mono fonts, settings included, are behind its base styles.
func readByTailwind(token string) bool {
	font, _, _ := strings.Cut(strings.TrimPrefix(token, "--"), "--")
	return token == "--spacing" || strings.HasPrefix(token, "--default-") || font == "font-sans" || font == "font-mono"
}

// classes is each class the theme variable token makes. One with a second
// --, such as --text-lg--line-height, belongs to the class of the first.
func classes(token string) []string {
	name, _, _ := strings.Cut(strings.TrimPrefix(token, "--"), "--")
	for _, ns := range namespaces {
		rest, ok := strings.CutPrefix(name, ns.name)
		if !ok || rest != "" && rest[0] != '-' {
			continue
		}
		if rest == "" && !slices.Contains(bareNamespaces, ns.name) {
			return nil
		}
		out := make([]string, len(ns.forms))
		for i, form := range ns.forms {
			if rest == "" {
				out[i] = strings.TrimSuffix(form, "-*")
			} else {
				out[i] = strings.Replace(form, "*", rest[1:], 1)
			}
		}
		return out
	}
	return nil
}

var (
	word = lazyre.New(`@?[\w-]+:?`)
	// reference is a design token's path: {color.ink} or tokens.color.ink.
	reference = lazyre.New(`[\w$-]+(?:\.[\w$-]+)+`)
	// builtRead is the start of a custom property's name whose end a
	// template or a + adds, where the property is read: bg-(--x) too.
	builtRead = lazyre.New("(?:(?:var|getPropertyValue)\\(\\s*|-[([](?:[\\w-]+:)?)[\"'\x60]?(--[\\w-]*)(?:[$#@]?\\{|<%|[\"'\x60]\\s*\\+)")
	// builtName is the same for any name.
	builtName = lazyre.New("([\\w-]*-)(?:[$#]?\\{|<%|@[A-Za-z(])|[\"'\x60 ]([\\w-]*-)[\"'\x60]\\s*\\+")
)

// usage is every name a repo's files mention, and how often.
type usage struct {
	words, squashed, references map[string]int
	built                       []builtUse
}

// builtUse is a name built from a string: its fixed start, and where.
type builtUse struct{ prefix, where string }

func newUsage() *usage {
	return &usage{words: map[string]int{}, squashed: map[string]int{}, references: map[string]int{}}
}

// add counts text's names. A name before a colon is being defined, so its
// word keeps the colon, as a variant's does.
func (u *usage) add(text string) {
	for _, w := range word().FindAllString(text, -1) {
		if !strings.HasPrefix(w, "--") {
			w = strings.TrimPrefix(w, "-")
		}
		u.words[w]++
		if strings.HasSuffix(w, ":") {
			continue
		}
		for _, s := range squashes(w) {
			u.squashed[s]++
		}
	}
	for _, path := range reference().FindAllString(text, -1) {
		parts := strings.Split(path, ".")
		for i := range parts {
			for j := i + 2; j <= len(parts); j++ {
				u.references[strings.Join(parts[i:j], ".")]++
			}
		}
	}
}

// squash is a name without case or separators, so color.ink, color-ink,
// and ColorInk are one.
func squash(name string) string {
	return strings.ToLower(strings.NewReplacer("-", "", "_", "", ".", "", "$", "").Replace(name))
}

// squashes is what squash makes of name, and of a custom property's without
// its first word: a build tool may put the project's there, as in
// --acme-color-ink.
func squashes(name string) []string {
	out := []string{squash(name)}
	if custom, ok := strings.CutPrefix(name, "--"); ok {
		if _, rest, ok := strings.Cut(custom, "-"); ok {
			out = append(out, squash(rest))
		}
	}
	return out
}

// of is how often t is used, and, when that can't be counted, "?" with
// the reason.
func (u *usage) of(t token) (count int, why string) {
	if t.file {
		return u.squashed[squash(t.name)] + u.references[t.name], ""
	}
	names := []string{t.name}
	inTheme := strings.HasPrefix(t.theme, "@theme")
	if inTheme {
		names = append(names, classes(t.name)...)
	}
	for _, name := range names {
		count += u.words[name]
	}
	if count > 0 {
		return count, ""
	}
	if inTheme && readByTailwind(t.name) {
		return 0, "read by Tailwind"
	}
	if inTheme && len(names) == 1 {
		return 0, "no class is documented for its namespace"
	}
	for _, name := range names {
		for _, b := range u.built {
			if strings.HasPrefix(name, b.prefix) {
				return 0, b.where + " " + b.prefix
			}
		}
	}
	return 0, ""
}
