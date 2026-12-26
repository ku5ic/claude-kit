package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestName(t *testing.T) {
	cases := map[string]string{
		"/Users/someone":           "home",
		"/":                        "root",
		"/src/My Project":          "my-project",
		"/src/.dotfiles":           "dotfiles",
		"/src/--weird__Name!!":     "weird-name",
		"/src/...":                 "unknown",
		"/src/claude-kit":          "claude-kit",
		"/src/Spacelift.Front_end": "spacelift-front-end",
	}
	for root, want := range cases {
		if got := Name(root, "/Users/someone"); got != want {
			t.Errorf("Name(%q) = %q, want %q", root, got, want)
		}
	}
}

func TestReportPath(t *testing.T) {
	dir := t.TempDir()
	if got, want := ReportPath(dir, "review", "feat/login page"), filepath.Join(dir, "review-feat-login-page.md"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := ReportPath(dir, "deps", ""), filepath.Join(dir, "deps.md"); got != want {
		t.Errorf("no slug: got %q, want %q", got, want)
	}
	// A name already taken, even by a dangling link, gets the next free number.
	testutil.Write(t, filepath.Join(dir, "deps.md"), "")
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, "deps-2.md")); err != nil {
		t.Fatal(err)
	}
	if got, want := ReportPath(dir, "deps", ""), filepath.Join(dir, "deps-3.md"); got != want {
		t.Errorf("taken: got %q, want %q", got, want)
	}
}

func TestScratchDirOutsideAProjectIsTheKitHomes(t *testing.T) {
	t.Parallel()
	home := tmp(t)
	dir := ScratchDir(config.Paths{ClaudeDir: home}, filepath.Join(tmp(t), "plain"))
	if want := filepath.Join(home, "scratch"); dir != want {
		t.Errorf("ScratchDir = %q, want %q", dir, want)
	}
}

// PlanDir follows plansDirectory as Claude Code resolves it: the project's
// local settings over its shared ones over the user's, relative to the
// project root, else ~/.claude/plans.
func TestPlanDir(t *testing.T) {
	t.Parallel()
	settings := func(dir, body string) {
		testutil.Write(t, filepath.Join(dir, "settings.json"), body)
	}
	home := tmp(t)
	paths := config.Paths{ClaudeDir: home}
	repo := tmp(t)
	testutil.Git(t, repo, "init", "-q", "-b", "main")
	sub := filepath.Join(repo, "src")
	testutil.Mkdir(t, sub)
	want := func(name, got, want string) {
		if got != want {
			t.Errorf("%s: PlanDir = %q, want %q", name, got, want)
		}
	}

	want("unset, no project plans dir", PlanDir(paths, sub), filepath.Join(home, "plans"))
	testutil.Mkdir(t, filepath.Join(repo, ".claude", "plans"))
	want("unset, project plans dir", PlanDir(paths, sub), filepath.Join(repo, ".claude", "plans"))
	settings(home, `{"plansDirectory": "user-plans"}`)
	want("user settings", PlanDir(paths, sub), filepath.Join(repo, "user-plans"))
	settings(filepath.Join(repo, ".claude"), `{"plansDirectory": "docs/plans"}`)
	want("project over user", PlanDir(paths, sub), filepath.Join(repo, "docs", "plans"))
	testutil.Write(t, filepath.Join(repo, ".claude", "settings.local.json"), `{"plansDirectory": "./my-plans"}`)
	want("local over project", PlanDir(paths, sub), filepath.Join(repo, "my-plans"))
}

func TestRoot(t *testing.T) {
	tests := []struct {
		name string
		// setup lays out a temp dir and returns the cwd and the root it wants.
		setup    func(t *testing.T, dir string) (cwd, root string)
		anchored bool
	}{
		{
			name: "a repo's git toplevel, from a nested subdirectory",
			setup: func(t *testing.T, dir string) (string, string) {
				testutil.Git(t, dir, "init", "-q", "-b", "main")
				testutil.Put(t, dir, "src/app/.keep", "")
				return filepath.Join(dir, "src/app"), dir
			},
			anchored: true,
		},
		{
			// git answers with symlinks resolved, and so must the .git walk:
			// callers drop their own resolving on the strength of this.
			name: "a repo reached through a symlink, as git names it",
			setup: func(t *testing.T, dir string) (string, string) {
				target := filepath.Join(dir, "real")
				testutil.Git(t, dir, "init", "-q", "-b", "main", target)
				testutil.Put(t, target, "src/.keep", "")
				if err := os.Symlink(target, filepath.Join(dir, "link")); err != nil {
					t.Fatal(err)
				}
				cwd := filepath.Join(dir, "link", "src")
				if top := git.Toplevel(cwd); top != target {
					t.Fatalf("git names %q, the test expects %q", top, target)
				}
				return cwd, target
			},
			anchored: true,
		},
		{
			// A link inside one repo into another: git walks the physical
			// path and names the second.
			name: "a symlink partway up into another repo, as git names it",
			setup: func(t *testing.T, dir string) (string, string) {
				outer, other := filepath.Join(dir, "a"), filepath.Join(dir, "b")
				testutil.Git(t, dir, "init", "-q", "-b", "main", outer)
				testutil.Git(t, dir, "init", "-q", "-b", "main", other)
				testutil.Put(t, other, "c/sub/.keep", "")
				if err := os.Symlink(filepath.Join(other, "c"), filepath.Join(outer, "link")); err != nil {
					t.Fatal(err)
				}
				cwd := filepath.Join(outer, "link", "sub")
				if top := git.Toplevel(cwd); top != other {
					t.Fatalf("git names %q, the test expects %q", top, other)
				}
				return cwd, other
			},
			anchored: true,
		},
		{
			// As in a sandbox where the git binary can't run: rev-parse
			// fails, and the .git entry still marks the repo.
			name: "a .git entry git can't read, from a nested subdirectory",
			setup: func(t *testing.T, dir string) (string, string) {
				testutil.Mkdir(t, filepath.Join(dir, ".git"))
				testutil.Put(t, dir, "src/app/.keep", "")
				return filepath.Join(dir, "src/app"), dir
			},
			anchored: true,
		},
		{
			name: "outside a repo, a language manifest two levels up",
			setup: func(t *testing.T, dir string) (string, string) {
				testutil.Put(t, dir, "proj/package.json", "")
				testutil.Put(t, dir, "proj/a/b/.keep", "")
				return filepath.Join(dir, "proj/a/b"), filepath.Join(dir, "proj")
			},
			anchored: true,
		},
		{
			name: "outside a repo, a .csproj one level up",
			setup: func(t *testing.T, dir string) (string, string) {
				testutil.Put(t, dir, "proj/Api.csproj", "")
				testutil.Put(t, dir, "proj/a/.keep", "")
				return filepath.Join(dir, "proj/a"), filepath.Join(dir, "proj")
			},
			anchored: true,
		},
		{
			name: "outside a repo with no manifest, the cwd itself",
			setup: func(t *testing.T, dir string) (string, string) {
				testutil.Put(t, dir, "plain/a/b/.keep", "")
				return filepath.Join(dir, "plain/a/b"), filepath.Join(dir, "plain/a/b")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cwd, want := tt.setup(t, tmp(t))
			if root, anchored := Root(cwd); root != want || anchored != tt.anchored {
				t.Errorf("Root = %q, %v; want %q, %v", root, anchored, want, tt.anchored)
			}
		})
	}
}
