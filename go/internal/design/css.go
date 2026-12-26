package design

import (
	"regexp"
	"slices"
	"strings"
)

// declaration is one CSS property set: its selector, with each at-rule
// around it but @layer, and the offset it starts at.
type declaration struct {
	selector, prop, value string
	offset                int
}

var (
	propName     = regexp.MustCompile(`^-{0,2}[A-Za-z_][\w-]*$`)
	styleBlock   = regexp.MustCompile(`(?is)<style[^>]*>(.*?)</style>`)
	blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	// lineComment is Sass's and Less's. The space before it keeps a URL's //.
	lineComment = regexp.MustCompile(`(?m)(?:^|\s)//.*$`)
)

// declarations is every property css sets, in order. css holds no comment.
func declarations(css string) []declaration {
	var out []declaration
	var selectors []string
	start, parens, interpolations := 0, 0, 0
	for i := range len(css) {
		parens = nest(parens, css[i])
		switch c := css[i]; {
		case c == '{' && i > 0 && (css[i-1] == '#' || css[i-1] == '@'):
			interpolations++
		case c == '}' && interpolations > 0:
			interpolations--
		case c == '{':
			selectors = append(selectors, strings.Join(strings.Fields(css[start:i]), " "))
			start, parens = i+1, 0
		case c == '}' || c == ';' && parens == 0:
			if d, ok := declare(css[start:i], start); ok {
				d.selector = path(selectors)
				out = append(out, d)
			}
			if c == '}' {
				selectors = selectors[:max(len(selectors)-1, 0)]
			}
			start, parens = i+1, 0
		}
	}
	return out
}

// nest is how many parentheses are open after c, with depth open before it.
func nest(depth int, c byte) int {
	switch c {
	case '(':
		return depth + 1
	case ')':
		return max(depth-1, 0)
	}
	return depth
}

// declare reads text, which starts at offset, as one declaration.
func declare(text string, offset int) (declaration, bool) {
	name, value, ok := strings.Cut(text, ":")
	prop := strings.TrimSpace(name)
	if !ok || !propName.MatchString(prop) {
		return declaration{}, false
	}
	value = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), "!important"))
	return declaration{prop: prop, value: strings.Join(strings.Fields(value), " "), offset: offset + strings.Index(name, prop)}, true
}

// path joins nested selectors. A cascade layer doesn't change which theme
// a declaration is in.
func path(selectors []string) string {
	kept := slices.DeleteFunc(slices.Clone(selectors), func(s string) bool { return strings.HasPrefix(s, "@layer") })
	return strings.Join(kept, " ")
}

// splitStyle parts a file into its CSS, without comments, and the rest.
// Each is as long as text, with the other's bytes blank, so an offset in
// either is one in text.
func splitStyle(ext, text string) (style, markup string) {
	switch ext {
	case ".css":
		return blank(text, blockComment.FindAllStringIndex(text, -1)), ""
	case ".scss", ".less":
		text = blank(text, blockComment.FindAllStringIndex(text, -1))
		return blank(text, lineComment.FindAllStringIndex(text, -1)), ""
	}
	var blocks, rest [][]int
	end := 0
	for _, m := range styleBlock.FindAllStringSubmatchIndex(text, -1) {
		blocks, rest = append(blocks, m[2:4]), append(rest, []int{end, m[2]})
		end = m[3]
	}
	if len(blocks) == 0 {
		return "", text
	}
	style = blank(text, append(rest, []int{end, len(text)}))
	return blank(style, blockComment.FindAllStringIndex(style, -1)), blank(text, blocks)
}

// blank is text with each span's bytes made spaces, its newlines kept.
func blank(text string, spans [][]int) string {
	if len(spans) == 0 {
		return text
	}
	out := []byte(text)
	for _, s := range spans {
		for i := s[0]; i < s[1]; i++ {
			if out[i] != '\n' {
				out[i] = ' '
			}
		}
	}
	return string(out)
}
