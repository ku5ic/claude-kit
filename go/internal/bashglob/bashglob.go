// Package bashglob matches bash globs and expands their braces.
package bashglob

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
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

var compiled sync.Map // pattern -> *regexp.Regexp

func toRegexp(pattern string) (*regexp.Regexp, error) {
	if re, ok := compiled.Load(pattern); ok {
		return re.(*regexp.Regexp), nil
	}
	var b strings.Builder
	b.WriteString(`\A(?s:`)
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; c {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		case '\\':
			if i+1 < len(pattern) {
				i++
				b.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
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
			b.WriteString(regexp.QuoteMeta(string(c)))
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
