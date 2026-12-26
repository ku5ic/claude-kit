package main

import (
	"errors"
	"go/build"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// layers is each package's layer. A package imports only from lower
// layers, so a change to one never ripples upward. testutil has no layer:
// only test files may import it.
var layers = map[string]int{
	"internal/fsx":             0,
	"internal/proc":            0,
	"internal/md":              0,
	"internal/layout":          0,
	"internal/lazyre":          0,
	"internal/bashglob":        0,
	"internal/cache":           0,
	"internal/adr":             1,
	"internal/planfile":        1,
	"internal/compress":        4,
	"internal/config":          1,
	"internal/git":             1,
	"internal/transcript":      1,
	"internal/sessions":        2,
	"internal/kitcmd":          1,
	"internal/kitlog":          1,
	"internal/resolve/kittool": 1,
	"internal/project":         3,
	"internal/guard":           2,
	"internal/cite":            2,
	"internal/sources":         2,
	"internal/claudecli":       2,
	"internal/connector":       2,
	"internal/attribution":     2,
	"internal/scratchdir":      4,
	"internal/pkgcheck":        4,
	"internal/design":          4,
	"internal/stats":           2,
	"internal/hook":            3,
	"internal/resolve":         3,
	"internal/classify":        3,
	"internal/slop":            3,
	"internal/claims":          3,
	"internal/weaken":          3,
	"internal/gapfill":         4,
	"internal/doctor":          4,
	"internal/enforce":         5,
	"internal/run":             6,
	"internal/bashguard":       7,
	"internal/hooks":           7,
	"internal/stackctx":        6,
	"internal/explain":         8,
	"internal/draft":           8,
	"internal/rotate":          3, // beside project, so finding a path never imports what deletes files
	"internal/vcsread":         2,
	"internal/blast":           8,
	"internal/about":           4,
	"internal/codegraph":       3,
	"internal/chatbundle":      8,
	"internal/status":          8,
	"internal/gitbase":         8,
	"internal/detect":          5,
	"cmd/kit":                  9,
}

// onlyFor names the packages that may import one, where the layers allow
// more. A package that only matches globs has no use for the credential rules.
var onlyFor = map[string][]string{
	"internal/guard": {"internal/gapfill", "internal/bashguard", "internal/hooks", "cmd/kit"},
}

func TestImportsGoDown(t *testing.T) {
	t.Parallel()
	const module = "github.com/ku5ic/claude-kit/go/"
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(root, func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if d.Name() == "testdata" {
			return filepath.SkipDir // fixtures, never built
		}
		pkg, err := build.ImportDir(dir, 0)
		if _, none := errors.AsType[*build.NoGoError](err); none {
			return nil
		}
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, dir)
		if rel == "internal/testutil" || strings.HasPrefix(rel, "e2e") {
			return nil
		}
		layer, ok := layers[rel]
		if !ok {
			t.Errorf("%s has no layer", rel)
			return nil
		}
		for _, imp := range pkg.Imports {
			dep, ok := strings.CutPrefix(imp, module)
			if !ok {
				continue
			}
			edge := rel + " -> " + dep
			depLayer, known := layers[dep]
			importers, limited := onlyFor[dep]
			switch {
			case !known:
				t.Errorf("%s: %s has no layer", edge, dep)
			case depLayer >= layer:
				t.Errorf("%s: layer %d imports layer %d", edge, layer, depLayer)
			case limited && !slices.Contains(importers, rel):
				t.Errorf("%s: only %s may import it", edge, strings.Join(importers, ", "))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
