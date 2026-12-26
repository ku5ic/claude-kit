package scratchdir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func tmp(t *testing.T) string {
	t.Helper()
	return testutil.Physical(t, t.TempDir())
}

func newRepo(t *testing.T) string {
	t.Helper()
	repo := tmp(t)
	testutil.Git(t, repo, "init", "-q", "-b", "main")
	return repo
}

func registry(home string) string { return filepath.Join(home, "logs", "scratch-registry.txt") }

func TestAProjectsScratchIsMadeAndRegisteredOnce(t *testing.T) {
	home, repo := tmp(t), newRepo(t)
	t.Setenv("HOME", filepath.Dir(repo)) // only a dir under $HOME registers
	want := filepath.Join(repo, ".claude", "scratch")
	for range 2 {
		if dir, err := Make(config.Paths{ClaudeDir: home}, repo); err != nil || dir != want {
			t.Fatalf("Make = %q, %v; want %q", dir, err, want)
		}
	}
	if !fsx.IsDir(want) {
		t.Fatalf("%s not created", want)
	}
	if got := testutil.Read(t, registry(home)); got != want+"\n" {
		t.Errorf("registry = %q, want the project's scratch once", got)
	}
}

// A registry the session can't write, as in a sandbox that keeps Bash out of
// the config dir, still gets the project's scratch dir back.
func TestAnUnwritableRegistryStillGetsTheScratch(t *testing.T) {
	home, repo := tmp(t), newRepo(t)
	t.Setenv("HOME", filepath.Dir(repo)) // so it tries to register
	logs := filepath.Join(home, "logs")
	testutil.Mkdir(t, logs)
	if err := os.Chmod(logs, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(logs, 0o700) })
	dir, err := Make(config.Paths{ClaudeDir: home}, repo)
	if want := filepath.Join(repo, ".claude", "scratch"); err != nil || dir != want {
		t.Fatalf("Make = %q, %v; want %q", dir, err, want)
	}
	if !fsx.IsDir(dir) {
		t.Errorf("%s not created", dir)
	}
}

// A clone can carry a .claude or scratch that links out of the repo, so
// neither holds the kit's files.
func TestAScratchThatLinksElsewhereIsMadeInTheKitHome(t *testing.T) {
	t.Parallel()
	for _, link := range []string{".claude", ".claude/scratch"} {
		home, repo, outside := tmp(t), newRepo(t), tmp(t)
		testutil.Mkdir(t, filepath.Dir(filepath.Join(repo, link)))
		if err := os.Symlink(outside, filepath.Join(repo, link)); err != nil {
			t.Fatal(err)
		}
		dir, err := Make(config.Paths{ClaudeDir: home}, repo)
		if want := filepath.Join(home, "scratch"); err != nil || dir != want || !fsx.IsDir(dir) {
			t.Errorf("%s: Make = %q, %v; want %q, created", link, dir, err, want)
		}
		if made, _ := os.ReadDir(outside); len(made) > 0 {
			t.Errorf("%s: made %s outside the repo", link, made[0].Name())
		}
	}
}

// Only a project's scratch is registered: every scratch-rotate run prunes
// the kit home's already.
func TestTheKitHomesScratchIsMadeUnregistered(t *testing.T) {
	outside := filepath.Join(tmp(t), "plain", "a", "b")
	home := filepath.Join(tmp(t), "claude")
	t.Setenv("HOME", filepath.Dir(home)) // so registering would write
	testutil.Put(t, outside, ".keep", "")
	dir, err := Make(config.Paths{ClaudeDir: home}, outside)
	if want := filepath.Join(home, "scratch"); err != nil || dir != want {
		t.Fatalf("Make = %q, %v; want %q", dir, err, want)
	}
	if !fsx.IsDir(dir) {
		t.Errorf("%s not created", dir)
	}
	if _, err := os.Stat(registry(home)); err == nil {
		t.Error("registered the kit home's scratch")
	}
}
