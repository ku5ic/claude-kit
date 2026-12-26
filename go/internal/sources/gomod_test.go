package sources

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestGoDirectivesReadsLinesAndBlocks(t *testing.T) {
	t.Parallel()
	mod := filepath.Join(t.TempDir(), "go.mod")
	testutil.Write(t, mod, `module "ex.com/m" // quoted

go 1.27

require ex.com/a v1.0.0
require (
	ex.com/b v1.2.0 // indirect
	// ex.com/commented v1.0.0
)
replace ex.com/b => ../b
exclude ex.com/c v1.0.0
tool (
	ex.com/d/cmd/d
)
use "./a b//c" // quoted
use (
	`+"`./d e`"+`
	./f//comment
)
`)
	want := map[string][]string{
		"module": {"ex.com/m"}, "go": {"1.27"}, "require": {"ex.com/a", "ex.com/b"},
		"replace": {"ex.com/b"}, "exclude": {"ex.com/c"}, "tool": {"ex.com/d/cmd/d"},
		"use": {"./a b//c", "./d e", "./f"},
	}
	if got := GoDirectives(mod); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := GoDirectives(mod + ".none"); len(got) != 0 {
		t.Errorf("a missing file gives %v, want none", got)
	}
}
