package codegraph

import (
	"bytes"
	"iter"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// clause finds the names a language's files declare: a package, a namespace,
// or an Elixir module. Its pattern reads one line that holds keyword, and its
// groups are the line's indent, the name, and what opens its block, if anything
// does.
type clause struct {
	keyword string
	pattern func() *regexp.Regexp
	once    bool // a file has one, and a later match is text in a string
	chains  bool // one with no block holds each one after it
	exact   bool // the name is what an import names, not a package of such names
}

var (
	jvmClause = clause{keyword: "package", once: true, pattern: lazyre.New("^([ \t]*)package[ \t]+([\\w.`]+)[ \t\r]*(;|$|/[/*])")}
	exClause  = clause{keyword: "defmodule", exact: true, pattern: lazyre.New(`^([ \t]*)defmodule[ \t]+([\w.]+)[ \t\r]*(do\b|,|$)`)}
	clauses   = map[string]clause{
		".java": jvmClause, ".kt": jvmClause, ".kts": jvmClause, ".ex": exClause, ".exs": exClause,
		".scala": scalaClause, ".sc": scalaClause,
		".cs":    {keyword: "namespace", pattern: lazyre.New(`^([ \t]*)namespace[ \t]+([\w.]+)[ \t\r]*([;{]|$|/[/*])`)},
		".swift": {}, // named by the project's layout: swiftModules
		".php":   {keyword: "namespace", pattern: lazyre.New(`(?:^|;|<\?php)([ \t]*)namespace[ \t]+([\w\\]+)[ \t\r]*([;{]|$)`)},
	}
	scalaClause = clause{keyword: "package", chains: true, pattern: lazyre.New("^([ \t]*)package[ \t]+(?:object[ \t]+)?([\\w.`]+)[ \t\r]*([{:]?)")}
)

// modifiers is what may come before a declaration's keyword on its line: words
// (public, non-sealed), annotations, and attributes, each with what its
// brackets hold.
const modifiers = `(?:[\w@]+(?:[.-]\w+)*(?:\([^()\n]*\)|\[[^\]\n]*\])?[ \t]+|#?\[[^\]\n]*\][ \t]*)*?`

var (
	// declaredType is a type at any depth, by a name that starts as types do,
	// so prose in a comment ("this class is") isn't one.
	declaredType = lazyre.New(`(?m)^[ \t]*` + modifiers + `(?:class|@?interface|object|trait|struct|protocol|actor|enum(?:[ \t]+class)?|record(?:[ \t]+(?:class|struct))?|type|typealias)[ \t]+([A-Z_]\w*)`)
	// declaredValue is a function or value outside any block, a Kotlin
	// extension's receiver left out.
	declaredValue = lazyre.New(`(?m)^` + modifiers + `(?:fun|def|val|var|function|const|func|let)[ \t]+(?:<[^>\n]*>[ \t]+)?(?:[\w<>?,*]+\.)?(\w+)`)
)

// maxNames is how many names one file declares, past any that code has.
const maxNames = 1_000

// slashed is a dotted or backslashed name as a path.
var slashed = strings.NewReplacer(".", "/", `\`, "/", "`", "")

// declared is the names src declares by c, each as a path. One inside
// another's block, told by its indent, has both names.
func (c clause) declared(src []byte) []string {
	type open struct {
		indent int
		name   string
	}
	var names []string
	var outer []open
	for line := range linesWith(src, c.keyword) {
		m := c.pattern().FindSubmatch(line)
		if m == nil {
			continue
		}
		indent := len(m[1])
		for len(outer) > 0 && outer[len(outer)-1].indent >= indent {
			outer = outer[:len(outer)-1]
		}
		name := slashed.Replace(string(m[2]))
		if len(outer) > 0 {
			name = path.Join(outer[len(outer)-1].name, name)
		}
		if len(name) > maxSpec { // no import can name it
			continue
		}
		if c.chains && len(m[3]) == 0 {
			indent = -1 // never popped
		}
		outer = append(outer, open{indent, name})
		names = append(names, name)
		if c.once || len(names) == maxNames {
			break
		}
	}
	return names
}

// linesWith is each line of src that holds word, without its newline. Running
// a pattern over every whole file took a second on 3,000 of them.
func linesWith(src []byte, word string) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for {
			at := bytes.Index(src, []byte(word))
			if at < 0 {
				return
			}
			line, rest, _ := bytes.Cut(src[bytes.LastIndexByte(src[:at], '\n')+1:], []byte("\n"))
			if !yield(line) {
				return
			}
			src = rest
		}
	}
}

// declaredKey is a declared name and the family of the files declaring it.
type declaredKey struct{ family, name string }

// packages is what a repo's files declare themselves to be, which an import
// of a language in clauses names, wherever the file sits.
type packages struct {
	root    string
	files   map[declaredKey][]string // who declares a name
	names   map[string][]string      // what a file declares
	members map[string][]string      // what a file defines, read on first need
	peers   map[declaredKey]map[string][]Importer
}

func readPackages(root string, files []string) *packages {
	p := &packages{root: root, files: map[declaredKey][]string{}, names: map[string][]string{},
		members: map[string][]string{}, peers: map[declaredKey]map[string][]Importer{}}
	for _, file := range files {
		if c := clauses[path.Ext(file)]; c.keyword != "" {
			for _, name := range c.declared(p.read(file)) {
				p.declare(file, name)
			}
		}
	}
	for file, module := range p.swiftModules(files) {
		p.declare(file, module)
	}
	return p
}

// declare records that file declares name.
func (p *packages) declare(file, name string) {
	if key := (declaredKey{family(file), name}); !slices.Contains(p.files[key], file) {
		p.files[key] = append(p.files[key], file)
		p.names[file] = append(p.names[file], name)
	}
}

// read is file's text, empty when it can't be read.
func (p *packages) read(file string) []byte {
	data, _ := fsx.ReadRegular(filepath.Join(p.root, file))
	return bytes.TrimPrefix(data, []byte("\ufeff"))
}

// spec is the import s of file as a declared name: a file's own (an Elixir
// module), pkg/member, or pkg/* for a whole package. It's false when no file
// here declares what s names.
func (p *packages) spec(file, s string) (spec, bool) {
	c, ok := clauses[path.Ext(file)]
	if !ok {
		return spec{}, false
	}
	fam := family(file)
	full := strings.Trim(slashed.Replace(strings.TrimPrefix(s, "global::")), "/")
	name := strings.TrimSuffix(strings.TrimSuffix(full, "/*"), "/_")
	switch known := len(p.files[declaredKey{fam, name}]) > 0; {
	case c.exact:
		return spec{name, declared}, known
	case known && full == name && path.Ext(file) != ".cs" && len(p.defining(declaredKey{fam, dirOf(name)}, path.Base(name))) > 0:
		// The class of that name, not the package. A C# using names no class.
		return spec{name, declared}, true
	case known:
		return spec{name + "/*", declared}, true
	}
	// a/b/User/Id is Id in b's User: the longest package, then its member.
	for pkg := dirOf(name); pkg != ""; pkg = dirOf(pkg) {
		if len(p.files[declaredKey{fam, pkg}]) > 0 {
			member, _, _ := strings.Cut(name[len(pkg)+1:], "/")
			return spec{pkg + "/" + member, declared}, len(p.defining(declaredKey{fam, pkg}, member)) > 0
		}
	}
	return spec{}, false
}

// reached is each file the declared name of a spec names, for the importer
// file.
func (p *packages) reached(file, name string) []string {
	if clauses[path.Ext(file)].exact {
		return p.files[declaredKey{family(file), name}]
	}
	key := declaredKey{family(file), dirOf(name)}
	if member := path.Base(name); member != "*" {
		return p.defining(key, member)
	}
	return p.files[key]
}

// defining is key's files named member, else those that define it.
func (p *packages) defining(key declaredKey, member string) []string {
	var named, defining []string
	for _, f := range p.files[key] {
		stem := strings.TrimSuffix(path.Base(f), path.Ext(f))
		// Java sees the functions of Util.kt as the class UtilKt.
		if stem == member || path.Ext(f) == ".kt" && stem+"Kt" == member {
			named = append(named, f)
		}
	}
	if len(named) > 0 {
		return named
	}
	for _, f := range p.files[key] {
		if slices.Contains(p.defined(f), member) {
			defining = append(defining, f)
		}
	}
	return defining
}

// defined is the types and outermost functions and values file defines.
func (p *packages) defined(file string) []string {
	if names, ok := p.members[file]; ok {
		return names
	}
	src := p.read(file)
	names := []string{}
	for _, pattern := range []*regexp.Regexp{declaredType(), declaredValue()} {
		for _, m := range pattern.FindAllSubmatch(src, -1) {
			names = append(names, string(m[1]))
		}
	}
	p.members[file] = names
	return names
}

// neighbors is each file that can use file with no import, being in its
// package, and names something it defines, at the first line that does.
func (p *packages) neighbors(file string) []Importer {
	var out []Importer
	if clauses[path.Ext(file)].exact {
		return nil
	}
	for _, name := range p.names[file] {
		key := declaredKey{family(file), name}
		if p.peers[key] == nil {
			p.peers[key] = p.mentions(key)
		}
		out = append(out, p.peers[key][file]...)
	}
	return out
}

// mentions is, for each file of the package key, the files that see that
// package and name something the file defines.
func (p *packages) mentions(key declaredKey) map[string][]Importer {
	owners := map[string][]string{} // a defined name -> its files
	for _, f := range p.files[key] {
		for _, name := range p.defined(f) {
			owners[name] = append(owners[name], f)
		}
	}
	users := map[string][]Importer{}
	for _, reader := range p.seeing(key) {
		seen := map[string]bool{reader: true}
		n := 0
		for line := range strings.Lines(string(p.read(reader))) {
			n++
			for word := range strings.FieldsFuncSeq(line, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
				for _, owner := range owners[word] {
					if !seen[owner] {
						seen[owner] = true
						users[owner] = append(users[owner], Importer{reader, n, "same-package"})
					}
				}
			}
		}
	}
	return users
}

// seeing is the files that see the package key with no import: its own, and
// in C# those of each namespace below it.
func (p *packages) seeing(key declaredKey) []string {
	if key.family != ".cs" {
		return p.files[key]
	}
	var files []string
	for k, declaring := range p.files {
		if k.family == key.family && fsx.Within(key.name, k.name) {
			files = append(files, declaring...)
		}
	}
	slices.Sort(files)
	return slices.Compact(files)
}
