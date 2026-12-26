package pkgcheck

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/codegraph"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

var (
	pyImport = regexp.MustCompile(`(?m)^([ \t]*)(?:import[ \t]+([^#;\n]+)|from[ \t]+(\w[\w.]*)[ \t]+import\b)`)
	pyModule = regexp.MustCompile(`^(\w+)(?:\.\w+)*(?:\s+as\s+\w+)?$`)
	// tripleQuoted is a multi-line string, which may hold code of its own.
	tripleQuoted = regexp.MustCompile(`(?s)'''.*?'''|""".*?"""`)
	pyFallback   = regexp.MustCompile(`\bexcept\b[^\n]*\b(?:ImportError|ModuleNotFoundError)\b`)
	// pyRemoved are the standard library's modules until 3.10 to 3.13, which
	// code for an older Python still imports.
	pyRemoved = []string{"aifc", "asynchat", "asyncore", "audioop", "binhex", "cgi", "cgitb", "chunk", "crypt", "distutils",
		"formatter", "imghdr", "imp", "lib2to3", "mailcap", "msilib", "nis", "nntplib", "ossaudiodev", "parser", "pipes",
		"smtpd", "sndhdr", "spwd", "sunau", "symbol", "telnetlib", "uu", "xdrlib"}
	pySystemSite = regexp.MustCompile(`(?mi)^include-system-site-packages\s*=\s*true`)
	// pyEditable is a module an editable install's finder maps to its path.
	pyEditable = regexp.MustCompile(`'(\w+)(?:\.\w+)*': `)
)

func (l *Lookups) pythonUnknown(path, before, after string) []string {
	names := slices.DeleteFunc(added(pyModules(before), pyModules(after)), func(name string) bool {
		return codegraph.PythonStdlib(name) || slices.Contains(pyRemoved, name)
	})
	if len(names) == 0 {
		return nil
	}
	modules, ok := l.installedModules(filepath.Dir(path))
	if !ok {
		return nil
	}
	local, ok := l.localNames(path, ".py", ".pyi", ".pyx", ".so")
	if !ok {
		return nil
	}
	names = slices.DeleteFunc(names, func(name string) bool { return modules[name] || local[name] })
	missing := l.allMissing("pip", names)
	var out []string
	for i, name := range names {
		if missing[i] {
			out = append(out, name)
		}
	}
	return out
}

// pyModules is the top-level module of each absolute import in src.
func pyModules(src string) []string {
	src = tripleQuoted.ReplaceAllString(src, "")
	var out []string
	for _, list := range imports(pyImport, pyFallback, 2, src) {
		for module := range strings.SplitSeq(list, ",") {
			if m := pyModule.FindStringSubmatch(strings.TrimSpace(module)); m != nil {
				out = append(out, m[1])
			}
		}
	}
	for _, module := range imports(pyImport, pyFallback, 3, src) {
		name, _, _ := strings.Cut(module, ".")
		out = append(out, name)
	}
	return out
}

// installedModules is every top-level module in the virtual environment
// nearest dir. ok is false when that isn't all the code there may import:
// with no environment, one that sees the system's packages, no manifest, or
// a declared package that isn't installed, whose modules nobody can name.
func (l *Lookups) installedModules(dir string) (modules map[string]bool, ok bool) {
	declared, env := sources.Deps{}, ""
	for up := range fsx.Up(dir, l.root) {
		maps.Copy(declared, sources.PythonDeps(up))
		if found, _ := filepath.Glob(filepath.Join(up, "*", "pyvenv.cfg")); env == "" && len(found) > 0 {
			env = found[0]
		}
	}
	config, err := os.ReadFile(env)
	if err != nil || len(declared) == 0 || pySystemSite.Match(config) {
		return nil, false
	}
	modules = map[string]bool{}
	entries, _ := filepath.Glob(filepath.Join(filepath.Dir(env), "lib", "python*", "site-packages", "*"))
	for _, entry := range entries {
		name, isDist := distribution(entry)
		if isDist {
			delete(declared, name)
			continue
		}
		addInstalled(modules, entry)
	}
	return modules, len(declared) == 0
}

// distribution is the package whose metadata the site-packages entry holds.
func distribution(entry string) (name string, ok bool) {
	base, ext := filepath.Base(entry), filepath.Ext(entry)
	if ext != ".dist-info" && ext != ".egg-info" {
		return "", false
	}
	name, _, _ = strings.Cut(strings.TrimSuffix(base, ext), "-")
	return sources.PyName(name), true
}

// addInstalled adds the modules a site-packages entry provides: its own, or
// those an editable install's .pth or finder file points to.
func addInstalled(modules map[string]bool, entry string) {
	name := filepath.Base(entry)
	addModule(modules, name)
	if filepath.Ext(name) == ".pth" {
		addPathFile(modules, entry)
	}
	if strings.HasPrefix(name, "__editable__") {
		data, _ := os.ReadFile(entry)
		for _, m := range pyEditable.FindAllSubmatch(data, -1) {
			modules[string(m[1])] = true
		}
	}
}

// addModule adds the module a file or directory named entry holds: six.py is
// six, and _cffi.cpython-314-darwin.so is _cffi.
func addModule(modules map[string]bool, entry string) {
	name, _, _ := strings.Cut(entry, ".")
	modules[name] = true
}

// addPathFile adds the modules in each directory a .pth file puts on
// Python's path.
func addPathFile(modules map[string]bool, file string) {
	sources.EachLine(file, func(line string) {
		if !filepath.IsAbs(line) {
			return
		}
		entries, _ := os.ReadDir(line)
		for _, e := range entries {
			addModule(modules, e.Name())
		}
	})
}
