package slop

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fileRules scans after, as written over before at path, and returns the
// line:rule of each hit.
func fileRules(t *testing.T, d *Detector, path, before, after string) []string {
	t.Helper()
	segs, _, ok := Segments(path, before, after)
	if !ok {
		t.Fatalf("%s: no reader", path)
	}
	var got []string
	for _, h := range d.Scan(segs, "file").Hits {
		got = append(got, fmt.Sprintf("%d:%s", h.Line, h.Rule))
	}
	return got
}

func lines(ls ...string) string { return strings.Join(ls, "\n") }

func TestComments(t *testing.T) {
	t.Parallel()
	d := detector(t)
	cases := []struct {
		name, path, text string
		want             []string
	}{
		{"go line comment", "a.go", lines(
			"// Run serves as the entry point.",
			`x := "// serves as the string"`,
			`url := http://x.dev // plain`,
		), []string{"1:copula"}},
		{"go block comment", "a.go", lines(
			"/* The cache",
			"   serves as the store. */",
			"y := 2 /* stands as a marker */ + 1",
		), []string{"2:copula", "3:copula"}},
		{"code span in a comment", "a.go", "// The regexp matches `serves as a`.", nil},
		{"python docstring and hash", "a.py", lines(
			`def f():`,
			`    """Load the file.`,
			`    Reads it once, ensuring the cache stays warm."""`,
			`    s = "# serves as the"  # it serves as the key`,
		), []string{"3:ing-tail", "4:copula"}},
		{"shell", "a.sh", lines(
			`echo $# ${#x}`,
			`# I hope this helps`,
		), []string{"2:hope-helps"}},
		{"shebang without an extension", "bin/kit", lines(
			"#!/usr/bin/env bash",
			`echo "I hope this helps"`,
			"# I hope this helps",
		), []string{"3:hope-helps"}},
		{"yaml value is not prose", "a.yml", lines(
			`match: '(?i)\bserves as the\b'`,
			`fix: is # serves as the comment`,
		), []string{"2:copula"}},
		{"jsx comment", "a.tsx", `return <div>{/* serves as the root */}</div>`, []string{"1:copula"}},
		{"html comment", "a.html", "<!-- I hope this helps -->", []string{"1:hope-helps"}},
		{"sql line and block comments, not strings or identifiers", "a.sql", lines(
			"-- I hope this helps",
			`SELECT '-- I hope this helps' AS "-- I hope this helps";`,
			"SELECT 1 /* stands as a marker */ + 1;",
		), []string{"1:hope-helps", "3:copula"}},
		{"python string closing at a line start isn't a docstring", "a.py", lines(
			`s = """`,
			`# serves as the heading`,
			`"""`,
			`boasts = 3  # it serves as the key`,
		), []string{"4:copula"}},
		{"template literal lines aren't comments", "a.ts", lines(
			"const md = `",
			"// this serves as the text",
			"`; // it serves as the key",
		), []string{"3:copula"}},
		{"template literal opened and closed on one line", "a.ts", "const s = `x`; // it serves as the key", []string{"1:copula"}},
		{"a template literal's ${} holding a nested template", "a.ts",
			"const s = `a ${b ? `it's` : \"y\"} c`; // it serves as the key", []string{"1:copula"}},
		{"a template literal's ${} holding a backtick-free brace", "a.ts",
			"const s = `${ {a: 1}.a }`; // it serves as the key", []string{"1:copula"}},
		{"a rust lifetime isn't a quote", "a.rs", lines(
			"fn f(x: &'static str) {} // it serves as the key",
			"let c = '/'; // it serves as the key",
		), []string{"1:copula", "2:copula"}},
		{"heredoc lines aren't comments", "a.sh", lines(
			`cat <<-'EOF' # it serves as the key`,
			`# serves as the heading`,
			`EOF`,
			`# I hope this helps`,
		), []string{"1:copula", "4:hope-helps"}},
		{"lua long and short comments", "a.lua", lines(
			"--[[ The cache",
			"   serves as the store. ]]",
			`local s = "-- serves as the string" -- it serves as the key`,
		), []string{"2:copula", "3:copula"}},
		{"lua leveled comment and long strings", "a.lua", lines(
			"--[==[ a ]] inside",
			"   serves as the store. ]==]",
			"local help = [[",
			"Usage -- it serves as the key \\]]",
			`local s = [=[ -- serves as the ]=] -- it serves as the key`,
		), []string{"2:copula", "5:copula"}},
		{"astro frontmatter and markup comments", "a.astro", lines(
			"---",
			"// it serves as the key",
			"---",
			"<!-- I hope this helps -->",
		), []string{"2:copula", "4:hope-helps"}},
		{"c++ header", "a.hh", "int x; // it serves as the key", []string{"1:copula"}},
		{"yaml merge key isn't a heredoc", "a.yml", lines(
			`<<: *base`,
			`# I hope this helps`,
		), []string{"2:hope-helps"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := fileRules(t, d, c.path, "", c.text); !slices.Equal(got, c.want) {
				t.Errorf("hits = %v, want %v", got, c.want)
			}
		})
	}
}

func TestUI(t *testing.T) {
	t.Parallel()
	d := detector(t)
	cases := []struct {
		name, path, text string
		want             []string
	}{
		{"lorem ipsum", "Hero.tsx", `<p>Lorem ipsum dolor sit amet</p>`, []string{"1:ui-placeholder"}},
		{"default gradient", "Hero.tsx", `<div className="bg-gradient-to-r from-purple-500 to-blue-500">`, []string{"1:ui-default-gradient"}},
		{"gradient text", "Hero.vue", `<h1 class="bg-clip-text text-transparent">`, []string{"1:ui-gradient-text"}},
		{"marketing verb", "Hero.jsx", `<h2>Supercharge your workflow</h2>`, []string{"1:ui-marketing"}},
		{"emoji in a button", "Cta.tsx", "<button>Start " + string(rune(0x1F680)) + "</button>", []string{"1:ui-emoji-label"}},
		// False positives from the design reference: tokens and one-sided
		// palette classes are choices, not tells.
		{"brand token", "theme.css", `--color-brand: #7c3aed;`, nil},
		{"elevation variant", "Card.tsx", `<Card variant="elevated">`, nil},
		{"one palette class", "Badge.tsx", `<span className="bg-purple-500 rounded-lg shadow-md">`, nil},
		{"prose rules skip code", "Card.tsx", `const label = "it serves as the entry point";`, nil},
		{"ui rules skip non-UI files", "theme.go", `// from-purple-500 to-blue-500`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := fileRules(t, d, c.path, "", c.text); !slices.Equal(got, c.want) {
				t.Errorf("hits = %v, want %v", got, c.want)
			}
		})
	}
}

// A UI file's code lines are scanned raw for the ui rules but aren't prose,
// so they don't dilute the density of its comments.
func TestUIDensityCountsOnlyProse(t *testing.T) {
	t.Parallel()
	comment := "// A robust, meticulous, comprehensive tool."
	text := comment + strings.Repeat("\n<div className=\"p-4 flex items-center gap-2\">x</div>", 40)
	for _, path := range []string{"a.ts", "a.tsx"} {
		segs, _, _ := Segments(path, "", text)
		if r := detector(t).Scan(segs, "file"); !r.Dense {
			t.Errorf("%s: score %.1f, want dense", path, r.Score)
		}
	}
}

func TestAddedLines(t *testing.T) {
	t.Parallel()
	d := detector(t)
	old := lines(
		"# Notes",
		"",
		"The hook serves as the entry point.",
		"",
		"```text",
		"example",
		"```",
	)
	cases := []struct {
		name, after string
		want        []string
	}{
		{"old slop doesn't block a new line", strings.Replace(old, "# Notes", "# Notes\n\nA plain line.", 1), nil},
		{"a new tell is found", old + "\n\nI hope this helps.", []string{"9:hope-helps"}},
		{"a tell inside an existing fence", strings.Replace(old, "example", "example\nI hope this helps.", 1), nil},
		{"a duplicated old line counts as added", old + "\n\nThe hook serves as the entry point.", []string{"9:copula"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := fileRules(t, d, "notes.md", old, c.after); !slices.Equal(got, c.want) {
				t.Errorf("hits = %v, want %v", got, c.want)
			}
		})
	}
}

func TestCarried(t *testing.T) {
	t.Parallel()
	d := detector(t)
	old := lines("# Notes", "", "The hook serves as the entry point.")
	cases := []struct {
		name, after string
		want        []string
	}{
		{"an edited line keeps its old tell", strings.Replace(old, "hook", "Hook", 1), nil},
		{"a moved line keeps its old tell", lines("The hook serves as the entry point.", "", "# Notes"), nil},
		{"a second tell on the edited line blocks", strings.Replace(old, "point.", "point. I hope this helps.", 1), []string{"3:hope-helps"}},
		{"a copy of an old line blocks", old + "\n\nThe hook serves as the entry point.", []string{"5:copula"}},
		{"a tell moved onto an unrelated line blocks", lines("# Notes", "", "A cache serves as a buffer."), []string{"3:copula"}},
		{"a rewritten line keeping the tell passes", lines("# Notes", "", "The hook serves as the entry point for now."), nil},
		{"an edit that adds the same tell again blocks one", strings.Replace(old, "point.", "point, and serves as a gate.", 1), []string{"3:copula"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			segs, _, _ := Segments("notes.md", old, c.after)
			var got []string
			for _, h := range d.Carried("notes.md", old, c.after, "file", d.Blocking(d.Scan(segs, "file"))) {
				got = append(got, fmt.Sprintf("%d:%s", h.Line, h.Rule))
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("hits = %v, want %v", got, c.want)
			}
		})
	}
}

func TestAllowMarkerInCode(t *testing.T) {
	t.Parallel()
	d := detector(t)
	before := lines(
		"// unslop: allow quoting the research",
		"var tell = 1",
	)
	after := lines(
		"// unslop: allow quoting the research",
		"// I hope this helps",
		"var tell = 1",
		"// I hope this helps",
	)
	segs, allows, _ := Segments("a.go", before, after)
	if len(allows) != 0 {
		t.Errorf("an old marker logged again: %+v", allows)
	}
	var got []int
	for _, h := range d.Scan(segs, "file").Hits {
		got = append(got, h.Line)
	}
	if !slices.Equal(got, []int{4}) {
		t.Errorf("hit lines = %v, want [4]", got)
	}
}

func TestNoReader(t *testing.T) {
	t.Parallel()
	if _, _, ok := Segments("logo.png", "", "x"); ok {
		t.Error("png has a reader")
	}
}
