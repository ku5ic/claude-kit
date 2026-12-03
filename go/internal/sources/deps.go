package sources

import (
	"encoding/json"
	"encoding/xml"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// Language is everything the kit knows about one language, so adding one is
// adding a row. A directory holding any of Manifests uses it; Manifests[0],
// or every one of them with EachAnchors, anchors a project or subproject and
// states the toolchain binaries Bins. A manifest name may be a pattern, as
// *.csproj is, matched as fsx.FilesIn matches it.
// Deps are the dependencies the manifests declare, Declares the manifest
// in a directory that declares a tool by its binary name, and Workspaces
// where a root manifest lists workspace members. Nil or empty: none.
type Language struct {
	Name       string
	Manifests  []string
	Bins       []string
	Deps       func(dir string) Deps
	Declares   func(dir, name string) string
	Workspaces []Members
	// EachAnchors: a build that may hold any one of Manifests, as Gradle's
	// Groovy and Kotlin scripts are, anchors on each.
	EachAnchors bool
}

// AnchorFiles are the manifests that anchor l's projects.
func (l Language) AnchorFiles() []string {
	if l.EachAnchors {
		return l.Manifests
	}
	return l.Manifests[:1]
}

// Members is where a root manifest lists workspace member patterns: the
// path, or pattern, Read takes.
type Members struct {
	Manifest string
	Path     string
	Read     func(file, path string) []string
}

const goWorkUse = `^[[:space:]]*(use[[:space:]]+)?\(?[[:space:]]*(\.[^[:space:]()]*)`

// Languages are in the order a stack report lists them.
var Languages = []Language{
	{
		Name: "js", Manifests: []string{"package.json"}, Bins: []string{"node", "npm", "npx"},
		Deps: JSDeps, Declares: jsDeclares,
		Workspaces: []Members{
			{"package.json", ".workspaces", JSONArray},
			{"package.json", ".workspaces.packages", JSONArray},
			{"pnpm-workspace.yaml", ".packages", YAMLArray},
		},
	},
	{
		Name: "python", Manifests: []string{"pyproject.toml", "Pipfile", "requirements.txt"}, Bins: []string{"python", "python3"},
		Deps: PythonDeps, Declares: pythonDeclares,
		Workspaces: []Members{{"pyproject.toml", ".tool.uv.workspace.members", TOMLArray}},
	},
	{
		Name: "go", Manifests: []string{"go.mod"}, Bins: []string{"go", "gofmt"},
		Declares:   goDeclares,
		Workspaces: []Members{{"go.work", goWorkUse, RegexLines}},
	},
	{
		Name: "rust", Manifests: []string{"Cargo.toml"}, Bins: []string{"cargo", "rustc", "rustfmt"}, Deps: RustDeps,
		Workspaces: []Members{{"Cargo.toml", ".workspace.members", TOMLArray}},
	},
	{Name: "ruby", Manifests: []string{"Gemfile"}, Bins: []string{"ruby", "bundle"}, Deps: RubyDeps, Declares: rubyDeclares},
	{Name: "php", Manifests: []string{"composer.json"}, Bins: []string{"php", "composer"}, Deps: PHPDeps},
	{Name: "java", Manifests: []string{"pom.xml"}, Bins: []string{"java", "javac", "mvn"}, Deps: MavenDeps},
	{
		Name: "gradle", Manifests: []string{"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts"},
		Bins: []string{"gradle"}, Deps: GradleDeps, EachAnchors: true,
	},
	{Name: "cmake", Manifests: []string{"CMakeLists.txt"}, Bins: []string{"cmake", "ctest"}},
	{Name: "meson", Manifests: []string{"meson.build"}, Bins: []string{"meson", "ninja"}},
	{Name: "vcpkg", Manifests: []string{"vcpkg.json"}, Bins: []string{"vcpkg"}, Deps: VcpkgDeps},
	{Name: "conan", Manifests: []string{"conanfile.txt", "conanfile.py"}, Bins: []string{"conan"}, Deps: ConanDeps, EachAnchors: true},
	{Name: "csharp", Manifests: []string{"*.csproj"}, Bins: []string{"dotnet", "msbuild"}, Deps: CSharpDeps},
}

// Anchors are the languages' anchor manifests, sorted: a directory holding
// one is a project root, or a subproject below one.
func Anchors() []string {
	anchors := make([]string, 0, len(Languages))
	for _, l := range Languages {
		anchors = append(anchors, l.AnchorFiles()...)
	}
	slices.Sort(anchors)
	return anchors
}

func jsDeclares(dir, name string) string { return cite(JSDeps(dir)[name], "package.json") }

func pythonDeclares(dir, name string) string {
	return cite(PythonDeps(dir)[PyName(name)], "pyproject.toml")
}

func rubyDeclares(dir, name string) string { return cite(RubyDeps(dir)[name], "Gemfile.lock") }

func goDeclares(dir, name string) string {
	mod := filepath.Join(dir, "go.mod")
	return cite(fsx.IsFile(mod) && GoModDeclares(mod, name), "go.mod")
}

// cite is manifest when declared, "" otherwise.
func cite(declared bool, manifest string) string {
	if declared {
		return manifest
	}
	return ""
}

var majorSuffix = regexp.MustCompile(`^v[0-9]+$`)

// GoModDeclares is true when go.mod has a tool directive whose package
// builds a binary called name: the last path element, or the one before a
// /vN major-version suffix.
func GoModDeclares(mod, name string) bool {
	found, inBlock := false, false
	EachLine(mod, func(line string) {
		line = strings.TrimSpace(line)
		var pkg string
		switch {
		case inBlock && line == ")":
			inBlock = false
		case inBlock:
			pkg = line
		case line == "tool (":
			inBlock = true
		case strings.HasPrefix(line, "tool "):
			pkg = strings.TrimSpace(strings.TrimPrefix(line, "tool "))
		}
		if pkg == "" || strings.HasPrefix(pkg, "//") {
			return
		}
		parts := strings.Split(strings.Fields(pkg)[0], "/")
		bin := parts[len(parts)-1]
		if majorSuffix.MatchString(bin) && len(parts) > 1 {
			bin = parts[len(parts)-2]
		}
		found = found || bin == name
	})
	return found
}

// Declared are the dependencies every language's manifests in dir declare.
func Declared(dir string) Deps {
	deps := Deps{}
	for _, l := range Languages {
		if l.Deps != nil {
			maps.Copy(deps, l.Deps(dir))
		}
	}
	return deps
}

// Has is true when deps holds name as written or, for Python, normalized.
func (deps Deps) Has(name string) bool { return deps[name] || deps[PyName(name)] }

// HasManifest is true when dir holds a language manifest or a task
// runner's: something there states how it is built and checked.
func HasManifest(dir string) bool {
	for _, anchor := range Anchors() {
		if len(fsx.FilesIn(dir, anchor)) > 0 {
			return true
		}
	}
	return slices.ContainsFunc(TaskProviders, func(tp TaskProvider) bool { return fsx.FindUp(dir, dir, tp.Manifests...) != "" })
}

// Deps are the packages a manifest declares, by normalized name.
type Deps map[string]bool

var (
	pep508Name = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*`)
	nameRuns   = regexp.MustCompile(`[-_.]+`)
)

// PyName is PEP 503's name normalization: case and -_. runs don't matter.
func PyName(name string) string {
	return strings.ToLower(nameRuns.ReplaceAllString(name, "-"))
}

// JSDeps are package.json's dependencies and devDependencies.
func JSDeps(dir string) Deps {
	deps := Deps{}
	for name := range JSSpecs(dir) {
		deps[name] = true
	}
	return deps
}

// JSSpecs maps package.json's dependencies and devDependencies to the
// version specs they declare; devDependencies win a clash.
func JSSpecs(dir string) map[string]string {
	pkg := Decode[struct {
		Dependencies    map[string]any `json:"dependencies"`
		DevDependencies map[string]any `json:"devDependencies"`
	}](filepath.Join(dir, "package.json"), json.Unmarshal)
	specs := map[string]string{}
	for _, table := range []map[string]any{pkg.Dependencies, pkg.DevDependencies} {
		for name, spec := range table {
			s, _ := spec.(string)
			specs[name] = s
		}
	}
	return specs
}

// PythonDeps are every requirement pyproject.toml declares (PEP 621
// dependencies and optional-dependencies, PEP 735 dependency groups,
// Poetry's dependency tables, PDM's dev-dependencies) plus requirements
// files' entries and Pipfile's packages, by normalized name.
func PythonDeps(dir string) Deps {
	deps := Deps{}
	if doc := readTOMLTable(filepath.Join(dir, "pyproject.toml")); doc != nil {
		project, _ := doc["project"].(map[string]any)
		deps.addList(project["dependencies"])
		deps.addTables(project["optional-dependencies"])
		deps.addTables(doc["dependency-groups"])
		tool, _ := doc["tool"].(map[string]any)
		poetry, _ := tool["poetry"].(map[string]any)
		deps.addKeys(poetry["dependencies"])
		deps.addKeys(poetry["dev-dependencies"])
		groups, _ := poetry["group"].(map[string]any)
		for _, g := range groups {
			group, _ := g.(map[string]any)
			deps.addKeys(group["dependencies"])
		}
		pdm, _ := tool["pdm"].(map[string]any)
		deps.addTables(pdm["dev-dependencies"])
	}
	if doc := readTOMLTable(filepath.Join(dir, "Pipfile")); doc != nil {
		deps.addKeys(doc["packages"])
		deps.addKeys(doc["dev-packages"])
	}
	reqs, _ := filepath.Glob(filepath.Join(dir, "requirements*.txt"))
	for _, file := range reqs {
		EachLine(file, func(line string) {
			if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "-") {
				deps.addReq(line)
			}
		})
	}
	return deps
}

// addReq adds a PEP 508 requirement's name.
func (d Deps) addReq(req string) {
	if m := pep508Name.FindString(strings.TrimSpace(req)); m != "" {
		d[PyName(m)] = true
	}
}

// addList adds a list of requirement strings.
func (d Deps) addList(v any) {
	for _, s := range StringList(v) {
		d.addReq(s)
	}
}

// addTables adds each requirement list of a table of them.
func (d Deps) addTables(v any) {
	groups, _ := v.(map[string]any)
	for _, g := range groups {
		d.addList(g)
	}
}

// addKeys adds a table's keys as names (Poetry, Pipfile), minus python.
func (d Deps) addKeys(v any) {
	table, _ := v.(map[string]any)
	for name := range table {
		if name != "python" {
			d[PyName(name)] = true
		}
	}
}

var gemSpec = regexp.MustCompile(`^    ([A-Za-z0-9_.-]+) \(`)

// RubyDeps are the gems a Gemfile.lock resolves.
func RubyDeps(dir string) Deps {
	deps := Deps{}
	EachLine(filepath.Join(dir, "Gemfile.lock"), func(line string) {
		if m := gemSpec.FindStringSubmatch(line); m != nil {
			deps[m[1]] = true
		}
	})
	return deps
}

// MavenDeps are pom.xml's parent and dependencies, managed ones included,
// each as group:artifact.
func MavenDeps(dir string) Deps {
	type coordinate struct {
		GroupID    string `xml:"groupId"`
		ArtifactID string `xml:"artifactId"`
	}
	pom := Decode[struct {
		Parent       coordinate   `xml:"parent"`
		Dependencies []coordinate `xml:"dependencies>dependency"`
		Managed      []coordinate `xml:"dependencyManagement>dependencies>dependency"`
	}](filepath.Join(dir, "pom.xml"), xml.Unmarshal)
	deps := Deps{}
	for _, c := range slices.Concat([]coordinate{pom.Parent}, pom.Dependencies, pom.Managed) {
		if c.GroupID != "" && c.ArtifactID != "" {
			deps[c.GroupID+":"+c.ArtifactID] = true
		}
	}
	return deps
}

// gradleCoordinate is a quoted group:artifact[:version] in a build script.
var gradleCoordinate = regexp.MustCompile(`["']([\w.-]+):([\w.-]+)(:[^"']*)?["']`)

// GradleDeps are the group:artifact coordinates build.gradle and
// build.gradle.kts quote, and gradle/libs.versions.toml's libraries.
func GradleDeps(dir string) Deps {
	deps := Deps{}
	for _, script := range []string{"build.gradle", "build.gradle.kts"} {
		EachLine(filepath.Join(dir, script), func(line string) {
			for _, m := range gradleCoordinate.FindAllStringSubmatch(line, -1) {
				deps[m[1]+":"+m[2]] = true
			}
		})
	}
	libraries, _ := readTOMLTable(filepath.Join(dir, "gradle", "libs.versions.toml"))["libraries"].(map[string]any)
	for _, lib := range libraries {
		var module string
		switch v := lib.(type) {
		case string:
			module = v
		case map[string]any:
			module, _ = v["module"].(string)
			if group, _ := v["group"].(string); group != "" {
				name, _ := v["name"].(string)
				module = group + ":" + name
			}
		}
		if group, rest, ok := strings.Cut(module, ":"); ok && group != "" {
			artifact, _, _ := strings.Cut(rest, ":")
			deps[group+":"+artifact] = true
		}
	}
	return deps
}

// RustDeps are the crates Cargo.toml's dependency tables name, by key and
// by a renamed entry's package, target tables and the workspace's
// included, and every package Cargo.lock holds.
func RustDeps(dir string) Deps {
	manifest := readTOMLTable(filepath.Join(dir, "Cargo.toml"))
	scopes := []map[string]any{manifest}
	targets, _ := manifest["target"].(map[string]any)
	for _, target := range targets {
		if scope, ok := target.(map[string]any); ok {
			scopes = append(scopes, scope)
		}
	}
	kinds := []string{"dependencies", "dev-dependencies", "build-dependencies"}
	tables := make([]any, 0, 1+len(kinds)*len(scopes))
	tables = append(tables, GetPath(manifest, "workspace.dependencies"))
	for _, scope := range scopes {
		for _, kind := range kinds {
			tables = append(tables, scope[kind])
		}
	}
	deps := Deps{}
	for _, table := range tables {
		entries, _ := table.(map[string]any)
		for name, spec := range entries {
			deps[name] = true
			if detail, ok := spec.(map[string]any); ok {
				if pkg, _ := detail["package"].(string); pkg != "" {
					deps[pkg] = true
				}
			}
		}
	}
	lock, _ := readTOMLTable(filepath.Join(dir, "Cargo.lock"))["package"].([]any)
	for _, pkg := range lock {
		if entry, ok := pkg.(map[string]any); ok {
			if name, _ := entry["name"].(string); name != "" {
				deps[name] = true
			}
		}
	}
	return deps
}

// PHPDeps are composer.json's require and require-dev packages, without
// the platform entries (php, php-64bit, ext-*, lib-*), which name no
// package.
func PHPDeps(dir string) Deps {
	manifest, _ := readJSON(filepath.Join(dir, "composer.json")).(map[string]any)
	deps := Deps{}
	for _, field := range []string{"require", "require-dev"} {
		required, _ := manifest[field].(map[string]any)
		for name := range required {
			if strings.Contains(name, "/") {
				deps[name] = true
			}
		}
	}
	return deps
}

// VcpkgDeps are vcpkg.json's dependencies, each a name or an object
// naming one.
func VcpkgDeps(dir string) Deps {
	manifest, _ := readJSON(filepath.Join(dir, "vcpkg.json")).(map[string]any)
	list, _ := manifest["dependencies"].([]any)
	deps := Deps{}
	for _, dep := range list {
		name, _ := dep.(string)
		if object, ok := dep.(map[string]any); ok {
			name, _ = object["name"].(string)
		}
		if name != "" {
			deps[name] = true
		}
	}
	return deps
}

// conanReference is a quoted name/version reference in a conanfile.py.
var conanReference = regexp.MustCompile(`["']([\w.+-]+)/[^"']+["']`)

// ConanDeps are the package names conanfile.txt's [requires] lines and
// conanfile.py's requires attribute and self.requires calls name.
func ConanDeps(dir string) Deps {
	deps := Deps{}
	section := ""
	EachLine(filepath.Join(dir, "conanfile.txt"), func(line string) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section = line
			return
		}
		if name, _, ok := strings.Cut(line, "/"); ok && section == "[requires]" && name != "" {
			deps[name] = true
		}
	})
	EachLine(filepath.Join(dir, "conanfile.py"), func(line string) {
		if strings.Contains(line, "requires") {
			for _, m := range conanReference.FindAllStringSubmatch(line, -1) {
				deps[m[1]] = true
			}
		}
	})
	return deps
}

// CSharpDeps are the SDK and the PackageReference and FrameworkReference
// includes of each .csproj in dir, and the package ids of its
// packages.config.
func CSharpDeps(dir string) Deps {
	type include struct {
		Name string `xml:"Include,attr"`
	}
	deps := Deps{}
	for _, project := range fsx.FilesIn(dir, "*.csproj") {
		file := Decode[struct {
			Sdk        string    `xml:"Sdk,attr"`
			Packages   []include `xml:"ItemGroup>PackageReference"`
			Frameworks []include `xml:"ItemGroup>FrameworkReference"`
		}](project, xml.Unmarshal)
		for _, ref := range slices.Concat([]include{{file.Sdk}}, file.Packages, file.Frameworks) {
			if ref.Name != "" {
				deps[ref.Name] = true
			}
		}
	}
	for _, pkg := range Decode[struct {
		Packages []struct {
			ID string `xml:"id,attr"`
		} `xml:"package"`
	}](filepath.Join(dir, "packages.config"), xml.Unmarshal).Packages {
		if pkg.ID != "" {
			deps[pkg.ID] = true
		}
	}
	return deps
}
