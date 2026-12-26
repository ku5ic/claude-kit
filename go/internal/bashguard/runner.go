package bashguard

import (
	"cmp"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/pkgcheck"
)

// runner is a command that fetches a package and runs it: its name, the
// verb words after it ("" for none), the manager whose registry has the
// package, whether it runs a local install first, the flags that name the
// package apart from the command, and the flags that add a package beside
// the command's own.
type runner struct {
	name, verb, manager string
	local               bool
	packageFlags        []string
	withFlags           []string
	runsLocal           bool // its operand is the project's own command, not a package
}

var runners = []runner{
	{"npx", "", "npm", true, []string{"-p", "--package"}, nil, false},
	{"npm", "exec", "npm", true, []string{"-p", "--package"}, nil, false},
	{"npm", "x", "npm", true, []string{"-p", "--package"}, nil, false},
	{"bunx", "", "bun", true, []string{"-p", "--package"}, nil, false},
	{"bun", "x", "bun", true, []string{"-p", "--package"}, nil, false},
	{"pnpm", "dlx", "pnpm", false, []string{"--package"}, nil, false},
	{"yarn", "dlx", "yarn", false, []string{"-p", "--package"}, nil, false},
	{"uvx", "", "uv", false, []string{"--from"}, []string{"-w", "--with"}, false},
	{"uv", "tool run", "uv", false, []string{"--from"}, []string{"-w", "--with"}, false},
	{"uv", "run", "uv", false, nil, []string{"-w", "--with"}, true},
	{"pipx", "run", "pip", false, []string{"--spec"}, nil, false},
}

// fetchesPackage asks before a runner fetches a package the project doesn't
// install, and blocks one its registry says doesn't exist.
func (c *command) fetchesPackage() error {
	for _, r := range runners {
		valueFlags, registryFlags := c.st.cfg.PackageLookups.Flags(r.manager)
		valueFlags = append(valueFlags, registryFlags...)
		rest, ok := r.after(c.name, c.values(), valueFlags)
		if !ok {
			continue
		}
		var fetched, lookup []string
		for _, pkg := range r.pkgs(rest, valueFlags) {
			name := pkgcheck.Bare(pkg)
			switch {
			case strings.HasPrefix(pkg, ".") || strings.HasPrefix(pkg, "/"):
				continue
			case r.local && name == pkg && c.installs(name):
				continue
			case name != "":
				lookup = append(lookup, pkg)
			}
			fetched = append(fetched, pkg)
		}
		if len(fetched) == 0 {
			return nil
		}
		if len(lookup) > 0 && !hasFlag(rest, registryFlags) && !c.st.h.RuleDisabled("pkg-missing") {
			lookups := pkgcheck.NewLookups(c.st.cfg.PackageLookups, c.st.cwd, cmp.Or(fsx.RepoRoot(c.st.cwd), c.st.cwd))
			lookups.CacheDir = c.st.h.Paths.CacheDir()
			if p := lookups.FirstMissing(r.manager, lookup); p != "" {
				return c.block(p+" isn't on its registry\n"+layout.KV("do", "check the name before running it"), "pkg-missing")
			}
		}
		c.st.ask("this fetches and runs "+strings.Join(fetched, ", ")+", which the project doesn't install; confirm the package", "runner-fetch")
		return nil
	}
	return nil
}

// after is the words after r's name and verb in a call named name with
// words, past the options before the verb and their values. ok is false
// when the call isn't r.
func (r runner) after(name string, words, valueFlags []string) (rest []string, ok bool) {
	if name != r.name {
		return nil, false
	}
	verb := strings.Fields(r.verb)
	i := 0
	for len(verb) > 0 && i < len(words) && strings.HasPrefix(words[i], "-") {
		if slices.Contains(valueFlags, words[i]) {
			i++
		}
		i++
	}
	words = words[min(i, len(words)):]
	if len(words) < len(verb) || !slices.Equal(words[:len(verb)], verb) {
		return nil, false
	}
	return words[len(verb):], true
}

// fetched is the packages a runner's words name: named by a package flag or
// the operand, and with by a with flag.
type fetched struct{ named, with []string }

// take adds value to f when flag is one of r's that names a package.
func (r runner) take(f *fetched, flag, value string) bool {
	switch {
	case slices.Contains(r.packageFlags, flag):
		f.named = append(f.named, value)
	case slices.Contains(r.withFlags, flag):
		f.with = append(f.with, requirements(value)...)
	default:
		return false
	}
	return true
}

// pkgs are the packages rest fetches: each package flag's value up to the
// first operand, else that operand unless r runs the project's own, plus
// what each with flag's value lists. Words after the operand go to the
// command run.
func (r runner) pkgs(rest, valueFlags []string) []string {
	var got fetched
	unlisted := false // the last flag isn't a known one, so the next word may be its value
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		f, v, joined := r.flagValue(w)
		if joined && r.take(&got, f, v) {
			continue
		}
		switch {
		case i+1 < len(rest) && r.take(&got, f, rest[i+1]), slices.Contains(valueFlags, w):
			i++
			continue
		case w == "--" && i+1 < len(rest):
			w = rest[i+1]
		case strings.HasPrefix(w, "-"):
			unlisted = strings.HasPrefix(w, "--") && !joined
			continue
		case r.runsLocal && unlisted:
			unlisted = false
			continue
		}
		if len(got.named) == 0 && !r.runsLocal {
			got.named = append(got.named, w)
		}
		break
	}
	return append(got.named, got.with...)
}

// flagValue is the flag in w and the value w holds beside it, as in
// --with=rich, or -wrich for uv's short with flag, which may also end or
// sit in a cluster of flags that take none, as in -qw. ok is false when the
// value is the next word.
func (r runner) flagValue(w string) (flag, value string, ok bool) {
	if m := shortWith.FindStringSubmatch(w); m != nil && r.withFlags != nil {
		return "-w", strings.TrimPrefix(m[1], "="), m[1] != ""
	}
	return strings.Cut(w, "=")
}

// shortWith is uv's -w after any of its short flags that take no value.
var shortWith = regexp.MustCompile(`^-[mnqsvUV]*w(.*)$`)

// requirements is each package in list, uv's comma-separated form. A comma
// inside brackets, or before a version's operator, belongs to one package.
func requirements(list string) []string {
	var out []string
	start, depth := 0, 0
	for i, r := range list {
		switch r {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if next := strings.TrimLeft(list[i+1:], " "); depth == 0 && next != "" && !strings.ContainsAny(next[:1], "<>=!~") {
				out = append(out, strings.TrimSpace(list[start:i]))
				start = i + 1
			}
		}
	}
	return append(out, strings.TrimSpace(list[start:]))
}

// installs is whether the project holds name in a node_modules, from the
// command's directory up to its repo.
func (c *command) installs(name string) bool {
	stop := cmp.Or(fsx.RepoRoot(c.st.cwd), c.st.cwd)
	for dir := range fsx.Up(c.st.cwd, stop) {
		// A scoped package's bin has no scope, so only its own folder counts.
		if fsx.IsFile(filepath.Join(dir, "node_modules", name, "package.json")) ||
			!strings.HasPrefix(name, "@") && fsx.IsFile(filepath.Join(dir, "node_modules", ".bin", name)) {
			return true
		}
	}
	return false
}
