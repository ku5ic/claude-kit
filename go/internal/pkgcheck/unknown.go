package pkgcheck

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/codegraph"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
)

// Unknown is each import an edit of path adds that nothing provides, in
// Python and Ruby, where an import's name may differ from its package's: not
// the language, an installed or declared package, or this repository, and
// no package on the registry has the name. nil for any other file, and
// whenever one of those can't be told.
func (l *Lookups) Unknown(skipDirs []string, path, before, after string) []string {
	if l.root == "" || skipped(skipDirs, path) {
		return nil
	}
	switch codegraph.Ecosystem(path) {
	case "python":
		return l.pythonUnknown(path, before, after)
	case "ruby":
		return l.rubyUnknown(path, before, after)
	}
	return nil
}

// imports is group's text for each match of re in src, whose first group is
// the line's indentation. An indented import is left out of a file with a
// match of fallback, which handles one that isn't there.
func imports(re, fallback *regexp.Regexp, group int, src string) []string {
	handled := fallback.MatchString(src)
	var out []string
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		if m[group] != "" && (!handled || m[1] == "") {
			out = append(out, m[group])
		}
	}
	return out
}

// localNames is the name of every directory in the repository and, without
// its extension, of every file with one of exts, those git ignores included
// beside path or above it. ok is false when git can't list them.
func (l *Lookups) localNames(file string, exts ...string) (names map[string]bool, ok bool) {
	files, err := git.Files(l.root)
	if err != nil {
		return nil, false
	}
	names = map[string]bool{}
	add := func(name string) {
		if ext := path.Ext(name); slices.Contains(exts, ext) {
			names[strings.TrimSuffix(name, ext)] = true
		}
	}
	for _, f := range files {
		add(path.Base(f))
		for dir := path.Dir(f); dir != "." && !names[dir]; dir = path.Dir(dir) {
			names[path.Base(dir)] = true
		}
	}
	for dir := range fsx.Up(filepath.Dir(file), l.root) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.IsDir() {
				names[e.Name()] = true
			}
			add(e.Name())
		}
	}
	return names, true
}
