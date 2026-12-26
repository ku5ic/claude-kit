package design

import (
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// valueKind is what a value can be compared as.
type valueKind int

const (
	keyword valueKind = iota
	length
	colored
	compound
)

var (
	lengthValue = lazyre.New(`^(-?(?:\d+\.?\d*|\.\d+))(px|rem|em)$`)
	// colorValue is a color written out, never a bare number parseColor
	// would take for hex.
	colorValue = lazyre.New(colorExpr)
	// colorless are the functions whose colors aren't written out: a url()'s
	// is a name, and a var()'s stands behind the token that's used.
	colorless = lazyre.New(`\burl\([^()]*\)|\bvar\((?:[^()]|\([^()]*\))*\)`)
	// trivialValue says nothing about a token when two share it.
	trivialValue = lazyre.New(`^(?:-?[\d.]+%?|none|auto|normal|initial|inherit|unset|transparent)$`)
)

const colorExpr = `#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|oklch)\([^()]*\)`

// remPixels is a browser's default root font size.
const remPixels = 16

// normalize is value in one spelling, so two ways to write a value compare
// equal: a color as #rrggbbaa, a rem as px, the rest in lower case.
func normalize(value string) (string, valueKind) {
	parts := pieces(value)
	if len(parts) == 1 {
		return normalizePiece(parts[0])
	}
	for i, p := range parts {
		parts[i], _ = normalizePiece(p)
	}
	return strings.Join(parts, " "), compound
}

func normalizePiece(p string) (string, valueKind) {
	if loc := colorValue().FindStringIndex(p); loc != nil && loc[0] == 0 && loc[1] == len(p) {
		if c, err := parseColor(p); err == nil {
			return c.hex(), colored
		}
	}
	m := lengthValue().FindStringSubmatch(p)
	if m == nil {
		return strings.ToLower(p), keyword
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	unit := m[2]
	switch {
	case n == 0:
		return "0", keyword
	case unit == "rem":
		n, unit = n*remPixels, "px"
	}
	return strconv.FormatFloat(n, 'g', -1, 64) + unit, length
}

// writtenColors is each color value writes out, inside a function too.
func writtenColors(value string) []string {
	return colorsIn(colorless().ReplaceAllString(quoted().ReplaceAllString(value, ""), ""))
}

// colorsIn is each color in text. rgb(from #abc r g b) is none itself, and
// holds one.
func colorsIn(text string) []string {
	var out []string
	for _, c := range colorValue().FindAllString(text, -1) {
		if _, err := parseColor(c); err == nil {
			out = append(out, c)
		} else if _, args, ok := strings.Cut(c, "("); ok {
			out = append(out, colorsIn(args)...)
		}
	}
	return out
}

// pieces is value's parts between the spaces and commas outside its
// parentheses, each comma a part.
func pieces(value string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i <= len(value); i++ {
		if i < len(value) {
			depth = nest(depth, value[i])
			if depth > 0 || value[i] != ' ' && value[i] != ',' {
				continue
			}
		}
		if start < i {
			out = append(out, value[start:i])
		}
		if i < len(value) && value[i] == ',' {
			out = append(out, ",")
		}
		start = i + 1
	}
	return out
}
