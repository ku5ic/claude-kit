package bashglob

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMatchReadsAPatternAsBashDoes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pattern, s string
		want       bool
	}{
		{"*.ts", "a.ts", true},
		{"*.ts", "dir/a.ts", true}, // * crosses / in [[ == ]]
		{"*.test.*", "a.test.tsx", true},
		{"test_*.py", "test_x.py", true},
		{".env.*", ".env.local", true},
		{".env.*", ".env", false},
		{"?.go", "a.go", true},
		{"[ab].go", "b.go", true},
		{"[!ab].go", "c.go", true},
		{"[!ab].go", "a.go", false},
		{"[]x].go", "].go", true},
		{`\*.go`, "*.go", true},
		{`\*.go`, "a.go", false},
		{"a.(b)", "a.(b)", true},
		{"id_*", "id_ed25519", true},
		{"a***c", "abc", true},
		{`\**`, "*a", true},
		{`\**`, "a", false},
		{"*ü*", "aüb", true},
		{"*ü*", "a\u00c3b", false},
		{`*\ü*`, "aüb", true},
		{`*\ü*`, "aub", false},
		{"[ü].go", "ü.go", true},
		{"ü?", "üé", true},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.s); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.s, got, c.want)
		}
	}
}

// A cut is where the pattern before it matches the whole text, and a pattern of
// many characters is read once.
func TestPrefixesCutsAPatternWhereItsStartMatches(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		pattern, s string
		want       []int
	}{
		{"./src/*", ".", []int{1}},
		{"*/.zshrc", "/home/me", []int{1}},
		{"/*/.zshrc", "/home/me", []int{2}},
		{"*me*/x", "/home/me", []int{1, 3, 4}},
		{"?/a", ".", []int{1}},
		{"***/a", ".", []int{3}},
		{"[.x]/a", ".", []int{4}},
		{"[/a", "[", []int{1}},
		{`\./a`, ".", []int{2}},
		{"/h?/a", "/h\u00e9", []int{3}},
		{"/a", "", []int{0}},
		{"src/*", ".", nil},
		{"", "a", nil},
	} {
		if got := Prefixes(c.pattern, c.s); !slices.Equal(got, c.want) {
			t.Errorf("Prefixes(%q, %q) = %v, want %v", c.pattern, c.s, got, c.want)
		}
	}
}

func TestMatchFromManyGoroutines(t *testing.T) {
	t.Parallel()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			if got := Match(fmt.Sprintf("*.%d", i), "a.0"); got != (i == 0) {
				t.Errorf("Match(*.%d, a.0) = %v", i, got)
			}
		})
	}
	wg.Wait()
}

func TestBracesExpandsAsAShellOrRgDoes(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"a.ts":       {"a.ts"},
		"*.{ts,js}":  {"*.ts", "*.js"},
		"{a,{b,c}}":  {"a", "b", "c"},
		"{a,b}{1,2}": {"a1", "a2", "b1", "b2"},
		"{a..c}":     {"a", "b", "c"},
		"{3..1}":     {"1", "2", "3"},
		"{a}":        {"a", "{a}"},
		"{{a}}":      {"a", "{a}", "{a}", "{{a}}"},
		"{a},b}":     {"a}", "b"},
		"{a,b":       {"{a,b"},
	}
	for glob, want := range cases {
		if got, ok := Braces(glob); !ok || !slices.Equal(got, want) {
			t.Errorf("Braces(%q) = %q, %v; want %q", glob, got, ok, want)
		}
	}
}

func TestBracesStopsAtItsCap(t *testing.T) {
	t.Parallel()
	for groups, wantOK := range map[int]bool{10: true, 11: false} {
		got, ok := Braces(strings.Repeat("{a,b}", groups))
		if ok != wantOK || len(got) != maxBraces {
			t.Errorf("%d groups: %d names, %v; want %d, %v", groups, len(got), ok, maxBraces, wantOK)
		}
	}
}

// The Grep hook has 5 seconds, and one its timeout ends lets the search
// through, so no glob may take the time its names would.
func TestBracesTakesNoLongerForDeepOrManyGroups(t *testing.T) {
	t.Parallel()
	for name, glob := range map[string]string{
		"nested":       strings.Repeat("{", 5000) + ".pem" + strings.Repeat("}", 5000),
		"side by side": strings.Repeat("{a}", 10_000),
		"nested lists": strings.Repeat("{a,", 5000) + "b" + strings.Repeat("}", 5000),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			got, ok := Braces(glob)
			if ok || len(got) != maxBraces {
				t.Errorf("%d names, %v; want %d, false", len(got), ok, maxBraces)
			}
			if took := time.Since(start); took > 2*time.Second {
				t.Errorf("took %s", took)
			}
		})
	}
}
