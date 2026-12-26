package codegraph

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

var (
	// jsonComment and jsonExtraComma match a string too, so one that holds
	// // or ,} is taken whole.
	jsonComment    = lazyre.New(`"(?:[^"\\]|\\.)*"|//[^\n]*|(?s:/\*.*?\*/)`)
	jsonExtraComma = lazyre.New(`"(?:[^"\\]|\\.)*"|,\s*[}\]]`)
)

// unmarshalJSONC is json.Unmarshal for the JSON tsc takes, with comments and
// trailing commas.
func unmarshalJSONC(data []byte, v any) error {
	data = bytes.TrimPrefix(data, []byte("\ufeff"))
	data = jsonComment().ReplaceAllFunc(data, func(m []byte) []byte {
		if m[0] == '"' {
			return m
		}
		return []byte(" ")
	})
	data = jsonExtraComma().ReplaceAllFunc(data, func(m []byte) []byte {
		if m[0] == '"' {
			return m
		}
		return m[len(m)-1:]
	})
	return json.Unmarshal(data, v)
}

// configKind is one kind of config that maps import paths: its file name, and
// what one in dir says, with the configs it takes the rest from.
type configKind struct {
	name   func() *regexp.Regexp
	decode func(abs, dir string) (m importMap, parents []string, err error)
}

// configKinds are the configs an npm import goes by, first match first. Each
// kind has its own nearest file.
var configKinds = []configKind{
	// tsconfig.app.json and its like are variants kept beside tsconfig.json.
	{lazyre.New(`^(ts|js)config[^/]*\.json$`), decodeTSConfig},
	{lazyre.New(`^package\.json$`), decodePackageImports},
	{lazyre.New(`^deno\.jsonc?$`), decodeDeno},
}

// configs is a repo's files of one kind, each read once, when a file below it
// first imports something.
type configs struct {
	configKind
	root    string
	byDir   map[string][]string // a folder's configs, tsconfig.json first
	read    map[string]importMap
	skipped []string // file: why, for each config that didn't read
}

// newConfigs is the files under root of each kind.
func newConfigs(root string, files []string) []*configs {
	kinds := make([]*configs, len(configKinds))
	for i, kind := range configKinds {
		c := &configs{configKind: kind, root: root, byDir: map[string][]string{}, read: map[string]importMap{}}
		for _, file := range files {
			if kind.name().MatchString(path.Base(file)) {
				c.add(file)
			}
		}
		kinds[i] = c
	}
	return kinds
}

func (c *configs) add(file string) {
	dir := dirOf(file)
	at := len(c.byDir[dir])
	if path.Base(file) == "tsconfig.json" {
		at = 0
	}
	c.byDir[dir] = slices.Insert(c.byDir[dir], at, file)
}

// nearest is the configs of the closest folder above file that has any.
func (c *configs) nearest(file string) []string {
	for dir := dirOf(file); ; dir = dirOf(dir) {
		if configs := c.byDir[dir]; len(configs) > 0 || dir == "" {
			return configs
		}
	}
}

// load is what file says once its parents are applied, the last one winning.
func (c *configs) load(file string) importMap {
	if m, ok := c.read[file]; ok {
		return m
	}
	c.read[file] = importMap{} // where a config that extends itself ends
	var own importMap
	var parents []string
	err := errors.New("outside the repo")
	if filepath.IsLocal(file) {
		own, parents, err = c.decode(filepath.Join(c.root, file), dirOf(file))
	}
	if err != nil {
		c.skipped = append(c.skipped, file+": "+err.Error())
		return importMap{}
	}
	var m importMap
	for _, parent := range parents {
		m = m.with(c.load(parent))
	}
	c.read[file] = m.with(own)
	return c.read[file]
}

// decodeTSConfig takes compilerOptions' baseUrl and paths. Its parents are
// what it extends by a relative path; a package's config isn't followed.
func decodeTSConfig(abs, dir string) (importMap, []string, error) {
	raw, err := sources.DecodeErr[struct {
		Extends         any // a path, or a list of them
		CompilerOptions struct {
			BaseURL string
			Paths   map[string][]string
		}
	}](abs, unmarshalJSONC)
	var parents []string
	for _, parent := range stringsIn(raw.Extends) {
		if strings.HasPrefix(parent, "./") || strings.HasPrefix(parent, "../") {
			parents = append(parents, path.Join(dir, strings.TrimSuffix(parent, ".json")+".json"))
		}
	}
	options := raw.CompilerOptions
	return importMap{options.BaseURL, dir, options.Paths, dir}, parents, err
}

// decodePackageImports takes package.json's imports, whose value is a path, or
// paths by condition.
func decodePackageImports(abs, dir string) (importMap, []string, error) {
	raw, err := sources.DecodeErr[struct{ Imports map[string]any }](abs, json.Unmarshal)
	paths := map[string][]string{}
	for key, value := range raw.Imports {
		paths[key] = stringsIn(value)
	}
	return importMap{paths: paths, pathsDir: dir}, nil, err
}

// decodeDeno takes an import map, whose key ending in / stands for each path
// below it. Its parent is the file importMap names.
func decodeDeno(abs, dir string) (importMap, []string, error) {
	raw, err := sources.DecodeErr[struct {
		Imports   map[string]string
		ImportMap string
	}](abs, unmarshalJSONC)
	var paths map[string][]string
	for key, value := range raw.Imports {
		if paths == nil {
			paths = map[string][]string{}
		}
		if strings.HasSuffix(key, "/") {
			key, value = key+"*", value+"*"
		}
		paths[key] = []string{value}
	}
	var parents []string
	if raw.ImportMap != "" && !strings.Contains(raw.ImportMap, "://") {
		parents = []string{path.Join(dir, raw.ImportMap)}
	}
	return importMap{paths: paths, pathsDir: dir}, parents, err
}

// stringsIn is each string in value, a JSON string, list, or object, the
// object's by key.
func stringsIn(value any) []string {
	var out []string
	switch v := value.(type) {
	case string:
		return []string{v}
	case []any:
		for _, item := range v {
			out = append(out, stringsIn(item)...)
		}
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			out = append(out, stringsIn(v[key])...)
		}
	}
	return out
}

// importMap is what a config says of import paths, each option with the folder
// of the config that sets it.
type importMap struct {
	baseURL, baseDir string // baseURL is "" when unset
	paths            map[string][]string
	pathsDir         string
}

// with is m with each option over sets replaced.
func (m importMap) with(over importMap) importMap {
	if over.baseURL != "" {
		m.baseURL, m.baseDir = over.baseURL, over.baseDir
	}
	if over.paths != nil {
		m.paths, m.pathsDir = over.paths, over.pathsDir
	}
	return m
}

// targets is each path from the repo root where the import s may be, best
// first, and the paths key it matched, "" for none. dir is the folder of the
// config asked, which ${configDir} names.
func (m importMap) targets(s, dir string) (targets []string, key string) {
	join := func(base, p string) string {
		if rest, ok := strings.CutPrefix(p, "${configDir}"); ok {
			base, p = dir, strings.TrimPrefix(rest, "/")
		}
		return path.Join(base, p)
	}
	base := m.pathsDir
	if m.baseURL != "" {
		base = join(m.baseDir, m.baseURL)
	}
	key, star, ok := m.match(s)
	if !ok && m.baseURL != "" {
		return []string{path.Join(base, s)}, ""
	}
	for _, target := range m.paths[key] {
		targets = append(targets, join(base, strings.Replace(target, "*", star, 1)))
	}
	return targets, key
}

// match is the paths key for the import s, and what its * stands for. An
// exact key wins, then the one with the longest text before its *.
func (m importMap) match(s string) (key, star string, ok bool) {
	if _, ok := m.paths[s]; ok {
		return s, "", true
	}
	longest := -1
	for _, k := range slices.Sorted(maps.Keys(m.paths)) {
		prefix, suffix, wild := strings.Cut(k, "*")
		if wild && len(prefix) > longest && len(s) >= len(prefix)+len(suffix) && strings.HasPrefix(s, prefix) && strings.HasSuffix(s, suffix) {
			key, star, longest = k, s[len(prefix):len(s)-len(suffix)], len(prefix)
		}
	}
	return key, star, longest >= 0
}

// aliasSpec is the import s of an npm file as the module its nearest configs
// send it to. An alias they send only out of the repo has an empty path. Any
// other miss may be a package, or a path to built files, so it's false.
func (g *graph) aliasSpec(file, s string) (spec, bool) {
	if ecosystems[path.Ext(file)] != "npm" || strings.HasPrefix(s, ".") {
		return spec{}, false
	}
	outside := false
	for _, kind := range g.configs {
		for _, config := range kind.nearest(file) {
			targets, key := kind.load(config).targets(s, dirOf(config))
			for _, target := range targets {
				if module, ok := g.npmModule(target); ok {
					return spec{module, aliased}, true
				}
			}
			_, prefixed := cutAlias(key)
			outside = outside || prefixed && !slices.ContainsFunc(targets, filepath.IsLocal)
		}
	}
	return spec{"", aliased}, outside
}

// npmSuffixes is what an npm import leaves out of a file's path, in the order
// tried.
var npmSuffixes = func() []string {
	exts := slices.Concat(TSExtensions, JSExtensions)
	suffixes := make([]string, 1, 1+2*len(exts)) // the first is "", p as it's written
	for _, start := range []string{".", "/index."} {
		for _, ext := range exts {
			suffixes = append(suffixes, start+ext)
		}
	}
	return suffixes
}()

// npmModule is the tracked file p names, or its stem when p leaves out the
// extension or index. A folder with no index is no module.
func (g *graph) npmModule(p string) (string, bool) {
	p = strings.ToLower(p)
	names := []string{p}
	if ext := path.Ext(p); jsEmitted[ext] {
		names = append(names, strings.TrimSuffix(p, ext))
	}
	for _, name := range names {
		for _, suffix := range npmSuffixes {
			file := g.known[name+suffix]
			switch {
			case !g.tracked[file]:
			case suffix == "":
				return file, true
			default:
				return moduleStem(file), true
			}
		}
	}
	return "", false
}
