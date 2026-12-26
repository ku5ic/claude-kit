package about

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/resolve/kittool"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut strings.Builder
	code = Run(testutil.KitConfig(t), args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func needsASTGrep(t *testing.T) {
	t.Helper()
	if _, err := kittool.Path("ast-grep"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip(err) // kit: allow ast-grep is optional on a dev machine
	}
}

// stubSCC puts an scc that calls every file's complexity 3 first on PATH.
func stubSCC(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	testutil.Stub(t, filepath.Join(bin, "scc"), `
for f in "$@"; do case $f in *.*) rows="$rows${rows:+,}{\"Location\":\"$f\",\"Complexity\":3}" ;; esac; done
echo "[{\"Files\":[$rows]}]"
`)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
}

// fixtureRepo is codegraph's fixture as a repo of five commits, each
// changing src/app/util.ts and rust/src/lib.rs, with one accepted ADR citing
// the first.
func fixtureRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../codegraph/testdata/repo")); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if resolved, ok := strings.CutSuffix(p, ".fixture"); ok && err == nil {
			return os.Rename(p, resolved)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	testutil.Put(t, dir, "docs/adr/0001-util.md", "# 1. Keep util\n\n## Status\n\nAccepted\n\n## Decision\n\nKeep `src/app/util.ts`.\n")
	testutil.Put(t, dir, "docs/adr/0002-old.md", "# 2. Old\n\n## Status\n\nSuperseded\n\n## Decision\n\nDrop `src/app/util.ts`.\n")
	testutil.Git(t, dir, "init", "-q")
	for i := range 5 {
		for _, f := range []string{"src/app/util.ts", "rust/src/lib.rs"} {
			testutil.Put(t, dir, f, testutil.Read(t, filepath.Join(dir, f))+fmt.Sprintf("// %d\n", i))
		}
		testutil.Git(t, dir, "add", "-A")
		testutil.GitID(t, dir, "commit", "-qm", "fix: step")
	}
	return dir
}

// main.test.ts imports lib/x, which imports util, so the test reaches util
// through another file. Not parallel: stubSCC sets PATH.
func TestAbout(t *testing.T) {
	needsASTGrep(t)
	stubSCC(t)
	code, out, stderr := run(t, filepath.Join(fixtureRepo(t), "src/app/util.ts"))
	want := `src/app/util.ts
size: code, 6 lines, complexity 3
history: 5 commits in 12 months, 5 of them fixes, rank 2 of 20 by complexity times commits
used by: 3 files, tests aside
  src/app/main.ts:4
  src/lib/x.ts:1
  src/lib/y.ts:1
tests that reach it: 1 test file
  src/app/main.test.ts
changes with: 1 file of other folders, tests and docs not counted
  rust/src/lib.rs, 5 commits, degree 1.00
decided in: 1 accepted ADR
  docs/adr/0001-util.md
`
	if code != 0 || stderr != "" || out != want {
		t.Errorf("exit %d, stderr %q, got:\n%s\nwant:\n%s", code, stderr, out, want)
	}
}

// Each part that can't be read says so, and the others still print.
// Not parallel: it sets PATH.
func TestAboutSaysWhatItCannotTell(t *testing.T) {
	needsASTGrep(t)
	root := fixtureRepo(t)
	testutil.Put(t, root, "src/app/new.ts", "import \"./util\"\n")
	testutil.Put(t, root, "vendor/lib/v.ts", "export {}\n")
	bare := t.TempDir()
	testutil.Git(t, bare, "init", "-q")
	testutil.Put(t, bare, "a.ts", "export {}\n")
	withSCC := os.Getenv("PATH")
	for name, tt := range map[string]struct {
		file, path string
		has        []string
	}{
		"a new file git doesn't track yet": {root + "/src/app/new.ts", withSCC, []string{"size: code, 1 line", "history: 0 commits", "used by: 0 files", "changes with: 0 files"}},
		"a language with no scanner":       {root + "/docs/fmt.md", withSCC, []string{"size: doc", "used by: not known, no import scanner for fmt.md", "decided in: 0 accepted ADRs"}},
		"a file in a skipped folder":       {root + "/vendor/lib/v.ts", withSCC, []string{"size: not measured", "used by: 0 files", "decided in: 0 accepted ADRs"}},
		"no commit and no ADR folder":      {bare + "/a.ts", withSCC, []string{"history: 0 commits", "changes with: 0 files", "decided in: no ADR folder"}},
		"no scc and no ast-grep":           {root + "/src/app/util.ts", "/usr/bin:/bin", []string{"size: code, 6 lines\n", "history: 5 commits", "scc isn't installed", "used by: not known, ast-grep isn't installed", "changes with: 1 file", "decided in: 1 accepted ADR"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("PATH", tt.path)
			code, out, stderr := run(t, tt.file)
			if code != 0 || stderr != "" {
				t.Errorf("exit %d, stderr %q", code, stderr)
			}
			testutil.Has(t, out, tt.has...)
		})
	}
}

func TestAboutRefusesWhatIsNoFileOfARepo(t *testing.T) {
	t.Parallel()
	loose := t.TempDir()
	testutil.Put(t, loose, "a.ts", "")
	for name, tt := range map[string]struct {
		args []string
		want string
	}{
		"no argument":        {nil, "usage: kit about <file>"},
		"two files":          {[]string{"a", "b"}, "usage: kit about <file>"},
		"a flag":             {[]string{"--all"}, "usage: kit about <file>"},
		"a folder":           {[]string{loose}, "no such file"},
		"a missing file":     {[]string{loose + "/b.ts"}, "no such file"},
		"a file outside git": {[]string{loose + "/a.ts"}, "not inside a git repository"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			code, out, stderr := run(t, tt.args...)
			if code != 2 || out != "" || !strings.Contains(stderr, tt.want) {
				t.Errorf("exit %d, stdout %q, stderr %q, want 2 and %q", code, out, stderr, tt.want)
			}
		})
	}
}

// Each list stops at its limit and says how many it left out.
func TestAboutCapsItsLists(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	root := t.TempDir()
	testutil.Git(t, root, "init", "-q")
	testutil.Put(t, root, "a.ts", "export {}\n")
	for i := range 9 {
		testutil.Put(t, root, fmt.Sprintf("u%d.ts", i), "import \"./a\"\n")
		testutil.Put(t, root, fmt.Sprintf("u%d.test.ts", i), "import \"./a\"\n")
	}
	_, out, _ := run(t, filepath.Join(root, "a.ts"))
	testutil.Has(t, out, "used by: 9 files", "u5.ts:1\n  ... 3 more\n", "tests that reach it: 9 test files", "u5.test.ts\n  ... 3 more\n")
	testutil.Lacks(t, out, "u6.")
}

// A name can hold what clears the screen, or a line that looks like the
// kit's own.
func TestAboutQuotesANameThatIsNotPlainText(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	root := t.TempDir()
	testutil.Git(t, root, "init", "-q")
	testutil.Put(t, root, "a.py", "x = 1\n")
	testutil.Put(t, root, "z\x1b[2J.py", "import a\n")
	testutil.Put(t, root, "test_\r.py", "import a\n")
	testutil.Put(t, root, "docs/adr/1\nfake: line.md", "# 1. X\n\n## Status\n\nAccepted\n\n## Decision\n\nUse `a.py`.\n")
	_, out, _ := run(t, filepath.Join(root, "a.py"))
	testutil.Has(t, out, `  "z\x1b[2J.py":1`, `  "test_\r.py"`, `  "docs/adr/1\nfake: line.md"`)
	testutil.Lacks(t, out, "\x1b", "\r", "\nfake")
}

// kit about needs no permission prompt. Not parallel: HostileRepo sets the
// environment.
func TestAboutRunsNoProgramTheRepoNames(t *testing.T) {
	dir, ran := testutil.HostileRepo(t)
	if code, _, stderr := run(t, filepath.Join(dir, "a.txt")); code != 0 {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	testutil.Put(t, dir, "b.ts", "export {}\n")
	run(t, filepath.Join(dir, "b.ts"))
	if got := ran(); got != "" {
		t.Errorf("ran %s", got)
	}
}
