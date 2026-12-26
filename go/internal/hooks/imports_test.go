package hooks

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestGuardImports(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) (*sandbox, string) {
		k := newSandbox(t)
		dir := repo(t, filepath.Join(k.home, "proj"))
		testutil.Write(t, filepath.Join(dir, "package.json"), `{"name":"app","dependencies":{"react":"^19"}}`)
		return k, filepath.Join(dir, "src", "App.tsx")
	}
	write := func(path, content string) map[string]any {
		p := editPayload("Write", path, "s", filepath.Dir(path))
		p["tool_input"].(map[string]any)["content"] = content
		return p
	}
	t.Run("an undeclared package blocks", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		r := k.run("guard-dispatch", write(path, "import React from 'react'\nimport x from 'made-up-lib'\n"))
		r.Want(t, 2)
		r.Has(t, "imports made-up-lib, which no manifest declares", "package manager")
	})
	t.Run("a declared package goes through", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		k.run("guard-dispatch", write(path, "import React from 'react'\n")).Want(t, 0)
	})
	t.Run("pkg-undeclared in disabled_rules lets it through", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		k.overlay("disabled_rules: [pkg-undeclared]\n")
		k.run("guard-dispatch", write(path, "import x from 'made-up-lib'\n")).Want(t, 0)
	})
	t.Run("a Python import nothing provides blocks, and the rule off runs no lookup", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		dir := repo(t, filepath.Join(k.home, "proj"))
		testutil.Write(t, filepath.Join(dir, "pyproject.toml"), "[project]\ndependencies = [\"six\"]\n")
		testutil.Write(t, filepath.Join(dir, ".venv", "pyvenv.cfg"), "")
		testutil.Write(t, filepath.Join(dir, ".venv", "lib", "python3.14", "site-packages", "six-1.0.dist-info", "METADATA"), "")
		stub, calls := filepath.Join(k.home, "curl"), filepath.Join(k.home, "calls")
		testutil.FakeTool(t, stub, calls, "echo 'curl: (22) The requested URL returned error: 404'; exit 22")
		lookup := "package_lookups:\n  ecosystems:\n    pypi:\n      cmd: [" + strconv.Quote(stub) + ", \"{pkg}\"]\n      private_cmd: []\n"
		k.overlay(lookup)
		payload := write(filepath.Join(dir, "app", "new", "main.py"), "import made_up\n")
		r := k.run("guard-dispatch", payload)
		r.Want(t, 2)
		r.Has(t, "imports made_up, which isn't installed", "add the package that provides it")
		k.overlay(lookup + "disabled_rules: [pkg-undeclared]\n")
		before := testutil.Read(t, calls)
		k.run("guard-dispatch", payload).Want(t, 0)
		if after := testutil.Read(t, calls); after != before {
			t.Errorf("a disabled rule still looked packages up: %q", after)
		}
	})
}
