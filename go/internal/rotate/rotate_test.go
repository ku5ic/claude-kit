package rotate

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

const day = 24 * time.Hour

// physicalTemp is a fresh temp dir with symlinks resolved, as git prints
// paths.
func physicalTemp(t *testing.T) string {
	t.Helper()
	return testutil.Physical(t, t.TempDir())
}

// kitHome is a fake Claude config dir under dir: its scratch/ exists,
// nothing else.
func kitHome(t *testing.T, dir string) config.Paths {
	t.Helper()
	paths := config.Paths{ClaudeDir: filepath.Join(dir, ".claude")}
	if err := os.MkdirAll(paths.ScratchHome(), 0o755); err != nil {
		t.Fatal(err)
	}
	return paths
}

// touch creates an empty file at base/rel, last modified age ago.
func touch(t *testing.T, base, rel string, age time.Duration) {
	t.Helper()
	testutil.Put(t, base, rel, "")
	testutil.Age(t, age, filepath.Join(base, rel))
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// rotate runs a 30-day scratch-rotate and fails the test unless it exits 0
// with nothing on stderr; it returns stdout.
func rotate(t *testing.T, paths config.Paths, home string) string {
	t.Helper()
	var stdout, stderr strings.Builder
	if code := Run(paths, home, 30, false, &stdout, &stderr); code != 0 || stderr.Len() > 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	return stdout.String()
}

// wantFiles checks every path, relative to base, is gone or kept.
func wantFiles(t *testing.T, base string, gone, kept []string) {
	t.Helper()
	for _, p := range gone {
		if exists(filepath.Join(base, p)) {
			t.Errorf("%s survived", p)
		}
	}
	for _, p := range kept {
		if !exists(filepath.Join(base, p)) {
			t.Errorf("%s was pruned", p)
		}
	}
}

func wantOutput(t *testing.T, stdout string, has, lacks []string) {
	t.Helper()
	for _, s := range has {
		if !strings.Contains(stdout, s) {
			t.Errorf("stdout lacks %q:\n%s", s, stdout)
		}
	}
	for _, s := range lacks {
		if strings.Contains(stdout, s) {
			t.Errorf("stdout has %q:\n%s", s, stdout)
		}
	}
}

// The home tier: .md artifacts by the retention window, the state caches
// by their own. Paths are relative to the kit home.
func TestRunPrunesTheHomeTierByAge(t *testing.T) {
	tests := []struct {
		name      string
		files     map[string]time.Duration
		dirs      map[string]time.Duration // aged after the files
		noScratch bool
		gone      []string
		kept      []string
		has       []string
		lacks     []string
	}{
		{
			name:  "keeps an .md artifact newer than the retention window",
			files: map[string]time.Duration{"scratch/fresh.md": time.Hour},
			kept:  []string{"scratch/fresh.md"},
			has:   []string{"pruned 0 artifact(s)"},
		},
		{
			name:  "prunes an old file of any extension and the folder it leaves empty",
			files: map[string]time.Duration{"scratch/run/cover.out": 40 * day, "scratch/notes.json": 40 * day},
			dirs:  map[string]time.Duration{"scratch/run": 40 * day},
			gone:  []string{"scratch/run", "scratch/notes.json"},
			kept:  []string{"scratch"},
			has:   []string{"pruned 2 artifact(s)"},
		},
		{
			name:      "no scratch dir: exits 0 without error",
			noScratch: true,
		},
		{
			name: "prunes a file-skills cache older than 1 day and keeps a fresh one",
			files: map[string]time.Duration{
				"cache/file-skills/s1-0123abcd": 2 * day,
				"cache/file-skills/s2-0123abcd": time.Hour,
			},
			gone: []string{"cache/file-skills/s1-0123abcd"},
			kept: []string{"cache/file-skills/s2-0123abcd"},
			has:  []string{"pruned 1 file-skills cache(s) older than 1d"},
		},
		{
			name:  "prunes a plan-active marker older than 1 day",
			files: map[string]time.Duration{"cache/plan-active/s1": 2 * day},
			gone:  []string{"cache/plan-active/s1"},
			has:   []string{"pruned 1 plan-active marker(s) older than 1d"},
		},
		{
			name:  "prunes a statusline git cache older than 1 day",
			files: map[string]time.Duration{"cache/statusline/git-s1": 2 * day},
			gone:  []string{"cache/statusline/git-s1"},
			has:   []string{"pruned 1 statusline cache(s) older than 1d"},
		},
		{
			name: "prunes only the stale skills-loaded markers, keeping fresh ones in the same cache dir",
			files: map[string]time.Duration{
				"cache/skills-loaded/s1-bash-patterns":       2 * day,
				"cache/skills-loaded/s1-typescript-patterns": time.Hour,
			},
			gone: []string{"cache/skills-loaded/s1-bash-patterns"},
			kept: []string{"cache/skills-loaded/s1-typescript-patterns"},
			has:  []string{"pruned 1 skill-loaded marker(s) older than 1d"},
		},
		{
			name: "prunes a base tree whole, by the folder's own age",
			files: map[string]time.Duration{
				"cache/base/aaa/sub/f": 40 * day, "cache/base/aaa.done": 40 * day,
				"cache/base/bbb/sub/f": 40 * day, "cache/base/bbb.done": time.Hour,
			},
			dirs: map[string]time.Duration{"cache/base/aaa": 40 * day},
			gone: []string{"cache/base/aaa", "cache/base/aaa.done"},
			kept: []string{"cache/base/bbb/sub/f", "cache/base/bbb.done"},
			has:  []string{"pruned 2 git base tree(s) and check output(s) older than 7d"},
		},
		{
			name:  "never prunes a gate mark, and says nothing of it",
			files: map[string]time.Duration{"cache/marks/x.json": 400 * day},
			kept:  []string{"cache/marks/x.json"},
			lacks: []string{"cache/marks"},
		},
		{
			name:  "no skills-loaded cache dir: skips that line",
			lacks: []string{"skill-loaded marker"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			paths := kitHome(t, t.TempDir())
			if tt.noScratch {
				if err := os.Remove(paths.ScratchHome()); err != nil {
					t.Fatal(err)
				}
			}
			for rel, age := range tt.files {
				touch(t, paths.ClaudeDir, rel, age)
			}
			for rel, age := range tt.dirs {
				testutil.Age(t, age, filepath.Join(paths.ClaudeDir, rel))
			}
			wantOutput(t, rotate(t, paths, ""), tt.has, tt.lacks)
			wantFiles(t, paths.ClaudeDir, tt.gone, tt.kept)
		})
	}
}

// The registry guard checks a project dir is under $HOME, so the project
// tier's tests set HOME and can't run in parallel. Their paths are
// relative to that fake HOME.

func TestRunPrunesRegisteredProjectDirs(t *testing.T) {
	tests := []struct {
		name         string
		files        map[string]time.Duration
		registry     []string
		gone         []string
		kept         []string
		has          []string // $HOME stands for the fake home
		wantRegistry []string
	}{
		{
			name:         "prunes an old file in a registered project scratch dir",
			files:        map[string]time.Duration{"proj/scratch/poc.py": 40 * day},
			registry:     []string{"proj/scratch"},
			gone:         []string{"proj/scratch/poc.py"},
			has:          []string{"pruned 1 artifact(s) older than 30d from $HOME/proj/scratch"},
			wantRegistry: []string{"proj/scratch"},
		},
		{
			name:         "keeps a fresh file in a registered project scratch dir",
			files:        map[string]time.Duration{"proj/scratch/poc.py": time.Hour},
			registry:     []string{"proj/scratch"},
			kept:         []string{"proj/scratch/poc.py"},
			has:          []string{"pruned 0 artifact(s) older than 30d from $HOME/proj/scratch"},
			wantRegistry: []string{"proj/scratch"},
		},
		{
			name:     "drops a registry entry whose project scratch dir no longer exists",
			registry: []string{"gone/scratch"},
			has:      []string{"dropping stale registry entry $HOME/gone/scratch"},
		},
		{
			name: "prunes multiple registered project dirs and keeps existing entries",
			files: map[string]time.Duration{
				"proj-a/scratch/old.py":   40 * day,
				"proj-b/scratch/fresh.py": time.Hour,
			},
			registry:     []string{"proj-a/scratch", "proj-b/scratch"},
			gone:         []string{"proj-a/scratch/old.py"},
			kept:         []string{"proj-b/scratch/fresh.py"},
			wantRegistry: []string{"proj-a/scratch", "proj-b/scratch"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := physicalTemp(t)
			t.Setenv("HOME", home)
			paths := kitHome(t, home)
			for rel, age := range tt.files {
				touch(t, home, rel, age)
			}
			abs := func(rels []string) string {
				var lines strings.Builder
				for _, rel := range rels {
					lines.WriteString(filepath.Join(home, rel) + "\n")
				}
				return lines.String()
			}
			testutil.Put(t, paths.LogDir(), "scratch-registry.txt", abs(tt.registry))

			stdout := rotate(t, paths, home)
			wantOutput(t, strings.ReplaceAll(stdout, home, "$HOME"), tt.has, nil)
			wantFiles(t, home, tt.gone, tt.kept)
			if got, want := testutil.Read(t, paths.ScratchRegistry()), abs(tt.wantRegistry); got != want {
				t.Errorf("registry %q, want %q", got, want)
			}
		})
	}
}

// A review worktree goes once nothing in it changed for a day, whatever
// the run's window, through git worktree remove; one with a file changed
// since stays, however old the worktree.
func TestRunRemovesAReviewWorktreeUnchangedForADay(t *testing.T) {
	tests := map[string]struct {
		age     time.Duration // of every entry
		changed time.Duration // of notes.md, when set
		gone    bool
	}{
		"unchanged for 30 hours":                      {age: 30 * time.Hour, gone: true},
		"made 3 days ago, a file changed an hour ago": {age: 3 * day, changed: time.Hour},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			home := physicalTemp(t)
			t.Setenv("HOME", home)
			paths := kitHome(t, home)
			repo := filepath.Join(home, "proj")
			testutil.Git(t, home, "init", "-q", "-b", "main", repo)
			testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
			scratch := filepath.Join(repo, ".claude/scratch")
			testutil.Put(t, paths.LogDir(), "scratch-registry.txt", scratch+"\n")
			wt := filepath.Join(scratch, "review-pr-7")
			testutil.Git(t, repo, "worktree", "add", "-q", "--detach", wt)
			testutil.Put(t, wt, "notes.md", "")
			_ = filepath.WalkDir(wt, func(path string, _ fs.DirEntry, _ error) error {
				testutil.Age(t, tt.age, path)
				return nil
			})
			if tt.changed > 0 {
				testutil.Age(t, tt.changed, filepath.Join(wt, "notes.md"))
			}

			stdout := rotate(t, paths, home)
			if tt.gone {
				// Its own line with its own window; the 30-day count is files.
				wantOutput(t, stdout, []string{"deleted checkout older than 1d " + wt, "pruned 0 artifact(s) older than 30d"}, nil)
			}
			log, _ := os.ReadFile(rotateLog(paths))
			if got := exists(wt); got == tt.gone {
				t.Fatalf("worktree exists %v, want %v", got, !tt.gone)
			}
			if logged := strings.Contains(string(log), "deleted "+wt+"\n"); logged != tt.gone {
				t.Errorf("rotate log lists %s: %v, want %v:\n%s", wt, logged, tt.gone, log)
			}
			out, err := git.Output(repo, "worktree", "list")
			if listed := strings.Contains(out, wt); err != nil || listed == tt.gone {
				t.Errorf("git worktree list (%v) has %s: %v, want %v:\n%s", err, wt, listed, !tt.gone, out)
			}
		})
	}
}

// A worktree that can't be removed is reported on stderr, not as progress.
func TestRunReportsAWorktreeItCantRemoveOnStderr(t *testing.T) {
	home := physicalTemp(t)
	t.Setenv("HOME", home)
	paths := kitHome(t, home)
	repo := filepath.Join(home, "proj")
	testutil.Git(t, home, "init", "-q", "-b", "main", repo)
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	scratch := filepath.Join(repo, ".claude/scratch")
	testutil.Put(t, paths.LogDir(), "scratch-registry.txt", scratch+"\n")
	wt := filepath.Join(scratch, "review-pr-7")
	testutil.Git(t, repo, "worktree", "add", "-q", "--detach", wt)
	// git and RemoveAll both fail in a read-only scratch dir.
	if err := os.Chmod(scratch, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(scratch, 0o755) })

	var stdout, stderr strings.Builder
	Run(paths, home, 0, false, &stdout, &stderr)
	if want := "can't remove worktree " + wt; !strings.Contains(stderr.String(), want) || strings.Contains(stdout.String(), want) {
		t.Errorf("want %q on stderr only; stdout:\n%s\nstderr:\n%s", want, stdout.String(), stderr.String())
	}
}

// Zero days empties every scratch dir: fresh files, their folders, and a
// review worktree an hour old, never the scratch dirs or a cache.
func TestRunWithZeroDaysEmptiesEveryScratch(t *testing.T) {
	home := physicalTemp(t)
	t.Setenv("HOME", home)
	paths := kitHome(t, home)
	repo := filepath.Join(home, "proj")
	testutil.Git(t, home, "init", "-q", "-b", "main", repo)
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	scratch := filepath.Join(repo, ".claude/scratch")
	testutil.Put(t, paths.LogDir(), "scratch-registry.txt", scratch+"\n")
	wt := filepath.Join(scratch, "review-pr-7")
	testutil.Git(t, repo, "worktree", "add", "-q", "--detach", wt)
	testutil.Age(t, time.Hour, filepath.Join(wt, ".git"))
	touch(t, scratch, "poc/run.py", time.Minute)
	touch(t, paths.ScratchHome(), "cover.out", time.Minute)
	touch(t, paths.ClaudeDir, "cache/plan-active/s1", time.Minute)

	var stdout, stderr strings.Builder
	if code := Run(paths, home, 0, false, &stdout, &stderr); code != 0 || stderr.Len() > 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	wantFiles(t, home, []string{"proj/.claude/scratch/poc", "proj/.claude/scratch/review-pr-7", ".claude/scratch/cover.out"},
		[]string{"proj/.claude/scratch", ".claude/scratch", ".claude/cache/plan-active/s1"})
}

// A project scratch dir loses the folders the run left empty, deepest
// first, when they're past the window by their mtime before the run, and a
// nested repo whose newest entry is past it, whole: never the scratch dir
// itself, a fresh folder, or a fresh repo.
func TestRunRemovesEmptyProjectFolders(t *testing.T) {
	tests := []struct {
		name   string
		files  map[string]time.Duration // under the scratch dir
		dirs   map[string]time.Duration // aged after the files
		dryRun bool
		gone   []string
		kept   []string
		logged []string // rotate log lines, the scratch dir as $S
	}{
		{name: "nested empty folders go bottom-up, and the scratch dir stays",
			dirs: map[string]time.Duration{"a": 40 * day, "a/b": 40 * day, "a/b/c": 40 * day},
			gone: []string{"a"}, kept: []string{"."},
			logged: []string{"deleted $S/a/b/c\n", "deleted $S/a/b\n", "deleted $S/a\n"}},
		{name: "a folder whose only file this run prunes goes in the same run",
			files: map[string]time.Duration{"d/old.py": 40 * day},
			dirs:  map[string]time.Duration{"d": 40 * day},
			gone:  []string{"d"}},
		{name: "a dry run removes nothing and logs what it would",
			files:  map[string]time.Duration{"d/old.py": 40 * day},
			dirs:   map[string]time.Duration{"d": 40 * day},
			dryRun: true,
			kept:   []string{"d/old.py"},
			logged: []string{"would-delete $S/d/old.py\n", "would-delete $S/d\n"}},
		{name: "a folder holding a fresh file stays",
			files: map[string]time.Duration{"e/new.py": time.Hour},
			dirs:  map[string]time.Duration{"e": 40 * day},
			kept:  []string{"e/new.py"}},
		{name: "a fresh empty folder stays",
			dirs: map[string]time.Duration{"f": time.Hour},
			kept: []string{"f"}},
		{name: "a nested repo past the window goes whole, and its folder with it",
			files: map[string]time.Duration{"g/repo/.git/HEAD": 40 * day, "g/repo/main.go": 40 * day},
			dirs:  map[string]time.Duration{"g": 40 * day, "g/repo": 40 * day, "g/repo/.git": 40 * day},
			gone:  []string{"g"}, logged: []string{"deleted $S/g/repo\n", "deleted $S/g\n"}},
		{name: "a nested repo with one fresh file stays whole",
			files: map[string]time.Duration{"h/.git/HEAD": 40 * day, "h/old.go": 40 * day, "h/new.go": time.Hour},
			dirs:  map[string]time.Duration{"h": 40 * day, "h/.git": 40 * day},
			kept:  []string{"h/.git/HEAD", "h/old.go", "h/new.go"}},
		{name: "a .git file no git can read goes anyway: scratch is throwaway",
			files: map[string]time.Duration{"w/.git": 40 * day},
			dirs:  map[string]time.Duration{"w": 40 * day},
			gone:  []string{"w"}, logged: []string{"deleted $S/w\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := physicalTemp(t)
			t.Setenv("HOME", home)
			paths := kitHome(t, home)
			scratch := filepath.Join(home, "proj", "scratch")
			testutil.Mkdir(t, scratch)
			for rel := range tt.dirs {
				testutil.Mkdir(t, filepath.Join(scratch, rel))
			}
			for rel, age := range tt.files {
				touch(t, scratch, rel, age)
			}
			for rel, age := range tt.dirs {
				testutil.Age(t, age, filepath.Join(scratch, rel))
			}
			testutil.Put(t, paths.LogDir(), "scratch-registry.txt", scratch+"\n")

			var stdout, stderr strings.Builder
			if code := Run(paths, home, 30, tt.dryRun, &stdout, &stderr); code != 0 || stderr.Len() > 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			wantFiles(t, scratch, tt.gone, tt.kept)
			data, _ := os.ReadFile(filepath.Join(paths.LogDir(), "scratch-rotate.log"))
			testutil.Has(t, strings.ReplaceAll(string(data), scratch, "$S"), tt.logged...)
		})
	}
}

// A symlink is pruned like a file, by its own mtime, and its target stays.
func TestRunRemovesASymlinkNotItsTarget(t *testing.T) {
	home := physicalTemp(t)
	t.Setenv("HOME", home)
	paths := kitHome(t, home)
	scratch := filepath.Join(home, "proj", "scratch")
	testutil.Mkdir(t, filepath.Join(scratch, "s"))
	target := filepath.Join(home, "target.txt")
	testutil.Put(t, home, "target.txt", "keep")
	if err := os.Symlink(target, filepath.Join(scratch, "s", "link")); err != nil {
		t.Fatal(err)
	}
	testutil.Put(t, paths.LogDir(), "scratch-registry.txt", scratch+"\n")
	var stdout, stderr strings.Builder
	if code := Run(paths, home, 0, false, &stdout, &stderr); code != 0 || stderr.Len() > 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	wantFiles(t, scratch, []string{"s"}, nil)
	if !exists(target) {
		t.Error("the symlink's target was deleted")
	}
}

func TestDailyRunsOnceADay(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	touch(t, paths.ScratchHome(), "old.md", 40*day)
	now := time.Now()
	Daily(paths, dir, 14, now)
	if exists(filepath.Join(paths.ScratchHome(), "old.md")) {
		t.Fatal("the first run of the day didn't prune")
	}
	touch(t, paths.ScratchHome(), "old.md", 40*day)
	Daily(paths, dir, 14, now.Add(time.Hour))
	if !exists(filepath.Join(paths.ScratchHome(), "old.md")) {
		t.Error("a second run within a day pruned")
	}
	Daily(paths, dir, 14, now.Add(25*time.Hour))
	if exists(filepath.Join(paths.ScratchHome(), "old.md")) {
		t.Error("a run a day later didn't prune")
	}
}

func TestTheRotateLogStopsGrowing(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	testutil.Write(t, rotateLog(paths), strings.Repeat("2026-01-01T00:00:00Z deleted /an/old/path\n", 2*logLines))
	touch(t, paths.ScratchHome(), "old.md", 40*day)
	rotate(t, paths, dir)
	log := testutil.Read(t, rotateLog(paths))
	if n := strings.Count(log, "\n"); n != logLines || !strings.HasSuffix(log, "old.md\n") {
		t.Errorf("%d lines, want the newest %d", n, logLines)
	}
}

func TestCleanRemovesOnlyTheKitsOwnState(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	kit := []string{
		paths.LogFile("guards"), paths.LogFile("claims"), paths.LogFile("skills"), paths.ScratchRegistry(), paths.ScratchRegistry() + ".lock",
		rotateLog(paths), filepath.Join(paths.CacheDir(), "stack", "x"), filepath.Join(paths.CacheDir(), "base", "abc", "f"), filepath.Join(paths.CacheDir(), cache.Marks, "x"),
		filepath.Join(paths.CacheDir(), "config.gob"), filepath.Join(paths.ScratchHome(), "report.md"),
	}
	others := []string{filepath.Join(paths.CacheDir(), "changelog.md"), filepath.Join(paths.LogDir(), "other.log"), filepath.Join(paths.PlansHome(), "p.md")}
	for _, p := range append(slices.Clone(kit), others...) {
		testutil.Write(t, p, "x")
	}
	var out strings.Builder
	if code := Clean(paths, false, &out); code != 0 {
		t.Fatalf("dry run exit %d", code)
	}
	for _, p := range kit {
		if !exists(p) {
			t.Errorf("the dry run removed %s", p)
		}
	}
	if !strings.Contains(out.String(), "would remove") || !strings.Contains(out.String(), "--yes") {
		t.Errorf("dry run output:\n%s", out.String())
	}
	if code := Clean(paths, true, &out); code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, p := range kit {
		if exists(p) {
			t.Errorf("%s survived", p)
		}
	}
	for _, p := range others {
		if !exists(p) {
			t.Errorf("%s isn't the kit's, and went", p)
		}
	}
}

func TestCleanSaysWhatItLeaves(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	var out strings.Builder
	Clean(paths, true, io.Discard)
	Clean(paths, true, &out)
	if !strings.Contains(out.String(), "nothing to remove") {
		t.Errorf("an already-clean home printed:\n%q", out.String())
	}
	project := filepath.Join(dir, "proj", ".claude", "scratch")
	testutil.Mkdir(t, project)
	testutil.Write(t, paths.ScratchRegistry(), project+"\n")
	out.Reset()
	Clean(paths, true, &out)
	if !strings.Contains(out.String(), "delete it yourself: "+project) {
		t.Errorf("--yes forgets the project scratch without saying so:\n%s", out.String())
	}
}

func TestDailyRunsWhenTheStampIsInTheFuture(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	touch(t, paths.ScratchHome(), "old.md", 40*day)
	now := time.Now()
	testutil.Write(t, dailyStamp(paths), now.Add(30*24*time.Hour).UTC().Format(time.RFC3339)+"\n")
	Daily(paths, dir, 14, now)
	if exists(filepath.Join(paths.ScratchHome(), "old.md")) {
		t.Error("a stamp ahead of the clock held off the prune")
	}
}

func TestCleanListsOnlyProjectFoldersThatExist(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	here, gone := filepath.Join(dir, "a", ".claude", "scratch"), filepath.Join(dir, "b", ".claude", "scratch")
	testutil.Mkdir(t, here)
	testutil.Write(t, paths.ScratchRegistry(), here+"\n"+gone+"\n")
	var out strings.Builder
	Clean(paths, false, &out)
	if !strings.Contains(out.String(), here) || strings.Contains(out.String(), gone) {
		t.Errorf("project folders listed:\n%s", out.String())
	}
}

func TestRegistryKeepsAProjectRegisteredDuringTheWalk(t *testing.T) {
	t.Parallel()
	got := withAddedSince([]string{"/a", "/b"}, []string{"/a", "/b", "/c"}, []string{"/a"})
	if !slices.Equal(got, []string{"/a", "/c"}) {
		t.Errorf("got %v, want [/a /c]", got)
	}
}

// holdRegistryLock takes the registry's lock as another writer would, and
// a context that gives up on it quickly.
func holdRegistryLock(t *testing.T, paths config.Paths) context.Context {
	t.Helper()
	unlock, err := cache.Lock(t.Context(), paths.ScratchRegistry()+".lock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	t.Cleanup(cancel)
	return ctx
}

// A scratch dir outside $HOME is one rotate refuses on every run, so it's
// never registered.
func TestRegisterSkipsAScratchDirOutsideHome(t *testing.T) {
	home := physicalTemp(t)
	t.Setenv("HOME", home)
	paths := kitHome(t, home)
	inside := filepath.Join(home, "p", ".claude", "scratch")
	for _, dir := range []string{filepath.Join(physicalTemp(t), ".claude", "scratch"), inside} {
		testutil.Mkdir(t, dir)
		if err := Register(t.Context(), paths, dir); err != nil {
			t.Fatal(err)
		}
	}
	if got := testutil.Read(t, paths.ScratchRegistry()); got != inside+"\n" {
		t.Errorf("registry = %q, want only %q", got, inside)
	}
}

// A link partway down that leads out of $HOME makes a dir rotate refuses on
// every run, so it's never registered either.
func TestRegisterSkipsAScratchDirThatLinksOutOfHome(t *testing.T) {
	home := physicalTemp(t)
	t.Setenv("HOME", home)
	paths := kitHome(t, home)
	outside := filepath.Join(physicalTemp(t), ".claude")
	testutil.Mkdir(t, filepath.Join(outside, "scratch"))
	testutil.Mkdir(t, filepath.Join(home, "p"))
	if err := os.Symlink(outside, filepath.Join(home, "p", ".claude")); err != nil {
		t.Fatal(err)
	}
	if err := Register(t.Context(), paths, filepath.Join(home, "p", ".claude", "scratch")); err != nil {
		t.Fatal(err)
	}
	if exists(paths.ScratchRegistry()) {
		t.Errorf("registry = %q, want none", testutil.Read(t, paths.ScratchRegistry()))
	}
}

func TestRegisterLeavesTheRegistryAloneWhileAnotherWriterHoldsIt(t *testing.T) {
	home := physicalTemp(t)
	t.Setenv("HOME", home)
	paths := kitHome(t, home)
	ctx := holdRegistryLock(t, paths)
	scratch := filepath.Join(home, "p", ".claude", "scratch")
	testutil.Mkdir(t, scratch)
	if err := Register(ctx, paths, scratch); err == nil {
		t.Error("Register reported success while another writer held the registry")
	}
	if exists(paths.ScratchRegistry()) {
		t.Error("Register wrote the registry under another writer's lock")
	}
}

func TestRegistryRewriteLeavesTheRegistryAloneWhileAnotherWriterHoldsIt(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	gone := filepath.Join(dir, "gone", ".claude", "scratch")
	testutil.Write(t, paths.ScratchRegistry(), gone+"\n")
	ctx := holdRegistryLock(t, paths)
	var stdout, stderr strings.Builder
	newRotator(paths, false, &stdout, &stderr).registry(ctx, paths.ScratchRegistry(), dir, 14)
	if got := testutil.Read(t, paths.ScratchRegistry()); got != gone+"\n" {
		t.Errorf("rewrote the registry under another writer's lock: %q", got)
	}
	// Nothing was dropped, so nothing says so, and stderr names why.
	if strings.Contains(stdout.String(), "dropping") || !strings.Contains(stderr.String(), paths.ScratchRegistry()) {
		t.Errorf("want no drop line and the registry on stderr; stdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
}

// A checkout RemoveAll can't remove is named on stderr, as a worktree is.
func TestRemoveCheckoutReportsWhatItCantRemove(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	paths := kitHome(t, dir)
	checkout := filepath.Join(dir, "scratch", "repo")
	testutil.Mkdir(t, filepath.Join(checkout, ".git"))
	testutil.Write(t, filepath.Join(checkout, "f"), "x")
	testutil.Age(t, 48*time.Hour, checkout, filepath.Join(checkout, "f"), filepath.Join(checkout, ".git"))
	if err := os.Chmod(checkout, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(checkout, 0o755) })
	var stderr strings.Builder
	if newRotator(paths, false, io.Discard, &stderr).removeCheckout(checkout, 1) {
		t.Error("removeCheckout reported a checkout it couldn't remove as gone")
	}
	if !strings.Contains(stderr.String(), "can't remove checkout "+checkout) {
		t.Errorf("stderr doesn't name the checkout:\n%s", stderr.String())
	}
}

// A registry line under home through a link that leads out of it is
// refused; home itself behind a link isn't.
func TestValidScratchDirResolvesLinks(t *testing.T) {
	t.Parallel()
	dir := physicalTemp(t)
	home, outside := filepath.Join(dir, "home"), filepath.Join(dir, "outside")
	testutil.Mkdir(t, filepath.Join(home, "proj", "scratch"))
	testutil.Mkdir(t, filepath.Join(outside, "scratch"))
	if err := os.Symlink(outside, filepath.Join(home, "out")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(home, filepath.Join(dir, "homelink")); err != nil {
		t.Fatal(err)
	}
	if validScratchDir(filepath.Join(home, "out", "scratch"), home) {
		t.Error("a scratch dir reached through a link out of home passed")
	}
	if link := filepath.Join(dir, "homelink"); !validScratchDir(filepath.Join(link, "proj", "scratch"), link) {
		t.Error("a scratch dir under a linked home was refused")
	}
	if !validScratchDir(filepath.Join(home, "proj", "scratch"), filepath.Join(dir, "homelink")) {
		t.Error("a physical scratch dir under a linked home was refused")
	}
}

// A clone can carry a .claude or scratch that links elsewhere under home,
// where the prune would delete the user's own files.
func TestRunLeavesAScratchDirThatLinksOutOfItsRepo(t *testing.T) {
	t.Parallel()
	for name, link := range map[string]struct{ from, to, holds, line string }{
		".claude":                         {".claude", "../..", "scratch/outside.txt", ".claude/scratch"},
		"scratch":                         {".claude/scratch", "../../../stuff", "stuff/outside.txt", ".claude/scratch"},
		"scratch, named with a slash":     {".claude/scratch", "../../../stuff", "stuff/outside.txt", ".claude/scratch/"},
		".claude, named with a slash":     {".claude", "../..", "scratch/outside.txt", ".claude/scratch/"},
		".claude, named with two slashes": {".claude", "../..", "scratch/outside.txt", ".claude//scratch"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			home := physicalTemp(t)
			paths := kitHome(t, home)
			touch(t, home, link.holds, 40*day)
			repo := filepath.Join(home, "src", "clone")
			testutil.Mkdir(t, filepath.Dir(filepath.Join(repo, link.from)))
			if err := os.Symlink(link.to, filepath.Join(repo, link.from)); err != nil {
				t.Fatal(err)
			}
			testutil.Write(t, paths.ScratchRegistry(), repo+"/"+link.line+"\n")
			Run(paths, home, 30, false, io.Discard, io.Discard)
			if !exists(filepath.Join(home, link.holds)) {
				t.Errorf("deleted %s through the link", link.holds)
			}
		})
	}
}

func TestRunDropsAStaleRegistryPathWithASpace(t *testing.T) {
	t.Parallel()
	home := physicalTemp(t)
	paths := kitHome(t, home)
	testutil.Write(t, paths.ScratchRegistry(), filepath.Join(home, "my app", ".claude", "scratch")+"\n")
	rotate(t, paths, home)
	if got := testutil.Read(t, paths.ScratchRegistry()); got != "" {
		t.Errorf("registry = %q, want it empty", got)
	}
}

// project.Root returns a physical path, so a home behind a link still
// registers its projects' scratch dirs.
func TestRegisterTakesAPhysicalDirUnderALinkedHome(t *testing.T) {
	dir := physicalTemp(t)
	home := filepath.Join(dir, "home")
	testutil.Mkdir(t, home)
	link := filepath.Join(dir, "homelink")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", link)
	paths := kitHome(t, home)
	scratch := filepath.Join(home, "p", ".claude", "scratch")
	testutil.Mkdir(t, scratch)
	if err := Register(t.Context(), paths, scratch); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Read(t, paths.ScratchRegistry()); got != scratch+"\n" {
		t.Errorf("registry = %q, want %q", got, scratch)
	}
}
