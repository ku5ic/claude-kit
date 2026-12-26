package pkgcheck

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/ku5ic/claude-kit/go/internal/codegraph"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

var (
	// rustBuiltins are the names every crate can use with nothing declared.
	rustBuiltins = []string{"std", "core", "alloc", "proc_macro", "test", "crate", "self", "super"}
	rustDepKinds = []string{"dependencies", "dev-dependencies", "build-dependencies"}
	// rustCrate is a name a crate can have in a path.
	rustCrate  = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	rustModule = regexp.MustCompile(`\bmod\s+(\w+)`)
	rustAlias  = regexp.MustCompile(`\bas\s+(\w+)`)
)

// rustUndeclared is each crate an edit of path adds a use or extern crate of
// that Cargo.toml doesn't declare. A name the file or its crate defines, or
// another use brings in, is no crate. A proc-macro crate writes uses for
// other crates, and on the 2015 edition a use may start from any name at the
// crate's top, so neither can be told.
func rustUndeclared(path, before, after string) []string {
	paths := codegraph.RustSpecs(after)
	names := added(rustCrates(codegraph.RustSpecs(before)), rustCrates(paths))
	if len(names) == 0 {
		return nil
	}
	c, ok := nearestCrate(filepath.Dir(path))
	if !ok || c.procMacro || c.edition2015 {
		return nil
	}
	local := map[string]bool{}
	for _, p := range paths {
		for _, segment := range strings.Split(p, "::")[1:] {
			local[segment] = true
		}
	}
	for _, re := range []*regexp.Regexp{rustModule, rustAlias} {
		for _, m := range re.FindAllStringSubmatch(after, -1) {
			local[m[1]] = true
		}
	}
	return slices.DeleteFunc(names, func(name string) bool {
		return local[name] || slices.Contains(rustBuiltins, name) || c.takes(name) || c.hasModule(path, name)
	})
}

// rustCrates is the first segment of each of paths, once: a type's name, an
// enum whose variants a use names, is left out, and so are the compiler's
// own crates, which no manifest declares.
func rustCrates(paths []string) []string {
	var out []string
	for _, p := range paths {
		name, _, _ := strings.Cut(strings.TrimPrefix(p, "r#"), "::")
		if rustCrate.MatchString(name) && !strings.HasPrefix(name, "rustc_") && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// crate is a Cargo package: its directory, and every crate its code may
// use, which are its dependencies, wherever each comes from, itself, and its
// library.
type crate struct {
	root                   string
	names                  []string
	procMacro, edition2015 bool
}

// nearestCrate is the package of the nearest Cargo.toml with one, from dir
// up; ok is false with none, or when a Cargo.toml on the way doesn't parse.
func nearestCrate(dir string) (c crate, ok bool) {
	for up := range fsx.Up(dir, "/") {
		file := filepath.Join(up, "Cargo.toml")
		if !fsx.IsFile(file) {
			continue
		}
		cargo, err := sources.DecodeErr[map[string]any](file, toml.Unmarshal)
		if err != nil {
			return crate{}, false
		}
		if cargo["package"] != nil {
			return readCrate(up, cargo), true
		}
	}
	return crate{}, false
}

func readCrate(root string, cargo map[string]any) crate {
	edition := sources.GetPath(cargo, "package.edition")
	c := crate{root: root, edition2015: edition == nil || edition == "2015"}
	c.procMacro, _ = sources.GetPath(cargo, "lib.proc-macro").(bool)
	for _, own := range []string{"package.name", "lib.name"} {
		if name, ok := sources.GetPath(cargo, own).(string); ok {
			c.names = append(c.names, plain(name))
		}
	}
	tables := []any{cargo}
	targets, _ := cargo["target"].(map[string]any)
	for table := range maps.Values(targets) {
		tables = append(tables, table)
	}
	for _, table := range tables {
		t, _ := table.(map[string]any)
		for _, kind := range rustDepKinds {
			deps, _ := t[kind].(map[string]any)
			for name := range deps {
				c.names = append(c.names, plain(name))
			}
		}
	}
	return c
}

// plain is a package's name without its separators: serde-json and
// serde_json are one crate, md-5's library is md5, and active_record is in
// the activerecord gem.
func plain(name string) string { return strings.NewReplacer("-", "", "_", "").Replace(name) }

// takes is whether name is a crate c's code may use. A library may drop part
// of its package's name (redox-syscall is syscall), so a declared name
// holding this one counts.
func (c crate) takes(name string) bool {
	return slices.ContainsFunc(c.names, func(n string) bool { return strings.Contains(n, plain(name)) })
}

// hasModule is whether name is a module of c that path can reach: under
// path's own module, or in a directory from path's up to the crate's root,
// that directory itself or the crate's src included.
func (c crate) hasModule(path, name string) bool {
	dirs := []string{strings.TrimSuffix(path, ".rs"), filepath.Join(c.root, "src")}
	for dir := range fsx.Up(filepath.Dir(path), c.root) {
		if filepath.Base(dir) == name {
			return true
		}
		dirs = append(dirs, dir)
	}
	return slices.ContainsFunc(dirs, func(dir string) bool {
		return fsx.IsFile(filepath.Join(dir, name+".rs")) || fsx.IsDir(filepath.Join(dir, name))
	})
}
