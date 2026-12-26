package codegraph

import (
	"bytes"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// Each row asks who imports file. In each, src/user.ts holds the import
// that the config settles.
func TestImportersFollowTheAliasesAConfigDeclares(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	for name, tt := range map[string]struct {
		files  map[string]string
		file   string
		want   []string
		stderr string // what stderr holds; "" for nothing
	}{
		"an exact key": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"@ui": ["./src/ui/index.ts"]}}}`, "src/ui/index.ts": "", "src/user.ts": `import "@ui"`},
			file:  "src/ui/index.ts", want: []string{"src/user.ts"},
		},
		"a * key": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"@nuka/*": ["./src/*"]}}}`, "src/ui/box.tsx": "", "src/user.ts": `import "@nuka/ui/box"`},
			file:  "src/ui/box.tsx", want: []string{"src/user.ts"},
		},
		"a * key naming a folder's index": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "src/ui/index.tsx": "", "src/user.ts": `import "#/ui"`},
			file:  "src/ui/index.tsx", want: []string{"src/user.ts"},
		},
		"a .js import of a .ts file": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "src/a.ts": "", "src/user.ts": `import "#/a.js"`},
			file:  "src/a.ts", want: []string{"src/user.ts"},
		},
		"the longest * key": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./src/*"], "#/ui/*": ["./design/*"]}}}`, "src/ui/box.ts": "", "design/box.ts": "", "src/user.ts": `import "#/ui/box"`},
			file:  "src/ui/box.ts",
		},
		"the first of two targets that exists": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./gen/*", "./src/*"]}}}`, "src/a.ts": "", "src/user.ts": `import "#/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"},
		},
		"not the second when the first exists": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./gen/*", "./src/*"]}}}`, "gen/a.ts": "", "src/a.ts": "", "src/user.ts": `import "#/a"`},
			file:  "src/a.ts",
		},
		"baseUrl alone": {
			files: map[string]string{"web/jsconfig.json": `{"compilerOptions": {"baseUrl": "./app"}}`, "web/app/a.ts": "", "web/src/user.ts": `import "a"`},
			file:  "web/app/a.ts", want: []string{"web/src/user.ts"},
		},
		"paths from baseUrl": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"baseUrl": "src", "paths": {"#/*": ["lib/*"]}}}`, "src/lib/a.ts": "", "src/user.ts": `import "#/a"`},
			file:  "src/lib/a.ts", want: []string{"src/user.ts"},
		},
		"paths of an extended config, from its own folder": {
			files: map[string]string{"tsconfig.json": `{"extends": "./config/base"}`, "config/base.json": `{"compilerOptions": {"paths": {"#/*": ["../src/*"]}}}`, "src/a.ts": "", "src/user.ts": `import "#/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"},
		},
		"the last of two extended configs": {
			files: map[string]string{
				"tsconfig.json": `{"extends": ["./one.json", "./two.json"]}`, "one.json": `{"compilerOptions": {"paths": {"#/*": ["./one/*"]}}}`,
				"two.json": `{"compilerOptions": {"paths": {"#/*": ["./two/*"]}}}`, "one/a.ts": "", "two/a.ts": "", "src/user.ts": `import "#/a"`,
			},
			file: "two/a.ts", want: []string{"src/user.ts"},
		},
		"${configDir} in an extended config": {
			files: map[string]string{"base.json": `{"compilerOptions": {"paths": {"#/*": ["${configDir}/src/*"]}}}`, "web/tsconfig.json": `{"extends": "../base.json"}`, "web/src/a.ts": "", "web/src/user.ts": `import "#/a"`},
			file:  "web/src/a.ts", want: []string{"web/src/user.ts"},
		},
		"configs that extend each other": {
			files: map[string]string{"tsconfig.json": `{"extends": "./b.json", "compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "b.json": `{"extends": "./tsconfig.json"}`, "src/a.ts": "", "src/user.ts": `import "#/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"},
		},
		"comments and trailing commas": {
			files: map[string]string{"tsconfig.json": "{\n// one, }\n\"compilerOptions\": { /* two\n */ \"paths\": {\"#//*\": [\"./src/*\", ], \",}\": [\"./x\"], }, },\n}", "src/a.ts": "", "src/user.ts": `import "#//a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"},
		},
		"each package's own config": {
			files: map[string]string{
				"a/tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "a/src/x.ts": "", "a/src/user.ts": `import "#/x"`,
				"b/tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "b/src/x.ts": "", "b/src/user.ts": `import "#/x"`,
			},
			file: "b/src/x.ts", want: []string{"b/src/user.ts"},
		},
		"a variant beside a tsconfig.json with no paths": {
			files: map[string]string{"tsconfig.json": `{"references": [{"path": "./tsconfig.app.json"}]}`, "tsconfig.app.json": `{"compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "src/a.ts": "", "src/user.ts": `import "#/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"},
		},
		"a declared @/ names one file, not each that ends like it": {
			files: map[string]string{"web/tsconfig.json": `{"compilerOptions": {"paths": {"@/*": ["./*"]}}}`, "web/lib/a.ts": "", "old/lib/a.ts": "", "web/user.ts": `import "@/lib/a"`},
			file:  "old/lib/a.ts",
		},
		"a declared @/ out of the repo": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"@/*": ["../shared/*"]}}}`, "src/a.ts": "", "src/user.ts": `import "@/a"`},
			file:  "src/a.ts",
		},
		"an @/ no config declares": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"*": ["./types/*"]}}}`, "src/a.ts": "", "src/user.ts": `import "@/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"},
		},
		"another kind of file with the same stem": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "src/a.ts": "", "src/a.css": "", "src/user.ts": `import "#/a.css"`},
			file:  "src/a.ts",
		},
		"a broken config": {
			files: map[string]string{"tsconfig.json": `{"compilerOptions": `, "src/a.ts": "", "src/user.ts": `import "@/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"}, stderr: "skipped manifest: tsconfig.json: ",
		},
		"a missing extended config": {
			files: map[string]string{"tsconfig.json": `{"extends": "./.gen/tsconfig.json", "compilerOptions": {"paths": {"#/*": ["./src/*"]}}}`, "src/a.ts": "", "src/user.ts": `import "#/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"}, stderr: "skipped manifest: .gen/tsconfig.json: ",
		},
		"an extended config out of the repo": {
			files: map[string]string{"tsconfig.json": `{"extends": "../base.json"}`, "src/a.ts": "", "src/user.ts": `import "@/a"`},
			file:  "src/a.ts", want: []string{"src/user.ts"}, stderr: "skipped manifest: ../base.json: outside the repo",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			uses, err := Importers(reachRepo(t, tt.files), tt.file, nil, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, i := range uses.Importers {
				got = append(got, i.File)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("importers %q, want %q", got, tt.want)
			}
			if out := stderr.String(); !strings.Contains(out, tt.stderr) || (tt.stderr == "") != (out == "") {
				t.Errorf("stderr %q, want %q", out, tt.stderr)
			}
		})
	}
}

// An alias is an edge, not an external. A package that shares a folder's
// name under baseUrl stays one, since a folder with no index is no module.
func TestDepsResolvesAnAliasAndKeepsAPackage(t *testing.T) {
	t.Parallel()
	out, _ := deps(t, map[string]string{
		"tsconfig.json": `{"compilerOptions": {"baseUrl": "src", "paths": {"@nuka/*": ["./*"]}}}`,
		"package.json":  `{"dependencies": {"graphql": "16"}}`,
		"src/ui/box.ts": "", "src/graphql/q.ts": "", "src/app/main.ts": "",
	}, "src/app/main.ts\t\"@nuka/ui/box\"\nsrc/app/main.ts\t\"graphql\"\n", nil)
	if got := testutil.Read(t, filepath.Join(out, "imports-resolved.tsv")); got != "src/app/main.ts\tsrc/ui/box\n" {
		t.Errorf("imports-resolved:\n%s", got)
	}
	if got := testutil.Read(t, filepath.Join(out, "externals.tsv")); got != "1\tgraphql\tdeclared\n" {
		t.Errorf("externals:\n%s", got)
	}
}

// A repo can link a manifest to a pipe or a device, whose read never ends.
func TestImportersReadNoManifestLinkedToAPipe(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	root := reachRepo(t, map[string]string{"src/a.ts": "", "src/user.ts": `import "./a"`})
	for _, name := range []string{"tsconfig.json", "package.json", "Cargo.toml", "pyproject.toml", "requirements.txt", "Gemfile", "go.mod", "pubspec.yaml"} {
		testutil.LinkToPipe(t, filepath.Join(root, name))
	}
	done := make(chan error, 1)
	go func() {
		_, err := Importers(root, "src/a.ts", nil, io.Discard)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(20 * time.Second):
		t.Error("a read of the pipe hung")
	}
}
