package pkgcheck

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// lookupsOf is manager's lookups for a file of the repository at root,
// answered by registry with exists.
func lookupsOf(t *testing.T, manager, root string, exists ...string) *Lookups {
	t.Helper()
	return NewLookups(config.PackageLookups{Timeout: 5, Ecosystems: map[string]config.PackageLookup{
		"e": {Managers: []string{manager}, Name: `^[A-Za-z0-9][\w.-]*$`, Cmd: registry(t, exists...), Missing: `\bE404\b`},
	}}, root, root)
}

// pyProject is a repository whose environment holds every package its
// pyproject.toml declares.
func pyProject(t *testing.T) (root, site string) {
	t.Helper()
	root = testutil.Physical(t, t.TempDir())
	testutil.Git(t, root, "init", "-q")
	testutil.Write(t, filepath.Join(root, ".gitignore"), ".venv\n*_pb2.py\n")
	testutil.Write(t, filepath.Join(root, "pyproject.toml"), "[project]\nname = \"app\"\ndependencies = [\"GitPython>=3\", \"PyYAML\"]\n")
	testutil.Write(t, filepath.Join(root, "src", "app", "models.py"), "")
	testutil.Write(t, filepath.Join(root, ".venv", "pyvenv.cfg"), "include-system-site-packages = false\n")
	site = filepath.Join(root, ".venv", "lib", "python3.14", "site-packages")
	for _, f := range []string{"git/__init__.py", "gitpython-3.1.0.dist-info/METADATA", "yaml/__init__.py", "PyYAML-6.0.dist-info/METADATA", "six.py", "_cffi.cpython-314-darwin.so"} {
		testutil.Write(t, filepath.Join(site, f), "")
	}
	return root, site
}

func remove(t *testing.T, path string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownPython(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, before, after string
		want                []string
	}{
		{"names nothing provides", "", "import made_up\nimport os, another_one.sub as x\nfrom third_one.a import b\ndef f():\n    import fourth_one\n", []string{"made_up", "another_one", "fourth_one", "third_one"}},
		{"on the registry", "", "import requests\n", nil},
		{"installed under another name, a single file, an extension", "", "import git\nimport yaml\nimport six\nimport _cffi\n", nil},
		{"the standard library, removed modules too", "", "import os.path\nimport distutils.core\nfrom __future__ import annotations\n", nil},
		{"this repository's own, and relative", "", "import app.models\nimport models\nfrom . import x\nfrom .y import z\nimport schema_pb2\n", nil},
		{"a fallback for a missing module", "", "try:\n    import made_up\nexcept ImportError:\n    made_up = None\n", nil},
		{"unindented beside a fallback", "", "import made_up\ntry:\n    import another_one\nexcept (ImportError, OSError):\n    pass\n", []string{"made_up"}},
		{"in a docstring or a comment", "", "\"\"\"\nimport made_up\n\"\"\"\n# import made_up\n", nil},
		{"already there", "import made_up\n", "import made_up\nimport os\n", nil},
		{"a lookup that fails", "", "import offline_lib\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, _ := pyProject(t)
			testutil.Write(t, filepath.Join(root, "src", "app", "schema_pb2.py"), "")
			got := lookupsOf(t, "pip", root, "requests").Unknown(nil, filepath.Join(root, "src", "app", "main.py"), tc.before, tc.after)
			if !slices.Equal(got, tc.want) {
				t.Errorf("Unknown = %q, want %q", got, tc.want)
			}
		})
	}
	// Each leaves what's installed unknown, so the name can't be judged.
	for name, change := range map[string]func(t *testing.T, root, site string){
		"a declared package isn't installed": func(t *testing.T, root, _ string) {
			testutil.Write(t, filepath.Join(root, "requirements.txt"), "python-pptx==1.0\n")
		},
		"no environment": func(t *testing.T, root, _ string) { remove(t, filepath.Join(root, ".venv")) },
		"the environment sees the system's packages": func(t *testing.T, root, _ string) {
			testutil.Write(t, filepath.Join(root, ".venv", "pyvenv.cfg"), "include-system-site-packages = true\n")
		},
		"no manifest": func(t *testing.T, root, _ string) { remove(t, filepath.Join(root, "pyproject.toml")) },
		"an editable install by path": func(t *testing.T, _, site string) {
			shared := t.TempDir()
			testutil.Write(t, filepath.Join(shared, "made_up", "__init__.py"), "")
			testutil.Write(t, filepath.Join(site, "shared.pth"), shared+"\n")
		},
		"an editable install by finder": func(t *testing.T, _, site string) {
			testutil.Write(t, filepath.Join(site, "__editable___shared_0_1_finder.py"), "MAPPING: dict[str, str] = {'made_up': '/x/made_up'}\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, site := pyProject(t)
			change(t, root, site)
			if got := lookupsOf(t, "pip", root).Unknown(nil, filepath.Join(root, "main.py"), "", "import made_up\n"); len(got) != 0 {
				t.Errorf("Unknown = %q, want none", got)
			}
		})
	}
}

// Not parallel: gem is found on PATH.
func TestUnknownRuby(t *testing.T) {
	bin := t.TempDir()
	testutil.FakeTool(t, filepath.Join(bin, "gem"), filepath.Join(bin, "calls"), `[ "$RBENV_VERSION" = 9.9.9 ] && { echo "No version is set for command gem"; exit 126; }
[ "$1" = list ] && { printf 'activerecord\nconcurrent-ruby\nnet-imap\n'; exit 0; }
shift
status=0
for f; do case $f in
  net/http|oddly/named|active_record|concurrent/map) echo "/lib/$f.rb";;
  *) echo "ERROR:  Can't find Ruby library file or shared library $f" >&2; status=1;;
esac; done
exit $status`)
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	project := func(t *testing.T) string {
		root := testutil.Physical(t, t.TempDir())
		testutil.Git(t, root, "init", "-q")
		testutil.Write(t, filepath.Join(root, "Gemfile.lock"), "GEM\n  remote: https://rubygems.org/\n  specs:\n    activerecord (8.0)\n    concurrent-ruby (1.3)\n    mini_portile2 (2.8)\n    net-imap (0.5)\n\nDEPENDENCIES\n  activerecord\n")
		testutil.Write(t, filepath.Join(root, "lib", "shop", "cart.rb"), "")
		return root
	}
	for _, tc := range []struct {
		name, before, after string
		want                []string
	}{
		{"names nothing provides", "", "require 'made_up'\nrequire(\"another_one/sub\")\n", []string{"made_up", "another_one/sub"}},
		{"from a gem of another name", "", "require 'active_record'\nrequire 'concurrent/map'\n", nil},
		{"the standard library, a built-in feature, an installed gem", "", "require 'net/http'\nrequire 'enumerator'\nrequire 'jruby/util'\nrequire 'oddly/named.so'\n", nil},
		{"this repository's own", "", "require 'shop/cart'\nrequire 'cart'\nrequire './x'\nrequire_relative 'y'\n", nil},
		{"on the registry, by its path or a variant", "", "require 'sidekiq/web'\nrequire 'google/cloud/storage'\nrequire 'fancy_lib'\nrequire 'openai'\n", nil},
		{"a fallback for a missing library", "", "begin\n  require 'made_up'\nrescue LoadError\nend\n", nil},
		{"computed, or in a comment", "", "require \"#{x}/made_up\"\nrequire name\n# require 'made_up'\n", nil},
		{"already there", "require 'made_up'\n", "require 'made_up'\nrequire 'net/http'\n", nil},
		{"a lookup that fails", "", "require 'offline_lib'\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := project(t)
			got := lookupsOf(t, "bundle", root, "sidekiq", "google-cloud-storage", "fancy-lib", "ruby-openai").Unknown(nil, filepath.Join(root, "app", "main.rb"), tc.before, tc.after)
			if !slices.Equal(got, tc.want) {
				t.Errorf("Unknown = %q, want %q", got, tc.want)
			}
		})
	}
	t.Run("gem runs outside the project, where no file of it picks the program", func(t *testing.T) {
		root := project(t)
		lookupsOf(t, "bundle", root).Unknown(nil, filepath.Join(root, "main.rb"), "", "require 'made_up'\n")
		if calls := testutil.Read(t, filepath.Join(bin, "calls")); strings.Contains(calls, root+"|") {
			t.Errorf("gem ran in the project:\n%s", calls)
		}
	})
	t.Run("a name shaped like a flag never reaches gem", func(t *testing.T) {
		root := project(t)
		lookupsOf(t, "bundle", root).Unknown(nil, filepath.Join(root, "main.rb"), "", "require '--config-file=x'\nrequire '-x'\nrequire 'made_up'\n")
		calls := testutil.Read(t, filepath.Join(bin, "calls"))
		if strings.Contains(calls, "--config-file") || strings.Contains(calls, " -x") {
			t.Errorf("gem ran with a flag from the source:\n%s", calls)
		}
	})
	var file string
	for name, change := range map[string]func(root string){
		"a locked gem isn't installed": func(root string) {
			testutil.Write(t, filepath.Join(root, "Gemfile.lock"), "GEM\n  specs:\n    actionpack (8.0)\n    activerecord (8.0)\n")
		},
		"no lockfile":            func(root string) { remove(t, filepath.Join(root, "Gemfile.lock")) },
		"a generator's template": func(root string) { file = "templates/main.rb" },
		"a Ruby version that names a path": func(root string) {
			testutil.Write(t, filepath.Join(root, ".tool-versions"), "ruby path:./evil\n")
		},
		"a Ruby version mise reads from a path": func(root string) {
			testutil.Write(t, filepath.Join(root, "mise.toml"), "[tools]\nruby = \"path:./evil\"\n")
		},
		"a Ruby that won't run": func(root string) { testutil.Write(t, filepath.Join(root, ".ruby-version"), "ruby-9.9.9\n") },
	} {
		t.Run(name, func(t *testing.T) {
			file = "main.rb"
			root := project(t)
			change(root)
			if got := lookupsOf(t, "bundle", root).Unknown(nil, filepath.Join(root, file), "", "require 'made_up'\n"); len(got) != 0 {
				t.Errorf("Unknown = %q, want none", got)
			}
		})
	}
}

func TestUnknownLeavesOtherFilesAlone(t *testing.T) {
	t.Parallel()
	root, _ := pyProject(t)
	for _, path := range []string{"main.txt", "testdata/main.py", "{{name}}/main.py", "build/main.py"} {
		if got := lookupsOf(t, "pip", root).Unknown([]string{"build"}, filepath.Join(root, path), "", "import made_up\n"); got != nil {
			t.Errorf("%s: Unknown = %q, want none", path, got)
		}
	}
}

// The shipped PyPI lookup, its command swapped for a stub that prints what
// curl prints for a project PyPI has and one it hasn't.
func TestShippedPyPILookup(t *testing.T) {
	t.Parallel()
	shipped, _, err := config.Load(config.Paths{Base: "../../../kit.yml", Overlay: filepath.Join(t.TempDir(), "none.yml")})
	if err != nil {
		t.Fatal(err)
	}
	pypi, ok := shipped.PackageLookups.Ecosystems["pypi"]
	if !ok || len(pypi.Cmd) == 0 {
		t.Fatal("kit.yml has no pypi lookup")
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "curl")
	testutil.FakeTool(t, stub, filepath.Join(dir, "calls"), `case "$*" in
  *"/simple/requests/"*|*"/simple/django-anymail/"*) exit 0;;
  *) echo "curl: (22) The requested URL returned error: 404"; exit 22;;
esac`)
	pypi.Cmd = append([]string{stub}, pypi.Cmd[1:]...)
	pypi.PrivateCmd = nil // reads this machine's own pip config
	for manager, flags := range map[string][]string{
		"pip": {"--trusted-host", "--progress-bar", "--root-user-action", "--exists-action", "--use-feature", "--client-cert", "--uploaded-prior-to"},
		"uv":  {"--fork-strategy", "--color", "--allow-insecure-host", "-P", "--upgrade-package"},
		"pdm": {"-L", "--lockfile", "-k", "--skip", "--override"},
	} {
		value, _ := shipped.PackageLookups.Flags(manager)
		for _, f := range flags {
			if !slices.Contains(value, f) {
				t.Errorf("%s's %s takes a value, which pypi's value_flags would look up as a package", manager, f)
			}
		}
	}
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{"pypi": pypi}}
	for _, manager := range []string{"pip", "uv", "poetry", "pdm"} {
		for operand, want := range map[string]bool{
			"requests":                          false,
			"requests==2.34.2":                  false,
			"requests>=2,<3":                    false,
			"django-anymail[brevo]==15.3":       false,
			"requests@^2":                       false,
			"made-up-pkg":                       true,
			"made-up-pkg[extra]~=1.0":           true,
			"made_up==1; python_version < '4'":  true,
			"./local":                           false,
			"dist/app-1.0-py3-none-any.whl":     false,
			"app-1.0-py3-none-any.whl":          false,
			"git+https://acme.dev/x.git":        false,
			"x @ https://acme.dev/x-1.0.tar.gz": false,
		} {
			if got := NewLookups(c, t.TempDir(), t.TempDir()).Missing(manager, operand); got != want {
				t.Errorf("Missing(%s, %s) = %v, want %v", manager, operand, got, want)
			}
		}
	}
	for file, body := range map[string]string{
		"pyproject.toml":   "[[tool.uv.index]]\nurl = \"https://pypi.acme.dev/simple\"\n",
		"uv.toml":          "extra-index-url = [\"https://pypi.acme.dev/simple\"]\n",
		"requirements.txt": "--extra-index-url https://pypi.acme.dev/simple\nacme\n",
		"Pipfile":          "[[source]]\nurl = \"https://pypi.org/simple\"\n\n[[source]]\nurl = \"https://pypi.acme.dev/simple\"\n",
	} {
		root := t.TempDir()
		testutil.Write(t, filepath.Join(root, file), body)
		if NewLookups(c, root, root).Missing("pip", "made-up-pkg") {
			t.Errorf("%s names another index, and PyPI was asked", file)
		}
	}
	for _, host := range []string{"pypi.acme.dev", "pypi.org.acme.dev", "pypi.ops.acme.dev"} {
		root := t.TempDir()
		testutil.Write(t, filepath.Join(root, "Pipfile"), "[[source]]\nurl = \"https://"+host+"/simple\"\n")
		if NewLookups(c, root, root).Missing("pip", "made-up-pkg") {
			t.Errorf("a Pipfile with %s alone, and PyPI was asked", host)
		}
	}
	local := t.TempDir()
	testutil.Write(t, filepath.Join(local, "mylib", "pyproject.toml"), "")
	if NewLookups(c, local, local).Missing("pip", "mylib") {
		t.Error("a Python project beside the command was looked up as a package")
	}
	npm := config.PackageLookup{Managers: []string{"npm"}, Name: `^[a-z0-9][\w.-]*$`, Cmd: []string{stub, "{pkg}"}, Missing: `\b404\b`}
	if !NewLookups(config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{"npm": npm}}, local, local).Missing("npm", "mylib") {
		t.Error("a Python project beside the command hid an npm package from its lookup")
	}
	testutil.Mkdir(t, filepath.Join(local, "made-up-pkg"))
	testutil.Write(t, filepath.Join(local, "made-up-lib"), "")
	if !NewLookups(c, local, local).Missing("uv", "made-up-pkg") || !NewLookups(c, local, local).Missing("pip", "made-up-lib") {
		t.Error("an entry that's no Python project hid a package from its lookup")
	}
	root := t.TempDir()
	testutil.Write(t, filepath.Join(root, "Pipfile"), "[[source]]\nurl = \"https://pypi.org/simple\"\n")
	if !NewLookups(c, root, root).Missing("pip", "made-up-pkg") {
		t.Error("a Pipfile with PyPI alone turned the lookup off")
	}
}

// The shipped private_cmd, run with only the environment and home a case
// gives it.
func TestShippedPyPILookupLeavesTheUsersOwnIndexAlone(t *testing.T) {
	t.Parallel()
	shipped := testutil.KitConfig(t).PackageLookups.Ecosystems["pypi"].PrivateCmd
	if len(shipped) == 0 {
		t.Fatal("kit.yml's pypi lookup has no private_cmd")
	}
	for _, tc := range []struct {
		name, env, file, body string
		missing               bool
	}{
		{name: "no settings", missing: true},
		{name: "a pip setting that names no index", env: "PIP_NO_CACHE_DIR=1", missing: true},
		{name: "a pip index in the environment", env: "PIP_EXTRA_INDEX_URL=https://pypi.acme.dev/simple"},
		{name: "a uv index in the environment", env: "UV_INDEX=https://pypi.acme.dev/simple"},
		{name: "pip.conf", file: ".config/pip/pip.conf", body: "[global]\nindex-url = https://pypi.acme.dev/simple\n"},
		{name: "a pip.conf with no index", file: ".config/pip/pip.conf", body: "[global]\ntimeout = 60\n", missing: true},
		{name: "uv.toml", file: ".config/uv/uv.toml", body: "[[index]]\nurl = \"https://pypi.acme.dev/simple\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			if tc.file != "" {
				testutil.Put(t, home, tc.file, tc.body)
			}
			cmd := []string{"env", "-i", "PATH=/usr/bin:/bin", "HOME=" + home}
			if tc.env != "" {
				cmd = append(cmd, tc.env)
			}
			for _, word := range shipped {
				// This machine's own /etc settings stay out of it.
				cmd = append(cmd, strings.ReplaceAll(word, " /etc/", ` "$HOME"/etc/`))
			}
			c := config.PackageLookups{Timeout: 5, Ecosystems: map[string]config.PackageLookup{"pypi": {
				Managers: []string{"pip"}, Name: `^[a-z-]+$`, Cmd: []string{"sh", "-c", "echo 404; exit 1"}, Missing: "404", PrivateCmd: cmd,
			}}}
			if got := NewLookups(c, t.TempDir(), t.TempDir()).Missing("pip", "made-up-pkg"); got != tc.missing {
				t.Errorf("Missing = %v, want %v", got, tc.missing)
			}
		})
	}
}
