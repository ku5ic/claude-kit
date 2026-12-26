package codegraph

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// reachRepo is a repo holding files, each with its text.
func reachRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	testutil.Git(t, root, "init", "-q")
	for name, body := range files {
		testutil.Put(t, root, name, body+"\n")
	}
	return root
}

func isTest(file string) bool { return strings.Contains(file, "test") }

func TestReachFollowsImportersToTheirTests(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	for name, tt := range map[string]struct {
		files map[string]string
		file  string
		want  []string // nearest first
	}{
		"through a file, an alias, and a cycle": {
			files: map[string]string{
				"src/a.ts": `import "./d"`, "src/b.ts": `import "./a"`, "src/c.ts": `import "@/b"`, "src/d.ts": `import "./c"`,
				"src/a.test.ts": `import "./a"`, "src/c.test.ts": `import "./c"`, "src/other.test.ts": `import "./other"`, "src/other.ts": "",
			},
			file: "src/a.ts",
			want: []string{"src/a.test.ts", "src/c.test.ts"},
		},
		"a Go package's own tests, then its importers'": {
			files: map[string]string{
				"go.mod": "module example.com/m", "lib/a.go": "package lib", "lib/b.go": "package lib", "lib/b_test.go": "package lib",
				"app/x.go": "package app\n\nimport _ \"example.com/m/lib\"", "app/y.go": "package app", "app/y_test.go": "package app",
				"cmd/main.go": "package main\n\nimport _ \"example.com/m/app\"", "cmd/main_test.go": "package main", "far/f_test.go": "package far",
			},
			file: "lib/a.go",
			want: []string{"lib/b_test.go", "app/y_test.go", "cmd/main_test.go"},
		},
		"a Python package's __init__": {
			files: map[string]string{
				"app/__init__.py": "", "app/models/__init__.py": "", "app/models/user.py": "x = 1",
				"app/views.py": "from app.models.user import x", "tests/test_views.py": "from app import views",
			},
			file: "app/models/__init__.py",
			want: []string{"tests/test_views.py"},
		},
		"a Java class's own package, then its importers'": {
			files: map[string]string{
				"main/User.java": "package a;\npublic class User {}", "test/UserTest.java": "package a;\nclass UserTest { User u; }",
				"main/Repo.java": "package b;\nimport a.User;\npublic class Repo {}", "test/RepoTest.java": "package b;\nclass RepoTest { Repo r; }",
				"test/FarTest.java": "package a;\nclass FarTest {}",
			},
			file: "main/User.java",
			want: []string{"test/UserTest.java", "test/RepoTest.java"},
		},
		"a test ends the walk": {
			files: map[string]string{"a.ts": "", "a.test.ts": `import "./a"`, "b.test.ts": `import "./a.test"`},
			file:  "a.ts",
			want:  []string{"a.test.ts"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := reachRepo(t, tt.files)
			uses, tests, err := Reach(root, tt.file, nil, isTest, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(tests, tt.want) {
				t.Errorf("tests %q, want %q", tests, tt.want)
			}
			direct, err := Importers(root, tt.file, nil, io.Discard)
			if err != nil || !slices.Equal(uses.Importers, direct.Importers) {
				t.Errorf("importers %v, want blast-radius's %v (%v)", uses.Importers, direct.Importers, err)
			}
		})
	}
}

// a/x.go changes five times with b/y.go and with a file of its own folder,
// five times over a year ago with c/z.go, and four times with d/few.go.
// Not parallel: it sets the commits' dates.
func TestPartnersAreTheFilesAFileChangesWith(t *testing.T) {
	root := t.TempDir()
	testutil.Git(t, root, "init", "-q")
	commit := func(when string, n int, files ...string) {
		t.Setenv("GIT_COMMITTER_DATE", when)
		for i := range n {
			for _, f := range append(files, "a/x.go") {
				testutil.Put(t, root, f, fmt.Sprintf("%s %d\n", when, i))
			}
			testutil.Git(t, root, "add", "-A")
			testutil.GitID(t, root, "commit", "-qm", "c")
		}
	}
	commit("2001-02-03T00:00:00Z", 5, "c/z.go")
	commit("", 5, "b/y.go", "a/w.go")
	commit("", 4, "d/few.go")

	got, err := Partners(root, "a/x.go", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Partner{{File: "b/y.go", Shared: 5, Degree: 1}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStandingRanksAFileAmongTheScored(t *testing.T) {
	stubSCC(t)
	root := filesRepo(t)
	for file, want := range map[string]Standing{
		"web/card.tsx": {Kind: "ui", Lines: 1, Complexity: 2, Commits: 1, Rank: 2, Ranked: 2},
		"api/gen.go":   {Kind: "generated", Lines: 2, Complexity: -1, Commits: 1, Ranked: 2},
	} {
		got, ok, err := StandingOf(root, file, []string{"vendor"}, []string{"deps.lock"}, io.Discard)
		if err != nil || !ok || got != want {
			t.Errorf("%s: %+v, %v, %v, want %+v", file, got, ok, err, want)
		}
	}
	if _, ok, err := StandingOf(root, "vendor/lib.go", []string{"vendor"}, nil, io.Discard); ok || err != nil {
		t.Errorf("a skipped file has a standing: %v, %v", ok, err)
	}
}
