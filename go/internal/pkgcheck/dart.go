package pkgcheck

import (
	"path/filepath"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

var (
	// dartPackage is the package a Dart import or export names.
	dartPackage = regexp.MustCompile(`(?m)^\s*(?:import|export)\s+['"]package:(\w+)/`)
	// tripleQuoted is a multi-line string in Dart and Python, which may hold
	// code of its own.
	tripleQuoted = regexp.MustCompile(`(?s)'''.*?'''|""".*?"""`)
)

// dartUndeclared is each package an edit of path adds an import or export
// of that the nearest pubspec.yaml doesn't declare.
func dartUndeclared(path, before, after string) []string {
	names := added(dartPackages(before), dartPackages(after))
	if len(names) == 0 {
		return nil
	}
	file := fsx.FindUp(filepath.Dir(path), "/", "pubspec.yaml")
	if file == "" {
		return nil
	}
	pubspec, err := sources.DecodeErr[map[string]any](file, yaml.Unmarshal)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(names, func(name string) bool {
		if pubspec["name"] == name {
			return true
		}
		return slices.ContainsFunc([]string{"dependencies", "dev_dependencies", "dependency_overrides"}, func(kind string) bool {
			deps, _ := pubspec[kind].(map[string]any)
			_, ok := deps[name]
			return ok
		})
	})
}

func dartPackages(src string) []string {
	matches := dartPackage.FindAllStringSubmatch(tripleQuoted.ReplaceAllString(src, ""), -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}
