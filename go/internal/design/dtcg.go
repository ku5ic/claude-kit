package design

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// fileToken is one token of a design tokens file: its path, its value as
// CSS writes one, and the offset its value starts at.
type fileToken struct {
	name, value string
	offset      int
}

// isTokensFile is whether path has a design tokens file's extension
// (https://www.designtokens.org/tr/2025.10/format/).
func isTokensFile(path string) bool {
	return strings.HasSuffix(path, ".tokens.json") || strings.HasSuffix(path, ".tokens")
}

// jsonString is a JSON string, with its colon in the group when it's a key.
var jsonString = lazyre.New(`"(?:\\.|[^"\\])*"(\s*:)?`)

// referring is a design tokens file's text without what names a token and
// uses none: its keys and its descriptions.
func referring(text string) string {
	var spans [][]int
	described := false
	for _, m := range jsonString().FindAllStringSubmatchIndex(text, -1) {
		if key := m[2] >= 0; key || described {
			spans = append(spans, m[:2])
			described = key && text[m[0]:m[2]] == `"$description"`
		}
	}
	return blank(text, spans)
}

// tokensFile is each token data holds.
func tokensFile(data []byte) ([]fileToken, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	switch t, err := dec.Token(); {
	case err != nil:
		return nil, err
	case t != json.Delim('{'):
		return nil, errors.New("not a JSON object")
	}
	var out []fileToken
	return out, group(dec, nil, &out)
}

// group reads the rest of the object dec is in, the token or group at path.
func group(dec *json.Decoder, path []string, out *[]fileToken) error {
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := t.(string)
		offset := int(dec.InputOffset())
		var raw json.RawMessage
		// $root names a token inside a group; any other $ key is the format's.
		if key != "$root" && strings.HasPrefix(key, "$") || key == "value" {
			if err := dec.Decode(&raw); err != nil {
				return err
			}
			if key == "$value" || key == "value" {
				*out = append(*out, fileToken{strings.Join(path, "."), cssValue(raw), offset})
			}
			continue
		}
		if t, err = dec.Token(); err != nil {
			return err
		}
		switch t {
		case json.Delim('{'):
			err = group(dec, append(slices.Clip(path), key), out)
		case json.Delim('['):
			err = skipArray(dec)
		}
		if err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

// skipArray reads the rest of the array dec is in.
func skipArray(dec *json.Decoder) error {
	var skip json.RawMessage
	for dec.More() {
		if err := dec.Decode(&skip); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

// cssValue is a token's value as CSS writes it: a color or a dimension
// object in its CSS form, any other as its text.
func cssValue(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var v struct {
		ColorSpace string
		Components []any
		Alpha      *float64
		Value      any
		Unit       string
	}
	if json.Unmarshal(raw, &v) == nil {
		if v.Unit != "" {
			return fmt.Sprint(v.Value, v.Unit)
		}
		if css := cssColor(v.ColorSpace, v.Components, v.Alpha); css != "" {
			return css
		}
	}
	var compact bytes.Buffer
	if json.Compact(&compact, raw) != nil {
		return string(raw)
	}
	return compact.String()
}

// colorSpaces is the CSS function of each color space parseColor reads.
var colorSpaces = map[string]string{"srgb": "rgb", "hsl": "hsl", "oklch": "oklch"}

// cssColor is a color object in CSS, "" for a space parseColor can't read.
func cssColor(space string, components []any, alpha *float64) string {
	name, ok := colorSpaces[space]
	if !ok {
		return ""
	}
	parts := make([]string, len(components))
	for i, c := range components {
		if n, isNumber := c.(float64); isNumber && space == "srgb" {
			c = fmt.Sprintf("%g%%", n*100)
		}
		parts[i] = fmt.Sprint(c)
	}
	args := strings.Join(parts, " ")
	if alpha != nil && *alpha != 1 {
		args += fmt.Sprintf(" / %g", *alpha)
	}
	return name + "(" + args + ")"
}
