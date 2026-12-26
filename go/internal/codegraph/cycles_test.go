package codegraph

import (
	"path/filepath"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// Each group of modules that reach one another is one cycle, whatever its
// length, listed by its edges; a module that only imports into it isn't in it.
func TestDepsWritesCyclesOfAnyLength(t *testing.T) {
	t.Parallel()
	files := map[string]string{"a/i.js": "", "b/i.js": "", "c/i.js": "", "d/i.js": "", "x/i.js": "", "y/i.js": ""}
	out, _ := deps(t, files, "a/i.js\t\"../b/i.js\"\nb/i.js\t\"../c/i.js\"\nc/i.js\t\"../a/i.js\"\nd/i.js\t\"../a/i.js\"\n"+
		"x/i.js\t\"../y/i.js\"\ny/i.js\t\"../x/i.js\"\n", nil)
	want := "cycle\tprod_imports\tsource\ttarget\ttop_prod_file\n" +
		"1\t1\ta\tb\ta/i.js\n1\t1\tb\tc\tb/i.js\n1\t1\tc\ta\tc/i.js\n" +
		"2\t1\tx\ty\tx/i.js\n2\t1\ty\tx\ty/i.js\n"
	if got := testutil.Read(t, filepath.Join(out, "cycles.tsv")); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A test may import upward, so an edge only tests hold closes no cycle.
func TestDepsLeavesATestOnlyCycleOut(t *testing.T) {
	t.Parallel()
	files := map[string]string{"a/i.js": "", "a/i.test.js": "", "b/i.js": ""}
	out, _ := deps(t, files, "a/i.test.js\t\"../b/i.js\"\nb/i.js\t\"../a/i.js\"\n", nil)
	if got := testutil.Read(t, filepath.Join(out, "cycles.tsv")); got != "cycle\tprod_imports\tsource\ttarget\ttop_prod_file\n" {
		t.Errorf("a test-only cycle is listed:\n%s", got)
	}
}
