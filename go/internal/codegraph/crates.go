package codegraph

import (
	"cmp"
	"maps"
	"path"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

// crate is what a Cargo.toml says of its library and the crates it names.
type crate struct {
	name string // the library's, as code writes it
	root string // the library's root file, from the repo root, no extension
	// local is each dependency on a crate of the repo, by the name code uses,
	// and its folder. shared is those named by the workspace's table, and
	// workspace is that table.
	local, shared, workspace map[string]string
}

// readCrate is the Cargo.toml abs, in dir.
func readCrate(abs, dir string) crate {
	doc, _ := sources.ReadTOML(abs)
	text := func(at string) string {
		s, _ := sources.GetPath(doc, at).(string)
		return s
	}
	c := crate{
		name:      strings.ReplaceAll(cmp.Or(text("lib.name"), text("package.name")), "-", "_"),
		root:      path.Join(dir, strings.TrimSuffix(cmp.Or(text("lib.path"), "src/lib.rs"), ".rs")),
		local:     map[string]string{},
		shared:    map[string]string{},
		workspace: map[string]string{},
	}
	targets, _ := doc["target"].(map[string]any)
	tables := make([]map[string]any, 1, 1+len(targets))
	tables[0] = doc
	for _, target := range targets {
		table, _ := target.(map[string]any)
		tables = append(tables, table)
	}
	for _, table := range tables {
		for _, kind := range []string{"dependencies", "dev-dependencies", "build-dependencies"} {
			local, shared := localCrates(table[kind], dir)
			maps.Copy(c.local, local)
			maps.Copy(c.shared, shared)
		}
	}
	c.workspace, _ = localCrates(sources.GetPath(doc, "workspace.dependencies"), dir)
	return c
}

// localCrates is a dependency table's entries with a path, by the name code
// uses, and those it leaves to the workspace.
func localCrates(table any, dir string) (local, shared map[string]string) {
	local, shared = map[string]string{}, map[string]string{}
	entries, _ := table.(map[string]any)
	for key, entry := range entries {
		dependency, _ := entry.(map[string]any)
		name := strings.ReplaceAll(key, "-", "_")
		if to, ok := dependency["path"].(string); ok {
			local[name] = folderAt(dir, to)
		} else if dependency["workspace"] == true {
			shared[name] = name
		}
	}
	return local, shared
}

// crateDir is the nearest folder at or above dir whose Cargo.toml accepts
// takes.
func (g *graph) crateDir(dir string, accepts func(crate) bool) (string, bool) {
	for ; ; dir = dirOf(dir) {
		if c, ok := g.crates[dir]; ok && accepts(c) {
			return dir, true
		}
		if dir == "" {
			return "", false
		}
	}
}

// crateOf is the crate file belongs to, one rooted at src/lib.rs when no
// Cargo.toml is above it.
func (g *graph) crateOf(file string) crate {
	if dir, ok := g.crateDir(dirOf(file), func(crate) bool { return true }); ok {
		return g.crates[dir]
	}
	return crate{root: "src/lib"}
}

// crateSpec is the Rust import s of file when its first segment is a crate of
// the repo: file's own library, or a dependency its Cargo.toml takes by path.
func (g *graph) crateSpec(file, s string) (spec, bool) {
	if path.Ext(file) != ".rs" {
		return spec{}, false
	}
	head, tail, _ := strings.Cut(strings.TrimPrefix(s, "::"), "::")
	own := g.crateOf(file)
	if head == own.name {
		return g.inCrate(own, tail), true
	}
	dir, ok := own.local[head]
	if own.shared[head] != "" {
		var root string
		root, ok = g.crateDir(dirOf(file), func(c crate) bool { return c.workspace[head] != "" })
		dir = g.crates[root].workspace[head]
	}
	c, known := g.crates[dir]
	if !ok || !known {
		return spec{}, false
	}
	return g.inCrate(c, tail), true
}

// rustMod is a line that takes a file, or a block, in as a module.
var rustMod = lazyre.New(`(?m)^[ \t]*(?:pub(?:\([^)\n]*\))?[ \t]+)?mod[ \t]+(\w+)`)

// ownCrate is the crate that crate:: names in file: the one file belongs to,
// rooted at its main.rs when only that takes file in.
func (g *graph) ownCrate(file string) crate {
	c := g.crateOf(file)
	dir := dirOf(c.root)
	main := path.Join(dir, "main")
	if !g.tracked[main+".rs"] || !g.tracked[c.root+".rs"] || !fsx.Within(dir, file) {
		return c
	}
	module, _, _ := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(file[len(dir):], "/"), ".rs"), "/")
	if module == "main" || g.takesIn(main+".rs", module) && !g.takesIn(c.root+".rs", module) {
		c.root = main
	}
	return c
}

// takesIn is whether the Rust file root has a mod line for module.
func (g *graph) takesIn(root, module string) bool {
	if g.rustMods[root] == nil {
		g.rustMods[root] = map[string]bool{}
		for _, m := range rustMod().FindAllSubmatch(g.packages.read(root), -1) {
			g.rustMods[root][string(m[1])] = true
		}
	}
	return g.rustMods[root][module]
}

// inCrate is the path tail inside c: the module it names, else the root file,
// which holds or re-exports the item.
func (g *graph) inCrate(c crate, tail string) spec {
	root := c.root
	if _, ok := g.known[strings.ToLower(root)]; !ok { // a crate with only a binary
		root = path.Join(dirOf(root), "main")
	}
	return spec{cmp.Or(g.longestExisting(dirOf(c.root), strings.ReplaceAll(tail, "::", "/")), root), rooted}
}
