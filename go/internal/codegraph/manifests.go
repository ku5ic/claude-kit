package codegraph

import (
	"cmp"
	"encoding/json"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

var (
	packageKeyCut    = lazyre.New(`[\s<>=!~;\[]`)
	requirementsFile = lazyre.New(`^requirements.*\.txt$`)
	gemLine          = lazyre.New(`(?m)^\s*gem\s+['"]([^'"]+)`)
	pubspecName      = lazyre.New(`(?m)^name:\s*['"]?([\w-]+)`)
	// goReplace is a module and the folder that replaces it. Only a replace
	// line holds =>.
	goReplace = lazyre.New(`(?m)^[ \t]*(?:replace[ \t]+)?([^\s(]+)(?:[ \t]+v\S+)?[ \t]+=>[ \t]+(\.\.?(?:/\S*)?)[ \t\r]*(?://.*)?$`)
	// setupPackageDir is package_dir's value, and the indented lines below it.
	setupPackageDir = lazyre.New(`(?m)^package_dir[ \t]*=(.*(?:\n[ \t]+.*)*)`)
	rustAutoTarget  = lazyre.New(`^(src/bin|examples|tests|benches)/[^/]+\.rs$`)
)

// packageKey is a requirement's package name: "PyYAML[ext]>=6" is pyyaml,
// and serde-json and serde_json compare equal.
func packageKey(requirement string) string {
	return strings.ReplaceAll(strings.ToLower(requirementName(requirement)), "-", "_")
}

// pythonKey is packageKey by PEP 503, as sources.PyName normalizes: any run
// of -, _, and . is one separator, so zope.interface and Zope-Interface
// are one distribution.
func pythonKey(requirement string) string {
	return strings.ReplaceAll(sources.PyName(requirementName(requirement)), "-", "_")
}

// requirementName is a requirement's name, before any extra, version, or
// marker.
func requirementName(requirement string) string {
	return packageKeyCut().Split(strings.TrimSpace(requirement), 2)[0]
}

// keyOf is name's key in ecosystem: Go matches a module path as a prefix,
// so its dashes stay.
func keyOf(ecosystem, name string) string {
	switch ecosystem {
	case "go":
		return strings.ToLower(name)
	case "python":
		return pythonKey(name)
	}
	return packageKey(name)
}

// localPrefixes mark a dependency spec that points into the repo.
var localPrefixes = []string{"workspace:", "file:", "link:", "portal:"}

// registryNames is a dependency table's names, minus path and workspace
// entries: those live in this repo.
func registryNames(deps any) []string {
	entries, _ := deps.(map[string]any)
	names := make([]string, 0, len(entries))
	for name, spec := range entries {
		switch s := spec.(type) {
		case map[string]any:
			if s["path"] != nil || s["workspace"] != nil {
				continue
			}
		case string:
			if slices.ContainsFunc(localPrefixes, func(p string) bool { return strings.HasPrefix(s, p) }) {
				continue
			}
		}
		names = append(names, name)
	}
	return names
}

// readManifest is a manifest's ecosystem and registry dependency names;
// "" for a file that is no manifest.
func readManifest(name, file string) (string, []string, error) {
	switch {
	case name == "package.json":
		names, err := npmNames(file)
		return "npm", names, err
	case name == "Cargo.toml":
		names, err := cargoNames(file)
		return "rust", names, err
	case name == "pyproject.toml":
		names, err := pyprojectNames(file)
		return "python", names, err
	case requirementsFile().MatchString(name):
		names, err := requirementNames(file)
		return "python", names, err
	case name == "Gemfile":
		return "ruby", submatches(file, gemLine()), nil
	case name == "go.mod":
		return "go", sources.GoDirectives(file)["require"], nil
	}
	return "", nil, nil
}

// npmNames is package.json's registry dependencies, every kind.
func npmNames(file string) ([]string, error) {
	m, err := sources.DecodeErr[map[string]any](file, json.Unmarshal)
	return slices.Concat(registryNames(m["dependencies"]), registryNames(m["devDependencies"]),
		registryNames(m["peerDependencies"]), registryNames(m["optionalDependencies"])), err
}

// cargoNames is Cargo.toml's registry dependencies, the workspace's too.
func cargoNames(file string) ([]string, error) {
	m, err := sources.ReadTOML(file)
	names := slices.Concat(registryNames(m["dependencies"]), registryNames(m["dev-dependencies"]),
		registryNames(m["build-dependencies"]), registryNames(sources.GetPath(m, "workspace.dependencies")))
	return names, err
}

// pyprojectNames is pyproject.toml's requirements, optional groups and
// Poetry's table included, less what [tool.uv.sources] takes from a local
// path.
func pyprojectNames(file string) ([]string, error) {
	m, err := sources.ReadTOML(file)
	if err != nil {
		return nil, err
	}
	requirements := sources.StringList(sources.GetPath(m, "project.dependencies"))
	optional, _ := sources.GetPath(m, "project.optional-dependencies").(map[string]any)
	for _, group := range optional {
		requirements = append(requirements, sources.StringList(group)...)
	}
	local := map[string]bool{}
	uvSources, _ := sources.GetPath(m, "tool.uv.sources").(map[string]any)
	for n := range uvSources {
		local[pythonKey(n)] = true
	}
	names := slices.DeleteFunc(requirements, func(r string) bool { return local[pythonKey(r)] })
	return append(names, registryNames(sources.GetPath(m, "tool.poetry.dependencies"))...), nil
}

// requirementNames is a requirements file's requirement lines, comments,
// options, and local paths left out.
func requirementNames(file string) ([]string, error) {
	data, err := fsx.ReadRegular(file)
	var names []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if t := strings.TrimSpace(line); t != "" && !strings.ContainsAny(t[:1], "#-./") {
			names = append(names, t)
		}
	}
	return names, err
}

// submatches is re's first group at each match in file; none when it
// can't be read.
func submatches(file string, re *regexp.Regexp) []string {
	data, _ := fsx.ReadRegular(file)
	matches := re.FindAllStringSubmatch(string(data), -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// manifests is what the tracked manifests say: the registry packages per
// ecosystem, so src/graphql never shadows the graphql package; Go module
// paths, the longest first so nested modules win; Dart package lib dirs;
// and the stems of every Rust crate target root.
type manifests struct {
	declared  map[string]map[string]bool
	goModules []pair // module path, its directory
	npmNames  []pair // an npm or Deno package's name, its directory
	dartLibs  map[string]string
	rustRoots map[string]bool
	configs   []*configs
	crates    map[string]crate // by directory
	pyDirs    []pair           // a Python package, as a path, and its directory
	skipped   []string         // file: why, for each manifest that didn't read
}

func readManifests(root string, files []string) manifests {
	m := manifests{declared: map[string]map[string]bool{}, dartLibs: map[string]string{}, rustRoots: map[string]bool{},
		configs: newConfigs(root, files), crates: map[string]crate{}}
	for _, file := range files {
		abs := filepath.Join(root, file)
		name := path.Base(file)
		// An unreadable or oddly shaped manifest declares nothing, and is
		// named, so its packages don't turn undeclared unexplained.
		ecosystem, names, err := readManifest(name, abs)
		switch {
		case err != nil:
			m.skipped = append(m.skipped, file+": "+err.Error())
		case ecosystem != "":
			m.declare(ecosystem, names)
		}
		m.addLayout(name, abs, file, files)
	}
	longestFirst := func(a, b pair) int { return cmp.Or(cmp.Compare(len(b.a), len(a.a)), strings.Compare(a.a, b.a)) }
	slices.SortStableFunc(m.goModules, longestFirst)
	slices.SortStableFunc(m.npmNames, longestFirst)
	slices.SortStableFunc(m.pyDirs, longestFirst)
	return m
}

// skippedConfigs is file: why, for each import map that didn't read.
func (m manifests) skippedConfigs() []string {
	var out []string
	for _, kind := range m.configs {
		out = append(out, kind.skipped...)
	}
	return out
}

// allSkipped is skippedConfigs and the manifests that didn't read. A broken
// package.json is both, and is named once.
func (m manifests) allSkipped() []string {
	all := append(m.skippedConfigs(), m.skipped...)
	slices.Sort(all)
	return slices.Compact(all)
}

// declare records names as ecosystem's registry dependencies, by keyOf.
func (m manifests) declare(ecosystem string, names []string) {
	if m.declared[ecosystem] == nil {
		m.declared[ecosystem] = map[string]bool{}
	}
	for _, n := range names {
		m.declared[ecosystem][keyOf(ecosystem, n)] = true
	}
}

// addLayout records what the manifest file, abs on disk, says about the
// repo's layout: an npm or Deno package's name, a Go module path, a Dart lib dir,
// a Python package's folder, or a crate and its target roots.
func (m *manifests) addLayout(name, abs, file string, files []string) {
	switch name {
	case "package.json", "deno.json", "deno.jsonc":
		if pkg := sources.Decode[struct{ Name string }](abs, unmarshalJSONC); pkg.Name != "" {
			m.npmNames = append(m.npmNames, pair{pkg.Name, dirOf(file)})
		}
	case "go.mod":
		if mods := sources.GoDirectives(abs)["module"]; len(mods) > 0 {
			m.goModules = append(m.goModules, pair{mods[0], dirOf(file)})
		}
		m.addGoReplaces(abs, dirOf(file))
	case "pyproject.toml":
		m.addPackageDirs(abs, dirOf(file))
	case "setup.cfg":
		m.addSetupCfg(abs, dirOf(file))
	case "pubspec.yaml":
		if names := submatches(abs, pubspecName()); len(names) > 0 {
			m.dartLibs[strings.ToLower(names[0])] = path.Join(dirOf(file), "lib")
		}
	case "Cargo.toml":
		m.addRustRoots(abs, dirOf(file), files)
		m.crates[dirOf(file)] = readCrate(abs, dirOf(file))
	}
}

// addGoReplaces adds each module go.mod, in dir, replaces with a folder of the
// repo.
func (m *manifests) addGoReplaces(abs, dir string) {
	data, _ := fsx.ReadRegular(abs)
	for _, r := range goReplace().FindAllStringSubmatch(string(data), -1) {
		if filepath.IsLocal(path.Join(dir, r[2])) {
			m.goModules = append(m.goModules, pair{r[1], folderAt(dir, r[2])})
		}
	}
}

// addPackageDirs adds each package setuptools takes from a folder of another
// name, as pyproject.toml, in dir, has it. The "" key is a source root, which
// rankRoots finds.
func (m *manifests) addPackageDirs(abs, dir string) {
	doc, _ := sources.ReadTOML(abs)
	setuptools, _ := sources.GetPath(doc, "tool.setuptools").(map[string]any)
	dirs, _ := setuptools["package-dir"].(map[string]any)
	for name, to := range dirs {
		if to, ok := to.(string); ok {
			m.addPyDir(name, dir, to)
		}
	}
}

// addPyDir adds the package name, kept in the repo's folder to names from dir.
func (m *manifests) addPyDir(name, dir, to string) {
	if name != "" && filepath.IsLocal(path.Join(dir, to)) {
		m.pyDirs = append(m.pyDirs, pair{strings.ReplaceAll(name, ".", "/"), folderAt(dir, to)})
	}
}

// addSetupCfg is addPackageDirs for setup.cfg's package_dir.
func (m *manifests) addSetupCfg(abs, dir string) {
	for _, block := range submatches(abs, setupPackageDir()) {
		for line := range strings.Lines(block) {
			name, to, ok := strings.Cut(line, "=")
			if ok {
				m.addPyDir(strings.TrimSpace(name), dir, strings.TrimSpace(to))
			}
		}
	}
}

// addRustRoots adds a crate's target roots: [lib] and [[bin]]-style paths,
// and the auto-discovered target files.
func (m manifests) addRustRoots(manifest, crate string, files []string) {
	cargo, _ := sources.ReadTOML(manifest)
	targets := []any{cargo["lib"]}
	for _, kind := range []string{"bin", "example", "test", "bench"} {
		list, _ := cargo[kind].([]any)
		targets = append(targets, list...)
	}
	for _, t := range targets {
		if target, ok := t.(map[string]any); ok {
			if p, ok := target["path"].(string); ok {
				full := path.Join(crate, p)
				m.rustRoots[strings.TrimSuffix(full, path.Ext(full))] = true
			}
		}
	}
	for _, f := range files {
		rest := f
		if crate != "" {
			var ok bool
			if rest, ok = strings.CutPrefix(f, crate+"/"); !ok {
				continue
			}
		}
		if rustAutoTarget().MatchString(rest) {
			m.rustRoots[strings.TrimSuffix(f, ".rs")] = true
		}
	}
}

// isDeclared is whether spec, by its external name, is a registry
// dependency of ecosystem; for Go, whether it sits in a required module.
func (m manifests) isDeclared(spec string, dotted bool, ecosystem string) bool {
	if ecosystem == "go" {
		lower := strings.ToLower(spec)
		for mod := range m.declared["go"] {
			if lower == mod || strings.HasPrefix(lower, mod+"/") {
				return true
			}
		}
		return false
	}
	key := keyOf(ecosystem, externalName(spec, dotted))
	if ecosystem == "python" {
		return m.declared["python"][key] || slices.ContainsFunc(pythonDistributions[key], func(d string) bool { return m.declared["python"][d] })
	}
	return m.declared[ecosystem][key]
}

// pythonDistributions maps an import name to the distributions that
// install it, both as pythonKey writes them. PyYAML installs yaml.
var pythonDistributions = map[string][]string{
	"yaml":     {"pyyaml"},
	"pil":      {"pillow"},
	"dateutil": {"python_dateutil"},
	"bs4":      {"beautifulsoup4"},
	"sklearn":  {"scikit_learn"},
	"cv2":      {"opencv_python", "opencv_python_headless", "opencv_contrib_python", "opencv_contrib_python_headless"},
}
