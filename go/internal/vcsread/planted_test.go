package vcsread

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// link makes name, in the repo a test runs in, a link to path.
func link(t *testing.T, name, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(name)
	if err := os.Symlink(path, name); err != nil {
		t.Fatal(err)
	}
}

// A repo copied with its .git folder can point git at any file, by its config
// or by a link, and git's errors quote what they can't read.
func TestRunPrintsNoLineOfAFileTheRepoPointsAt(t *testing.T) {
	plants := map[string]func(t *testing.T, path string){
		"link .git/config.worktree": func(t *testing.T, path string) {
			testutil.Git(t, ".", "config", "extensions.worktreeConfig", "true")
			link(t, ".git/config.worktree", path)
		},
		"link to a reftable's list": func(t *testing.T, path string) {
			testutil.Git(t, ".", "refs", "migrate", "--ref-format=reftable")
			link(t, ".git/reftable/tables.list", path)
		},
	}
	for _, key := range []string{"include.path", "includeIf.onbranch:**.path", "mailmap.file", "core.attributesFile", "core.excludesFile", "diff.orderFile"} {
		plants["config "+key] = func(t *testing.T, path string) { testutil.Git(t, ".", "config", key, path) }
	}
	for _, name := range []string{
		".mailmap", ".git/config", ".git/HEAD", ".git/packed-refs", ".git/shallow", ".git/index", ".git/commondir",
		".git/info/grafts", ".git/info/attributes", ".git/info/exclude", ".git/objects/info/alternates", ".git/refs/tags/v2",
		".git/objects/info/commit-graphs/commit-graph-chain", ".git/objects/pack/multi-pack-index.d/multi-pack-index-chain",
	} {
		plants["link "+name] = func(t *testing.T, path string) { link(t, name, path) }
	}
	for plant, set := range plants {
		for form, body := range map[string]string{"a bare word": "hunter2\n", "settings": "[default]\nkey = hunter2\n", "words": "password p@ss/hunter2\n"} {
			t.Run(plant+" to "+form, func(t *testing.T) {
				setup(t)
				bin := t.TempDir()
				testutil.Stub(t, filepath.Join(bin, "gh"), "git tag -l")
				t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
				path := filepath.Join(t.TempDir(), "secret")
				testutil.Write(t, path, body)
				set(t, path)
				for _, argv := range [][]string{
					{"git", "log", "-p"}, {"git", "show", "v2"}, {"git", "blame", "a.txt"}, {"git", "tag", "-l"},
					{"git", "ls-files"}, {"gh", "pr", "list"},
				} {
					var out bytes.Buffer
					Run(argv, &out, &out)
					if strings.Contains(strings.ToLower(out.String()), "hunter2") {
						t.Errorf("%q printed %q", argv, out.String())
					}
				}
			})
		}
	}
}

// An error about the call itself is git's own, word for word, in every repo
// git can read, one that links outside itself included.
func TestRunShowsGitsOwnErrorWhereGitReadsTheRepo(t *testing.T) {
	for name, set := range map[string]func(t *testing.T){
		"a plain repo":  func(*testing.T) {},
		"no repo":       func(t *testing.T) { t.Chdir(t.TempDir()) },
		"an empty repo": func(t *testing.T) { t.Chdir(t.TempDir()); testutil.Git(t, ".", "init", "-q") },
		"a linked worktree": func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "tree")
			testutil.Git(t, ".", "worktree", "add", "-q", dir)
			t.Chdir(dir)
		},
		"a shallow clone": func(t *testing.T) {
			from, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(t.TempDir(), "clone")
			testutil.Git(t, ".", "clone", "-q", "--depth=1", "file://"+from, dir)
			t.Chdir(dir)
		},
		"a clone that borrows objects": func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "clone")
			testutil.Git(t, ".", "clone", "-q", "--shared", ".", dir)
			t.Chdir(dir)
		},
		"an include outside the repo": func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "shared")
			testutil.Write(t, path, "[user]\n\tname = x\n")
			testutil.Git(t, ".", "config", "include.path", path)
		},
		"a config linked from elsewhere": func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			body, err := os.ReadFile(".git/config")
			if err != nil {
				t.Fatal(err)
			}
			testutil.Write(t, path, string(body))
			link(t, ".git/config", path)
		},
	} {
		t.Run(name, func(t *testing.T) {
			setup(t)
			set(t)
			for _, args := range [][]string{{"show", "nope"}, {"log", "--nope"}, {"rev-parse", "nope^{tree}"}} {
				var want, got bytes.Buffer
				plain := git.Command("", args...)
				plain.Stderr = &want
				if plain.Run() == nil || want.Len() == 0 {
					t.Fatalf("%q gave no error", args)
				}
				Run(append([]string{"git"}, args...), &bytes.Buffer{}, &got)
				if got.String() != want.String() {
					t.Errorf("%q printed %q, want git's own %q", args, got.String(), want.String())
				}
			}
		})
	}
}
