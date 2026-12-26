package layout

import "testing"

func TestPath(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"src/a b.go":               "src/a b.go",
		"docs/caf\u00e9/\u65e5.md": "docs/caf\u00e9/\u65e5.md",
		"a\nfake: line":            `"a\nfake: line"`,
		"z\x1b[2J.py":              `"z\x1b[2J.py"`,
		"x\u202ecod.py":            `"x\u202ecod.py"`,
		"bad\xff.py":               `"bad\xff.py"`,
	} {
		if got := Path(in); got != want {
			t.Errorf("Path(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestPrintable(t *testing.T) {
	t.Parallel()
	const in = "- [ ] one\x1b]0;title\x07\r\n\ttwo \u202eback\u200b"
	if got, want := Printable(in), "- [ ] one]0;title\n\ttwo back"; got != want {
		t.Errorf("Printable = %q, want %q", got, want)
	}
	if got, want := PrintableLine(in), "- [ ] one]0;titletwo back"; got != want {
		t.Errorf("PrintableLine = %q, want %q", got, want)
	}
}
