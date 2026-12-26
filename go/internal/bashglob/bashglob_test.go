package bashglob

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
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
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.s); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.s, got, c.want)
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
