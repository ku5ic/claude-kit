package codegraph

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// JSExtensions and TSExtensions are each language's file extensions.
var (
	JSExtensions = []string{"js", "jsx", "mjs", "cjs"}
	TSExtensions = []string{"ts", "tsx", "mts", "cts"}
)

// scanned is the extensions ast-grep reads, by its defaults, as one of
// importRules' languages.
var scanned = set(".js", ".jsx", ".mjs", ".cjs", ".ts", ".mts", ".cts", ".tsx", ".vue", ".svelte", ".astro", ".py", ".go", ".rs",
	".java", ".swift", ".scala", ".sc", ".kt", ".kts", ".cs", ".php", ".c", ".h", ".cc", ".cpp", ".cxx",
	".hpp", ".hh", ".hxx", ".rb", ".lua", ".dart", ".ex", ".exs")

// families groups the extensions whose files import each other, past
// ecosystems: a .java file imports a .kt one, a .cpp file a .h one.
var families = map[string]string{
	".java": "jvm", ".kt": "jvm", ".kts": "jvm", ".scala": "jvm", ".sc": "jvm", ".groovy": "jvm",
	".c": "c", ".h": "c", ".cc": "c", ".cpp": "c", ".cxx": "c", ".hpp": "c", ".hh": "c", ".hxx": "c",
	".ex": "elixir", ".exs": "elixir",
}

// family is the import family of p's extension: its ecosystem, else its
// families group, else the extension itself.
func family(p string) string {
	ext := path.Ext(p)
	if e := ecosystems[ext]; e != "" {
		return e
	}
	if f := families[ext]; f != "" {
		return f
	}
	return ext
}

// Scans reports whether Importers reads file's language.
func Scans(file string) bool { return scanned[path.Ext(file)] }

// Extensions is every extension Importers reads, sorted, each with its dot.
func Extensions() []string { return slices.Sorted(maps.Keys(scanned)) }

// Importer is a file that uses the file asked about, the line where it
// does, and how it was matched when that isn't by its own path:
// alias-match, workspace-match, package-match, or same-package.
type Importer struct {
	File  string
	Line  int
	Label string
}

// Uses is who uses a file: its importers, and whether a JS file anywhere
// imports through a non-literal import() or require(), which no scan can
// resolve.
type Uses struct {
	Importers    []Importer
	Unresolvable bool
}

// jsDynamic is an import() or require() whose argument isn't a string literal.
var jsDynamic = lazyre.New(`(^|[^A-Za-z0-9_$.])(import|require)[[:space:]]*\([[:space:]]*[^"'[:space:])]`)

// importsByValue is whether line matches jsDynamic, which is slow, so only a
// line with one of its words is tried.
func importsByValue(line []byte) bool {
	return (bytes.Contains(line, []byte("import")) || bytes.Contains(line, []byte("require"))) && jsDynamic().Match(line)
}

// Importers is who uses file (relative to root), by the resolution Deps
// uses: each import that names a Go file's package or any other file's
// module. Also matched, as Deps can't:
//   - an alias no config resolves, such as "@/" or "$lib/", whose path ends in
//     the file's module (alias-match, as for one a config resolves);
//   - a workspace package's name, or name/subpath, for every file in that
//     package (workspace-match);
//   - an import of a whole package or namespace, for every file that declares
//     it (package-match);
//   - a Go file's package's other files, which use it without an import
//     (same-package), at their package clause;
//   - in a language of clauses, the package's other files that name something
//     the file defines (same-package), at the line that does.
//
// Untracked files that git doesn't ignore count, as they would in a blast
// radius.
func Importers(root, file string, skipDirs []string, stderr io.Writer) (Uses, error) {
	x, err := newUseIndex(root, skipDirs, stderr)
	if err != nil {
		return Uses{}, err
	}
	return x.uses(file), nil
}

// Reach is Importers, and the tests that reach file through any number of
// importers, nearest first. isTest tells a test by its path; the walk stops
// at one.
func Reach(root, file string, skipDirs []string, isTest func(string) bool, stderr io.Writer) (Uses, []string, error) {
	x, err := newUseIndex(root, skipDirs, stderr)
	if err != nil {
		return Uses{}, nil, err
	}
	return x.uses(file), x.testsOf(file, isTest), nil
}

// useIndex is a repo's imports, looked up by what they name.
type useIndex struct {
	root  string
	files []string
	graph *graph
	// byTarget is each import that resolves.
	byTarget map[targetKey][]fileSpec
	// byPath are the npm imports that may name a file by a path no resolver
	// follows: an alias, or a path inside a workspace package.
	byPath []fileSpec
}

func newUseIndex(root string, skipDirs []string, stderr io.Writer) (*useIndex, error) {
	files, err := git.Files(root)
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	imports, err := scanImports(root, files, skipDirs, stderr)
	if err != nil {
		return nil, err
	}
	files = slices.DeleteFunc(files, func(f string) bool { return skipped(f, skipDirs) })
	g := newGraph(root, files)
	specs := g.specsOf(imports)
	g.rankRoots(specs)
	for _, skipped := range g.skippedConfigs() {
		fmt.Fprintln(stderr, "skipped manifest:", layout.PrintableLine(skipped))
	}
	x := &useIndex{root: root, files: files, graph: g, byTarget: map[targetKey][]fileSpec{}}
	for _, fs := range specs {
		if ecosystems[path.Ext(fs.file)] == "npm" {
			_, alias := cutAlias(fs.path)
			if alias || fs.kind == rooted {
				x.byPath = append(x.byPath, fs)
			}
			if alias {
				continue
			}
		}
		x.add(fs, skipDirs)
	}
	return x, nil
}

// targetKey is what an import names, as targetID has it, and the family of
// the file importing it, so a TS import of "lib" never reaches lib/f.go.
type targetKey struct{ family, id string }

// add files fs under what it resolves to.
func (x *useIndex) add(fs fileSpec, skipDirs []string) {
	targets, ok := x.graph.targets(fs.file, fs.spec)
	if !ok {
		return
	}
	for _, target := range targets {
		x.addTarget(fs, target, skipDirs)
	}
}

// addTarget files fs under resolved, one target of its import.
func (x *useIndex) addTarget(fs fileSpec, resolved string, skipDirs []string) {
	tracked := x.graph.tracked
	fam := family(fs.file)
	// A tracked file of another family (./a.css beside a.ts) shares the
	// target's stem but isn't it.
	if resolved == "" || skipped(resolved, skipDirs) || tracked[resolved] && family(resolved) != fam {
		return
	}
	key := targetKey{fam, targetID(fs.file, resolved, tracked)}
	x.byTarget[key] = append(x.byTarget[key], fs)
	if fam != "python" {
		return
	}
	// Importing app.models.user runs app/models/__init__.py first.
	for key.id = dirOf(key.id); key.id != ""; key.id = dirOf(key.id) {
		x.byTarget[key] = append(x.byTarget[key], fs)
	}
}

// uses is who uses file.
func (x *useIndex) uses(file string) Uses {
	uses := Uses{Importers: x.importers(file)}
	for _, n := range x.graph.packages.neighbors(file) {
		if !slices.ContainsFunc(uses.Importers, func(i Importer) bool { return i.File == n.File }) {
			uses.Importers = append(uses.Importers, n)
		}
	}
	if path.Ext(file) == ".go" {
		uses.Importers = append(uses.Importers, samePackage(x.root, file, x.files)...)
	}
	if ecosystems[path.Ext(file)] == "npm" {
		uses.Unresolvable = slices.ContainsFunc(x.files, func(f string) bool {
			return ecosystems[path.Ext(f)] == "npm" && firstLine(filepath.Join(x.root, f), importsByValue) > 0
		})
	}
	return uses
}

// importers is each file that imports file, once, at the first line that
// does.
func (x *useIndex) importers(file string) []Importer {
	var users []Importer
	if ecosystems[path.Ext(file)] == "npm" {
		t := newTarget(x.graph, file)
		for _, fs := range x.byPath {
			if label := t.pathMatch(fs); label != "" {
				users = append(users, Importer{fs.file, fs.line, label})
			}
		}
	}
	for _, fs := range x.byTarget[targetKey{family(file), importTarget(file)}] {
		users = append(users, Importer{fs.file, fs.line, fs.label()})
	}
	users = slices.DeleteFunc(users, func(i Importer) bool { return i.File == file })
	slices.SortStableFunc(users, func(a, b Importer) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return slices.CompactFunc(users, func(a, b Importer) bool { return a.File == b.File })
}

// testsOf is the tests that reach file, nearest first.
func (x *useIndex) testsOf(file string, isTest func(string) bool) []string {
	packages := map[string][]string{} // each Go package's files, by folder
	for _, f := range x.files {
		if path.Ext(f) == ".go" {
			packages[dirOf(f)] = append(packages[dirOf(f)], f)
		}
	}
	var tests []string
	seen := map[string]bool{file: true}
	for queue := []string{file}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		var users []string
		if path.Ext(at) == ".go" {
			users = slices.Clone(packages[dirOf(at)])
		}
		for _, i := range append(x.graph.packages.neighbors(at), x.importers(at)...) {
			users = append(users, i.File)
		}
		for _, f := range users {
			switch {
			case seen[f]:
				continue
			case isTest(f):
				tests = append(tests, f)
			default:
				queue = append(queue, f)
			}
			seen[f] = true
		}
	}
	return tests
}

// target is an npm file asked about, as an alias or a workspace path names
// it.
type target struct {
	id        string   // as importTarget names it
	stem      string   // the path without its extension
	workspace []string // the workspace package dirs holding it
}

func newTarget(g *graph, file string) target {
	t := target{id: importTarget(file), stem: strings.TrimSuffix(file, path.Ext(file))}
	for _, mod := range g.npmNames {
		if mod.b != "" && strings.HasPrefix(file, mod.b+"/") {
			t.workspace = append(t.workspace, mod.b)
		}
	}
	return t
}

// pathMatch is how fs names t: by an alias, or by a path in its
// workspace package; "" when it doesn't.
func (t target) pathMatch(fs fileSpec) string {
	if rest, alias := cutAlias(fs.path); alias {
		if jsEmitted[path.Ext(rest)] || slices.Contains(TSExtensions, strings.TrimPrefix(path.Ext(rest), ".")) {
			rest = strings.TrimSuffix(rest, path.Ext(rest))
		}
		if endsInPath(t.id, rest) || endsInPath(t.stem, rest) {
			return "alias-match"
		}
		return ""
	}
	if slices.ContainsFunc(t.workspace, func(dir string) bool { return fsx.Within(dir, fs.path) }) {
		return "workspace-match"
	}
	return ""
}

// cutAlias is p without a first segment no npm package can be named by, @ or
// one that starts with ~, #, or $, and whether it had one.
func cutAlias(p string) (string, bool) {
	first, rest, ok := strings.Cut(p, "/")
	if ok && (first == "@" || first != "" && strings.ContainsAny(first[:1], "~#$")) {
		return rest, true
	}
	return p, false
}

// endsInPath is true when p is suffix or ends in "/"+suffix.
func endsInPath(p, suffix string) bool {
	return p == suffix || strings.HasSuffix(p, "/"+suffix)
}

// targetID is how importTarget names target, a resolved import of
// importer's: a Go import's package directory, the root package's being
// "", and any other import's module.
func targetID(importer, target string, tracked map[string]bool) string {
	switch {
	case path.Ext(importer) != ".go":
		return moduleID(target, tracked)
	case path.Ext(target) == ".go":
		return dirOf(target)
	}
	return target
}

var goPackageClause = lazyre.New(`^package[[:space:]]`)

// samePackage is the other .go files in file's directory, each at its
// package clause.
func samePackage(root, file string, files []string) []Importer {
	var out []Importer
	for _, f := range files {
		if f == file || path.Ext(f) != ".go" || dirOf(f) != dirOf(file) {
			continue
		}
		if n := firstLine(filepath.Join(root, f), goPackageClause().Match); n > 0 {
			out = append(out, Importer{f, n, "same-package"})
		}
	}
	return out
}

// firstLine is the 1-based number of file's first line that matches, 0 for
// none.
func firstLine(file string, matches func(line []byte) bool) int {
	data, err := fsx.ReadRegular(file)
	if err != nil || git.IsBinary(data) {
		return 0
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for n := 1; sc.Scan(); n++ {
		if matches(sc.Bytes()) {
			return n
		}
	}
	return 0
}
