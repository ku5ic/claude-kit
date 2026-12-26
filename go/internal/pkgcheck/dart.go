package pkgcheck

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

// dartPackage is the package a Dart import or export names.
var dartPackage = regexp.MustCompile(`(?m)^\s*(?:import|export)\s+['"]package:(\w+)/`)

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
	matches := dartPackage.FindAllStringSubmatch(dartCode(src), -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// dartText is where a comment or a string starts in Dart, or a whole string on
// one line. A raw one's backslash escapes nothing.
var dartText = regexp.MustCompile(`//[^\n]*|/\*|'''|"""|\br'[^'\n]*'|\br"[^"\n]*"|'(?:\\.|[^'\\\n])*'|"(?:\\.|[^"\\\n])*"`)

// dartCode is src without its comments and multi-line strings.
func dartCode(src string) string {
	var code strings.Builder
	for {
		at := dartText.FindStringIndex(src)
		if at == nil {
			code.WriteString(src)
			return code.String()
		}
		code.WriteString(src[:at[0]])
		text := src[at[0]:at[1]]
		src = src[at[1]:]
		switch {
		case text == "/*":
			src = afterComment(src)
		case text == "'''" || text == `"""`:
			_, src, _ = strings.Cut(src, text)
		case !strings.HasPrefix(text, "//"):
			code.WriteString(text)
		}
	}
}

// dartComment is where a block comment opens or closes. They nest in Dart.
var dartComment = regexp.MustCompile(`/\*|\*/`)

// afterComment is what follows the block comment src is in.
func afterComment(src string) string {
	for depth := 1; depth > 0; {
		at := dartComment.FindStringIndex(src)
		if at == nil {
			return ""
		}
		if src[at[0]] == '/' {
			depth++
		} else {
			depth--
		}
		src = src[at[1]:]
	}
	return src
}
