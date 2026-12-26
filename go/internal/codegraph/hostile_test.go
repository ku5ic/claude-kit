package codegraph

import (
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// A small file mustn't become gigabytes of names, nor minutes of work. Each
// text is one the scan took over 3 seconds or 700 MB on.
func TestAHostileFileStaysCheap(t *testing.T) {
	t.Parallel()
	size := func(specs []spec) int {
		total := 0
		for _, s := range specs {
			total += len(s.path)
		}
		return total
	}
	for name, run := range map[string]func() int{
		"a long prefix before a group": func() int {
			return size(rawSpecs(".rs", "use "+strings.Repeat("a", 100_000)+"::{"+strings.Repeat("b,", 20_000)+"};"))
		},
		"groups inside groups": func() int {
			return size(rawSpecs(".rs", "use "+strings.Repeat("{", 100_000)))
		},
		"a long module before names": func() int {
			return size(rawSpecs(".py", "from "+strings.Repeat("a", 100_000)+" import "+strings.Repeat("b,", 20_000)))
		},
		"a long dotted name": func() int {
			return size(rawSpecs(".py", "import "+strings.Repeat("a.", 40_000)+"a"))
		},
		"many names in one file": func() int {
			total := 0
			for _, s := range newGraph(t.TempDir(), nil).specsOf([]found{{"a.rs", "use " + strings.Repeat("a", 500) + "::{" + strings.Repeat("b,", 200_000) + "};", 1}}) {
				total += len(s.path)
			}
			return total
		},
		"Scala packages, one in the other": func() int {
			total := 0
			for _, name := range scalaClause.declared([]byte(strings.Repeat("package a\n", 40_000))) {
				total += len(name)
			}
			return total
		},
		"Swift targets that never close": func() int {
			p := &packages{root: t.TempDir()}
			testutil.Put(t, p.root, "Package.swift", strings.Repeat(".target(\n", 40_000))
			return len(p.swiftTargets("Package.swift", nil))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			if total := run(); total > 12<<20 {
				t.Errorf("%d bytes of names", total)
			}
			if took := time.Since(start); took > 10*time.Second { // under -race too
				t.Errorf("took %s", took)
			}
		})
	}
}

// The limit holds while the names are made. Cut afterwards, they'd already
// have filled memory.
func TestTheSpecLimitHoldsDuringExpansion(t *testing.T) {
	t.Parallel()
	items := strings.Repeat("b,", 2*maxSpecs)
	for name, got := range map[string][]string{
		"a group":              expandGroups("a::{"+items+"}", maxDepth, maxSpecs),
		"a group in a group":   expandGroups("a::{c::{"+items+"},d::{"+items+"}}", maxDepth, maxSpecs),
		"a Python import line": pythonFrom("a import "+items, maxSpecs),
	} {
		if len(got) != maxSpecs {
			t.Errorf("%s: %d names, want %d", name, len(got), maxSpecs)
		}
	}
}

// The limits leave ordinary imports whole.
func TestTheLimitsPassOrdinaryImports(t *testing.T) {
	t.Parallel()
	if got := rawSpecs(".rs", "use a::{b::{c::{d, e}, f}, g::{self, h}};"); len(got) != 5 {
		t.Errorf("nested groups: %v", got)
	}
	if got := rawSpecs(".rs", "use windows::{"+strings.Repeat("Win32::Foundation::HANDLE, ", 3_000)+"};"); len(got) != 3_000 {
		t.Errorf("a long group: %d names", len(got))
	}
}
