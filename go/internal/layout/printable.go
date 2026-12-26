package layout

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// acts is whether r acts on a terminal instead of showing: escape and other
// control characters, and the invisible ones that reorder text.
func acts(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }

// Path is a file's name as a row shows it: quoted, with escapes, when it holds
// what acts on a terminal or starts a line of its own.
func Path(name string) string {
	if !utf8.ValidString(name) || strings.ContainsFunc(name, acts) {
		return strconv.Quote(name)
	}
	return name
}

// Printable is s without what acts on a terminal, its line breaks and tabs
// kept.
func Printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && acts(r) {
			return -1
		}
		return r
	}, s)
}

// PrintableLine is Printable without the line breaks and tabs.
func PrintableLine(s string) string {
	return strings.Map(func(r rune) rune {
		if acts(r) {
			return -1
		}
		return r
	}, s)
}
