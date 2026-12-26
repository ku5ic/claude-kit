package run

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/enforce"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// archive is a tar of entries, each a symlink when link is set, else a
// file holding name.
func archive(t *testing.T, entries ...[2]string) *tar.Reader {
	t.Helper()
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	for _, e := range entries {
		name, link := e[0], e[1]
		hdr := &tar.Header{Name: name, Mode: 0o644, Typeflag: tar.TypeReg, Size: int64(len(name))}
		if link != "" {
			hdr = &tar.Header{Name: name, Linkname: link, Typeflag: tar.TypeSymlink}
		}
		if err := w.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if link == "" {
			if _, err := w.Write([]byte(name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return tar.NewReader(&buf)
}

// A base commit may come from anyone, so its tree can't write outside the
// cache through a link it carries.
func TestUntarKeepsTheBaseTreeInsideItsDir(t *testing.T) {
	t.Parallel()
	for name, entries := range map[string]func(outside string) [][2]string{
		"a link to an absolute path":    func(outside string) [][2]string { return [][2]string{{"a", outside}} },
		"a link climbing out":           func(string) [][2]string { return [][2]string{{"a", "../outside"}} },
		"a file named outside the tree": func(string) [][2]string { return [][2]string{{"../outside/x", ""}} },
		// Lexically tree/outside; y is tree, so its .. is tree's parent.
		"a link climbing out through another link": func(string) [][2]string { return [][2]string{{"y", "."}, {"x", "y/../outside"}} },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// outside sits beside the tree, so a red run writes nowhere else.
			base := t.TempDir()
			outside := filepath.Join(base, "outside")
			if err := os.Mkdir(outside, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := untar(archive(t, entries(outside)...), filepath.Join(base, "tree")); err == nil {
				t.Error("no error")
			}
			if left, _ := os.ReadDir(outside); len(left) != 0 {
				t.Errorf("wrote outside the tree: %v", left)
			}
		})
	}
	t.Run("a link inside the tree is made", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "tree")
		if err := untar(archive(t, [2]string{"x", ""}, [2]string{"y", "x"}), dir); err != nil {
			t.Fatal(err)
		}
		if got, err := os.Readlink(filepath.Join(dir, "y")); err != nil || got != "x" {
			t.Errorf("y -> %q, %v; want x", got, err)
		}
	})
	t.Run("a link up through a real directory is made", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "tree")
		if err := untar(archive(t, [2]string{"x", ""}, [2]string{"d/f", ""}, [2]string{"d/up", "../x"}), dir); err != nil {
			t.Fatal(err)
		}
	})
}

// commitBase is a repo's one commit as a Base with a cache of its own.
func commitBase(t *testing.T) *Base {
	t.Helper()
	root := t.TempDir()
	testutil.Put(t, root, "a.txt", "a")
	testutil.Git(t, root, "init", "-q")
	testutil.Git(t, root, "add", ".")
	testutil.GitID(t, root, "commit", "-qm", "a")
	sha, err := git.Line(root, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return &Base{Root: root, SHA: sha, CacheDir: t.TempDir()}
}

// The cache drops a base no run used for a while, and only a whole one.
func TestABaseInUseOutlivesTheCachesLimit(t *testing.T) {
	t.Parallel()
	b := commitBase(t)
	if err := b.unpack(t.Context()); err != nil {
		t.Fatal(err)
	}
	month := time.Now().Add(30 * 24 * time.Hour)
	testutil.Age(t, 30*24*time.Hour, b.dir(), b.dir()+".done")
	if err := b.unpack(t.Context()); err != nil {
		t.Fatal(err)
	}
	cache.Prune(b.CacheDir, time.Now())
	testutil.Read(t, filepath.Join(b.dir(), "a.txt"))
	cache.Prune(b.CacheDir, month)
	if left, _ := os.ReadDir(filepath.Dir(b.dir())); len(left) != 0 {
		t.Errorf("an unused base left %v", left)
	}
}

func TestABaseWhoseTreeIsGoneIsUnpackedAgain(t *testing.T) {
	t.Parallel()
	b := commitBase(t)
	for range 2 {
		if err := b.unpack(t.Context()); err != nil {
			t.Fatal(err)
		}
		testutil.Read(t, filepath.Join(b.dir(), "a.txt"))
		if err := os.RemoveAll(b.dir()); err != nil {
			t.Fatal(err)
		}
	}
}

// A second unpack that fails partway leaves nothing that says it's whole.
func TestAFailedUnpackIsntTakenForAWholeTree(t *testing.T) {
	t.Parallel()
	b := commitBase(t)
	if err := b.unpack(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(b.dir()); err != nil {
		t.Fatal(err)
	}
	root := b.Root
	b.Root = t.TempDir()
	if err := b.unpack(t.Context()); err == nil {
		t.Fatal("no error outside a repo")
	}
	testutil.Mkdir(t, b.dir())
	b.Root = root
	if err := b.unpack(t.Context()); err != nil {
		t.Fatal(err)
	}
	testutil.Read(t, filepath.Join(b.dir(), "a.txt"))
}

func TestAnUnpackSaysWhyGitFailed(t *testing.T) {
	t.Parallel()
	b := commitBase(t)
	b.SHA = strings.Repeat("0", 40)
	if err := b.unpack(t.Context()); err == nil || !strings.Contains(err.Error(), "exit status 128") {
		t.Errorf("err %v, want git's", err)
	}
}

// A base another run holds past the Stop's limit counts as no answer.
func TestABaseHeldPastTheLimitGivesNoAnswer(t *testing.T) {
	t.Parallel()
	b := commitBase(t)
	unlock, err := cache.Lock(t.Context(), b.dir()+".lock")
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	done := make(chan bool, 1)
	go func() {
		_, ok := b.output(enforce.Gate{Body: "true", Dir: b.Root}, 200*time.Millisecond)
		done <- ok
	}()
	select {
	case ok := <-done:
		if ok {
			t.Error("a held base gave an answer")
		}
	case <-time.After(5 * time.Second):
		t.Error("still waiting for the lock")
	}
}

func TestUnpackRunsNoProgramTheRepoNames(t *testing.T) {
	dir, ran := testutil.HostileRepo(t)
	sha, err := git.Line(dir, "rev-parse", "main")
	if err != nil {
		t.Fatal(err)
	}
	b := &Base{Root: dir, SHA: sha, CacheDir: t.TempDir()}
	if err := b.unpack(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Read(t, filepath.Join(b.dir(), "a.txt")); got != "one\n" {
		t.Errorf("a.txt = %q", got)
	}
	if got := ran(); got != "" {
		t.Errorf("ran %s", got)
	}
}

// Two runs on one base, a main-session Stop and a subagent's, share its
// tree: the second waits for the first's unpack instead of deleting it.
func TestUnpackWaitsForAnotherRunsUnpack(t *testing.T) {
	t.Parallel()
	b := commitBase(t)
	unlock, err := cache.Lock(t.Context(), b.dir()+".lock")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- b.unpack(t.Context()) }()
	select {
	case err := <-done:
		unlock()
		t.Fatalf("unpack ran while another run held the base (err %v)", err)
	case <-time.After(300 * time.Millisecond):
	}
	unlock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(b.dir(), "a.txt")); err != nil {
		t.Error(err)
	}
}
