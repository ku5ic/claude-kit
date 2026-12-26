package bashguard

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/pkgcheck"
)

// runner is a command that fetches a package and runs it: its name, the
// verb words after it ("" for none), the manager whose registry has the
// package, whether it runs a local install first, and the flags that name
// the package apart from the command.
type runner struct {
	name, verb, manager string
	local               bool
	packageFlags        []string
}

var runners = []runner{
	{"npx", "", "npm", true, []string{"-p", "--package"}},
	{"npm", "exec", "npm", true, []string{"-p", "--package"}},
	{"npm", "x", "npm", true, []string{"-p", "--package"}},
	{"bunx", "", "bun", true, []string{"-p", "--package"}},
	{"bun", "x", "bun", true, []string{"-p", "--package"}},
	{"pnpm", "dlx", "pnpm", false, []string{"--package"}},
	{"yarn", "dlx", "yarn", false, []string{"-p", "--package"}},
	{"uvx", "", "uv", false, []string{"--from"}},
	{"uv", "tool run", "uv", false, []string{"--from"}},
	{"pipx", "run", "pip", false, []string{"--spec"}},
}

// fetchesPackage asks before a runner fetches a package the project doesn't
// install, and blocks one its registry says doesn't exist.
func (c *command) fetchesPackage() error {
	for _, r := range runners {
		valueFlags, registryFlags := c.st.cfg.PackageLookups.Flags(r.manager)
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

// pkgs are the packages rest fetches: each package flag's value up to the
// first operand, else that operand. Words after it go to the command run.
func (r runner) pkgs(rest, valueFlags []string) []string {
	var out []string
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		if w == "--" {
			if len(out) == 0 && i+1 < len(rest) {
				out = append(out, rest[i+1])
			}
			return out
		}
		if f, v, ok := strings.Cut(w, "="); ok && slices.Contains(r.packageFlags, f) {
			out = append(out, v)
			continue
		}
		switch {
		case slices.Contains(r.packageFlags, w) && i+1 < len(rest):
			i++
			out = append(out, rest[i])
		case slices.Contains(valueFlags, w):
			i++
		case strings.HasPrefix(w, "-"):
		default:
			if len(out) == 0 {
				out = append(out, w)
			}
			return out
		}
	}
	return out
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
