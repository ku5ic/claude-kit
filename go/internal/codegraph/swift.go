package codegraph

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

var (
	swiftTarget = lazyre.New(`\.(target|executableTarget|testTarget|macro|plugin)\s*\(`)
	swiftName   = lazyre.New(`^\s*name:\s*"([^"]+)"`)
	swiftPath   = lazyre.New(`\bpath:\s*"([^"]+)"`)
)

// What a manifest's targets are read from, past any that a package has: each
// is read to its end, and one that never closes ends with the file.
const (
	maxTargets   = 2_000
	maxArguments = 16 << 10
)

// inFolder is whether p is folder or in it, "" being the repo root.
func inFolder(folder, p string) bool { return folder == "" || fsx.Within(folder, p) }

// swiftSources are the folders SwiftPM looks for a target's own folder in.
var swiftSources = []string{"Sources", "Source", "src", "srcs", "Tests", "Plugins"}

// swiftModules is the module each Swift file is in, which no line of the file
// says: its target in the nearest package, else the folder it sits in beside
// an Xcode project, which names a target's folder after the target.
func (p *packages) swiftModules(files []string) map[string]string {
	var targets []pair // a folder, its module
	projects := map[string]bool{}
	for _, file := range files {
		if path.Base(file) == "Package.swift" {
			targets = append(targets, p.swiftTargets(file, files)...)
		}
		if bundle := dirOf(file); path.Ext(bundle) == ".xcodeproj" {
			projects[dirOf(bundle)] = true
		}
	}
	slices.SortStableFunc(targets, func(a, b pair) int { return cmp.Compare(len(b.a), len(a.a)) })
	modules := map[string]string{}
	for _, file := range files {
		if path.Ext(file) != ".swift" || path.Base(file) == "Package.swift" {
			continue
		}
		if i := slices.IndexFunc(targets, func(t pair) bool { return inFolder(t.a, file) }); i >= 0 {
			modules[file] = targets[i].b
			continue
		}
		below := path.Base(file)
		for dir := dirOf(file); ; dir = dirOf(dir) {
			if projects[dir] && below != path.Base(file) {
				modules[file] = below
				break
			}
			if dir == "" {
				break
			}
			below = path.Base(dir)
		}
	}
	return modules
}

// swiftTargets is each target of the Package.swift manifest, by its folder: the
// path the manifest gives, else each folder where SwiftPM looks for one, so a
// target the manifest names in code counts too.
func (p *packages) swiftTargets(manifest string, files []string) []pair {
	src, dir := string(p.read(manifest)), dirOf(manifest)
	given, code := givenTargets(src, dir)
	targets := slices.Clone(given)
	found := map[string]bool{}
	for _, file := range files {
		rest, ok := strings.CutPrefix(file, strings.TrimPrefix(dir+"/", "/"))
		parts := strings.SplitN(rest, "/", 3)
		if !ok || len(parts) < 3 || !slices.Contains(swiftSources, parts[0]) {
			continue
		}
		t := pair{path.Join(dir, parts[0], parts[1]), parts[1]}
		if found[t.a] {
			continue
		}
		found[t.a] = true
		if !slices.ContainsFunc(given, func(g pair) bool { return inFolder(g.a, t.a) }) {
			targets = append(targets, t)
		}
	}
	// A package's only target may keep its files right in Sources, in folders
	// that are no targets.
	sources := path.Join(dir, "Sources")
	for only := range code {
		if len(code) == 1 && !slices.ContainsFunc(targets, func(t pair) bool { return t.b == only }) {
			targets = slices.DeleteFunc(targets, func(t pair) bool { return fsx.Within(sources, t.a) })
			targets = append(targets, pair{sources, only})
		}
	}
	return targets
}

// givenTargets is each target the manifest src, in dir, gives a path, by its
// folder, and the name of each target that isn't a test.
func givenTargets(src, dir string) (targets []pair, code map[string]bool) {
	code = map[string]bool{}
	for _, at := range swiftTarget().FindAllStringSubmatchIndex(src, maxTargets) {
		kind, args := src[at[2]:at[3]], ownArguments(src[at[1]:min(len(src), at[1]+maxArguments)])
		name := swiftName().FindStringSubmatch(args)
		// A target's use of a plugin names no capability, as the plugin does.
		if name == nil || kind == "plugin" && !strings.Contains(args, "capability:") {
			continue
		}
		if kind != "testTarget" {
			code[name[1]] = true
		}
		if own := swiftPath().FindStringSubmatch(args); own != nil {
			targets = append(targets, pair{folderAt(dir, own[1]), name[1]})
		}
	}
	return targets, code
}

// ownArguments is a call's arguments from just past its opening parenthesis to
// its close, without what a nested call or list holds.
func ownArguments(src string) string {
	var out strings.Builder
	depth := 0
	for _, r := range src {
		switch r {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		}
		if depth < 0 {
			break
		}
		if depth == 0 {
			out.WriteRune(r)
		}
	}
	return out.String()
}
