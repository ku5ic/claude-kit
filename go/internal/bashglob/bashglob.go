// Package bashglob matches bash globs and expands their braces.
package bashglob

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// MatchAny is true when s matches any of patterns.
func MatchAny(patterns []string, s string) bool {
	return slices.ContainsFunc(patterns, func(p string) bool { return Match(p, s) })
}

// Match matches s against a bash pattern as [[ s == pattern ]] does: * and ?
// cross "/", [...] is a bracket expression ([!...] or [^...] negates), and
// a backslash escapes the next character.
func Match(pattern, s string) bool {
	// A literal pattern needs no regexp.
	if !strings.ContainsAny(pattern, `*?[\`) {
		return pattern == s
	}
	re, err := toRegexp(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(s)
}

// Prefixes is where pattern can be cut so that what's before the cut matches s,
// as Match does, after the last of a run of *. It reads pattern once, so a long one costs no more than its
// length times that of s.
func Prefixes(pattern, s string) []int {
	var cuts []int
	chars := []rune(s)
	at := make([]bool, len(chars)+1) // how much of s pattern so far may match
	at[0] = true
	for i := 0; ; {
		if at[len(chars)] {
			cuts = append(cuts, i)
		}
		if i == len(pattern) || !slices.Contains(at, true) {
			return cuts
		}
		if pattern[i] == '*' {
			for j := slices.Index(at, true); j < len(at); j++ {
				at[j] = true
			}
			for i < len(pattern) && pattern[i] == '*' {
				i++ // a run of them is one, and has one cut
			}
			continue
		}
		_, width := utf8.DecodeRuneInString(pattern[i:])
		switch pattern[i] {
		case '\\':
			_, next := utf8.DecodeRuneInString(pattern[i+1:])
			width += next
		case '[':
			if _, end := bracketClass(pattern[i:]); end >= 0 {
				width = end + 1
			}
		}
		token := pattern[i : i+width]
		for j := len(chars); j > 0; j-- {
			at[j] = at[j-1] && Match(token, string(chars[j-1]))
		}
		at[0] = false
		i += width
	}
}

var compiled sync.Map // pattern -> *regexp.Regexp

func toRegexp(pattern string) (*regexp.Regexp, error) {
	if re, ok := compiled.Load(pattern); ok {
		return re.(*regexp.Regexp), nil
	}
	var b strings.Builder
	b.WriteString(`\A(?s:`)
	escaped := false // whether the character before is one a backslash escapes
	for i := 0; i < len(pattern); i++ {
		was := escaped
		escaped = false
		switch c := pattern[i]; c {
		case '*':
			if i == 0 || pattern[i-1] != '*' || was {
				b.WriteString(".*")
			}
		case '?':
			b.WriteString(".")
		case '\\':
			if i+1 < len(pattern) {
				_, width := utf8.DecodeRuneInString(pattern[i+1:])
				b.WriteString(regexp.QuoteMeta(pattern[i+1 : i+1+width]))
				i += width
				escaped = true
			} else {
				b.WriteString(`\\`)
			}
		case '[':
			class, end := bracketClass(pattern[i:])
			if end < 0 {
				b.WriteString(`\[`)
				continue
			}
			fmt.Fprintf(&b, "[%s]", class)
			i += end
		default:
			_, width := utf8.DecodeRuneInString(pattern[i:])
			b.WriteString(regexp.QuoteMeta(pattern[i : i+width]))
			i += width - 1
		}
	}
	b.WriteString(`)\z`)
	re, err := regexp.Compile(b.String())
	if err == nil {
		compiled.Store(pattern, re)
	}
	return re, err
}

// bracketClass is the regexp class body of the bracket expression s starts
// with, and the index of its closing ]; -1 when s has no closing ].
func bracketClass(s string) (string, int) {
	end := strings.IndexByte(s[1:], ']')
	if end < 0 {
		return "", -1
	}
	// A ] right after [ or [! is a literal member, not the close.
	if end == 0 || (end == 1 && (s[1] == '!' || s[1] == '^')) {
		next := strings.IndexByte(s[end+2:], ']')
		if next < 0 {
			return "", -1
		}
		end += next + 1
	}
	class := s[1 : 1+end]
	if class[0] == '!' {
		class = "^" + class[1:]
	}
	return strings.ReplaceAll(class, `\`, `\\`), end + 1
}
