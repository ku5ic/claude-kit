package git_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// The system's git config can set up Git LFS, which would run in place of a
// test's own filter.
func TestMain(m *testing.M) {
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	os.Exit(m.Run())
}

// repo is a git repo on main with one commit holding a.txt, then on a
// feature branch.
func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	testutil.Put(t, dir, "a.txt", "one\n")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "a.txt"},
		{"-c", "user.email=t@t", "-c", "user.name=t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "init"},
		{"checkout", "-q", "-b", "feature"},
	} {
		testutil.Git(t, dir, args...)
	}
	return dir
}

// A status with stale stat info would rewrite the index under index.lock,
// racing the user's own git add or commit.
func TestStatusLeavesTheIndexAlone(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "a.txt"), old, old); err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(dir, ".git", "index")
	before, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := git.Output(dir, "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Error("git status rewrote .git/index")
	}
}

// core.fsmonitor in a repo's own config names a program git runs to list
// changed files, so reading an untrusted repo would run its code.
func TestCommandNeverRunsARepoFSMonitor(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	ran := filepath.Join(t.TempDir(), "ran")
	testutil.Git(t, dir, "config", "core.fsmonitor", "touch '"+ran+"'; false")
	for _, args := range [][]string{
		{"ls-files", "--cached", "--others", "--exclude-standard"},
		{"status", "--porcelain"},
		{"diff", "HEAD"},
		{"diff-files"},
	} {
		if _, err := git.Output(dir, args...); err != nil {
			t.Errorf("git %v: %v", args, err)
		}
		if err := os.Remove(ran); err == nil {
			t.Errorf("git %v ran the repo's core.fsmonitor", args)
		}
	}
}

// A partial clone's repo names the program that fetches a missing object.
func TestReadOnlyFetchesNoMissingObject(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	testutil.DropBlob(t, dir, "HEAD:a.txt")
	ran := testutil.Promisor(t, dir)
	cmd, err := git.ReadOnly(dir, "show", "HEAD:a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err == nil {
		t.Error("git showed a blob the repo lacks")
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("git ran the repo's remote.origin.uploadpack")
	}
}

// A diff of the working tree runs more than one between commits: filters, a
// submodule's own programs, and the hooks an index refresh fires.
func TestChangedFilesAndLinesRunNoProgramTheRepoNames(t *testing.T) {
	for name, read := range map[string]func(dir string) bool{
		"ChangedSince": func(dir string) bool {
			since, ok := git.ChangedSince(dir)
			return ok && since.Files[filepath.Join(dir, "a.txt")]
		},
		"LinesChanged": func(dir string) bool {
			file := filepath.Join(dir, "a.txt")
			return git.LinesChanged(dir, "HEAD", []string{file, filepath.Join(dir, "b.txt")})[file][1]
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir, ran := testutil.HostileRepo(t)
			if !read(dir) {
				t.Error("a.txt's change is missing")
			}
			if got := ran(); got != "" {
				t.Errorf("ran %s", got)
			}
		})
	}
}

// Finding the renames would read the missing blob.
func TestChangedSinceAnswersInAPartialClone(t *testing.T) {
	t.Parallel()
	dir, ran := testutil.PartialClone(t)
	since, ok := git.ChangedSince(dir)
	if !ok || len(since.Files) != 1 || !since.Files[filepath.Join(dir, "new.txt")] {
		t.Errorf("ok %v, files %v", ok, since.Files)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("git ran the repo's remote.origin.uploadpack")
	}
}

// git-crypt keeps its filter in the repo's own config. With the filter off,
// git compares the encrypted blob with the plain file.
func TestLinesChangedCountsEveryLineOfAFileItsFilterEncrypts(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	testutil.Git(t, dir, "config", "filter.crypt.clean", `printf '\0'; tr a-z n-za-m`)
	testutil.Put(t, dir, ".gitattributes", "*.go filter=crypt\n")
	testutil.Put(t, dir, "a.go", "one\ntwo\n")
	testutil.Git(t, dir, "add", "-A")
	testutil.GitID(t, dir, "commit", "-q", "-m", "a")
	testutil.Put(t, dir, "a.go", "one\nthree\n")
	file := filepath.Join(dir, "a.go")
	if !git.LinesChanged(dir, "HEAD", []string{file}).Touches(file, 2) {
		t.Error("a finding on the changed line reads as untouched")
	}
}

// Git LFS usually sits in the user's own config, and blame of a file it
// holds compares the wrong text without it.
func TestReadOnlyKeepsTheUsersOwnFilterAndConfig(t *testing.T) {
	global := filepath.Join(t.TempDir(), "gitconfig")
	testutil.Write(t, global, "[filter \"up\"]\n\tclean = tr a-z A-Z\n[user]\n\tname = t\n\temail = t@t\n")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "log.date")
	t.Setenv("GIT_CONFIG_VALUE_0", "format:day %d")
	dir := repo(t)
	testutil.Put(t, dir, ".gitattributes", "*.txt filter=up\n")
	testutil.Put(t, dir, "a.txt", "one\n")
	testutil.Git(t, dir, "add", "-A")
	testutil.Git(t, dir, "commit", "-q", "-m", "a")
	testutil.Put(t, dir, "a.txt", "one\ntwo\n")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"blame", "-s", "a.txt"}, "2) TWO"},
		{[]string{"log", "-1", "--format=%ad"}, "day "},
	} {
		cmd, err := git.ReadOnly(dir, c.args...)
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		testutil.Has(t, string(out), c.want)
	}
}

// Git LFS's own filter runs each program an lfs.extension.<name>.clean
// names, a repo's own config included.
func TestReadOnlyRunsNoLFSExtensionTheRepoNames(t *testing.T) {
	bin := t.TempDir()
	lfs, ran := filepath.Join(bin, "lfs"), filepath.Join(bin, "ran")
	testutil.Stub(t, lfs, "touch '"+ran+"'; cat")
	global := filepath.Join(bin, "gitconfig")
	testutil.Write(t, global, "[filter \"lfs\"]\n\tclean = "+lfs+"\n\trequired = true\n")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	dir := repo(t)
	testutil.Put(t, dir, ".gitattributes", "*.txt filter=lfs\n")
	testutil.Put(t, dir, "a.txt", "two\n")
	blame := func() bool {
		t.Helper()
		cmd, err := git.ReadOnly(dir, "blame", "a.txt")
		if err != nil {
			t.Fatal(err)
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return os.Remove(ran) == nil
	}
	if !blame() {
		t.Error("the user's own Git LFS filter was turned off")
	}
	testutil.Git(t, dir, "config", "lfs.extension.x.clean", "x")
	if blame() {
		t.Error("the Git LFS filter ran with an extension the repo names")
	}
}

// stacked is a clone whose child branch is one commit past parent, and
// parent one past main, all pushed, with child checked out and tracking its
// own push target.
func stacked(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	origin, work := filepath.Join(tmp, "origin.git"), filepath.Join(tmp, "work")
	testutil.Git(t, repo(t), "clone", "-q", "--bare", ".", origin)
	testutil.Git(t, origin, "symbolic-ref", "HEAD", "refs/heads/main")
	testutil.Git(t, tmp, "clone", "-q", origin, work)
	for _, branch := range []string{"feat/parent", "feat/child"} {
		testutil.Git(t, work, "checkout", "-q", "-b", branch)
		testutil.GitID(t, work, "commit", "-q", "--allow-empty", "-m", branch)
		testutil.Git(t, work, "push", "-q", "-u", "origin", branch)
	}
	return work
}

// A stacked branch's base is the parent gh's own gh-merge-base setting
// names: a pushed child's upstream is only its push target, and origin/HEAD
// would count the parent's commits as its own.
func TestBaseOfAStackedBranch(t *testing.T) {
	t.Parallel()
	key := func(t *testing.T, dir, branch, value string) {
		testutil.Git(t, dir, "config", "branch."+branch+".gh-merge-base", value)
	}
	for _, c := range []struct {
		name, explicit, want string
		arrange              func(t *testing.T, dir string)
	}{
		{"with no key, origin/HEAD", "", "origin/main", nil},
		{"the parent the key names", "", "feat/parent", func(t *testing.T, dir string) { key(t, dir, "feat/child", "feat/parent") }},
		{"the key beats an upstream", "", "feat/parent", func(t *testing.T, dir string) {
			key(t, dir, "feat/child", "feat/parent")
			testutil.Git(t, dir, "branch", "-q", "--set-upstream-to=origin/main")
		}},
		{"a parent only on origin", "", "origin/feat/parent", func(t *testing.T, dir string) {
			key(t, dir, "feat/child", "feat/parent")
			testutil.Git(t, dir, "branch", "-q", "-D", "feat/parent")
		}},
		{"a key naming no branch", "", "origin/main", func(t *testing.T, dir string) { key(t, dir, "feat/child", "gone") }},
		{"a key naming a tag", "", "origin/main", func(t *testing.T, dir string) {
			testutil.Git(t, dir, "tag", "v1", "feat/parent")
			key(t, dir, "feat/child", "v1")
		}},
		{"a key naming the branch itself", "", "origin/main", func(t *testing.T, dir string) { key(t, dir, "feat/child", "feat/child") }},
		{"another branch's key", "", "origin/main", func(t *testing.T, dir string) { key(t, dir, "feat/parent", "feat/child") }},
		{"a detached HEAD", "", "origin/main", func(t *testing.T, dir string) {
			key(t, dir, "feat/child", "feat/parent")
			key(t, dir, "HEAD", "feat/parent")
			testutil.Git(t, dir, "checkout", "-q", "--detach")
		}},
		{"an explicit base wins", "main", "main", func(t *testing.T, dir string) { key(t, dir, "feat/child", "feat/parent") }},
		{"a parent named like a flag", "", "origin/main", func(t *testing.T, dir string) {
			testutil.Git(t, dir, "update-ref", "refs/heads/--output=x", "HEAD")
			key(t, dir, "feat/child", "--output=x")
		}},
		{"a parent squash-merged, the child rebased onto main", "", "origin/main", func(t *testing.T, dir string) {
			key(t, dir, "feat/child", "feat/parent")
			testutil.Git(t, dir, "checkout", "-q", "main")
			testutil.GitID(t, dir, "commit", "-q", "--allow-empty", "-m", "squash of feat/parent")
			testutil.Git(t, dir, "push", "-q", "origin", "main")
			testutil.Git(t, dir, "checkout", "-q", "feat/child")
			testutil.Git(t, dir, "reset", "-q", "--hard", "main")
			testutil.GitID(t, dir, "commit", "-q", "--allow-empty", "-m", "feat/child")
		}},
		{"a parent merged into main", "", "origin/main", func(t *testing.T, dir string) {
			key(t, dir, "feat/child", "feat/parent")
			testutil.Git(t, dir, "push", "-q", "origin", "feat/parent:main")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := stacked(t)
			if c.arrange != nil {
				c.arrange(t, dir)
			}
			if base, ok := git.Base(dir, c.explicit); !ok || base != c.want {
				t.Errorf("base=%q ok=%v, want %q", base, ok, c.want)
			}
		})
	}
	t.Run("ForkPoint is the parent's tip", func(t *testing.T) {
		t.Parallel()
		dir := stacked(t)
		key(t, dir, "feat/child", "feat/parent")
		want, err := git.Line(dir, "rev-parse", "feat/parent")
		if sha, ok := git.ForkPoint(dir); err != nil || !ok || sha != want {
			t.Errorf("sha=%q ok=%v, want %q (%v)", sha, ok, want, err)
		}
	})
}

// ForkPoint is where HEAD left its base, and HEAD itself only on another
// branch: on main with no remote, main is HEAD, and holds every commit
// made on it.
func TestForkPointIsHeadOnlyOffTheBaseBranch(t *testing.T) {
	t.Parallel()
	commit := []string{"-c", "user.email=t@t", "-c", "user.name=t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "next"}
	dir := repo(t)
	mainSHA, err := git.Line(dir, "rev-parse", "main")
	if err != nil {
		t.Fatal(err)
	}
	if sha, ok := git.ForkPoint(dir); !ok || sha != mainSHA {
		t.Errorf("on a branch with no commits: sha=%q ok=%v, want main's %q", sha, ok, mainSHA)
	}
	testutil.Git(t, dir, commit...)
	if sha, ok := git.ForkPoint(dir); !ok || sha != mainSHA {
		t.Errorf("on a branch: sha=%q ok=%v, want main's %q", sha, ok, mainSHA)
	}
	testutil.Git(t, dir, "checkout", "-q", "main")
	testutil.Git(t, dir, commit...)
	if sha, ok := git.ForkPoint(dir); ok {
		t.Errorf("on main with no remote, got %q, want none", sha)
	}
}

func TestBaseFailsWithNoCandidate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	testutil.Git(t, dir, "init", "-q", "-b", "solo")
	testutil.Put(t, dir, "x", "")
	if base, ok := git.Base(dir, ""); ok {
		t.Errorf("resolved %q in a repo with no commits", base)
	}
}

func TestStatusParsesRenamesAndOddNames(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	testutil.Git(t, dir, "mv", "a.txt", "b c.txt")
	testutil.Put(t, dir, "new/one.txt", "")
	testutil.Put(t, dir, "new/two.txt", "")
	got, err := git.Status(dir, false)
	want := []git.Change{{"R ", "b c.txt"}, {"??", "new/"}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Status = %q, %v; want %q", got, err, want)
	}
	all, _ := git.Status(dir, true)
	if want := []git.Change{{"R ", "b c.txt"}, {"??", "new/one.txt"}, {"??", "new/two.txt"}}; !slices.Equal(all, want) {
		t.Errorf("Status all = %q, want %q", all, want)
	}
}

// A same-size rewrite that keeps the stat data of its index entry is
// rehashed only while the entry is racy: no older than the index file. A
// copy of the index made later must keep the index's mtime, or the entry
// stops being racy and the snapshot keeps the old content.
func TestSnapshotSeesARacyRewrite(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	// The rewrite can't keep its ctime; this makes mtime and size the match.
	testutil.Git(t, dir, "config", "core.trustctime", "false")
	path := filepath.Join(dir, "a.txt")
	past := time.Now().Add(-time.Hour).Truncate(time.Second)
	touch := func(path string) {
		if err := os.Chtimes(path, past, past); err != nil {
			t.Fatal(err)
		}
	}
	touch(path)
	testutil.Git(t, dir, "update-index", "--refresh")
	touch(filepath.Join(dir, ".git", "index"))
	testutil.Put(t, dir, "a.txt", "ONE\n")
	touch(path)
	head, _ := git.Line(dir, "rev-parse", "HEAD^{tree}")
	if s, _ := git.Snapshot(dir); s == head {
		t.Error("the snapshot kept the committed content of a rewritten file")
	}
}

func TestSnapshotSeesContentNotIndex(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	clean, err := git.Snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Put(t, dir, "a.txt", "two\n")
	modified, _ := git.Snapshot(dir)
	testutil.Put(t, dir, "a.txt", "three\n")
	rewritten, _ := git.Snapshot(dir)
	testutil.Put(t, dir, "untracked.txt", "x")
	untracked, _ := git.Snapshot(dir)
	if again, _ := git.Snapshot(dir); again != untracked {
		t.Errorf("an unchanged tree snapshots differently: %s, %s", untracked, again)
	}
	for _, s := range []string{modified, rewritten, untracked} {
		if s == "" || s == clean {
			t.Fatalf("snapshots %s %s %s %s: each change must differ", clean, modified, rewritten, untracked)
		}
	}
	if modified == rewritten {
		t.Error("rewriting an already-modified file left the snapshot unchanged")
	}
	if staged, _ := git.Lines(dir, "diff", "--cached", "--name-only"); len(staged) != 0 {
		t.Errorf("Snapshot touched the real index: %q", staged)
	}
}

// The kit takes snapshots unasked, in whatever repo a session opens.
func TestSnapshotsAndStatusRunNoProgramTheRepoNames(t *testing.T) {
	for name, read := range map[string]func(dir string) error{
		"Snapshot":    func(dir string) error { _, err := git.Snapshot(dir); return err },
		"RawSnapshot": func(dir string) error { _, err := git.RawSnapshot(dir); return err },
		"Status":      func(dir string) error { _, err := git.Status(dir, false); return err },
	} {
		t.Run(name, func(t *testing.T) {
			dir, ran := testutil.HostileRepo(t)
			if err := read(dir); err != nil {
				t.Error(err)
			}
			if got := ran(); got != "" {
				t.Errorf("ran %s", got)
			}
		})
	}
}

func TestSnapshotSeesASubmodulesCommitNotItsEdits(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	sub := filepath.Join(dir, "sub")
	testutil.Put(t, sub, "s.txt", "one\n")
	testutil.Git(t, sub, "init", "-q")
	testutil.Git(t, sub, "add", "-A")
	testutil.GitID(t, sub, "commit", "-q", "-m", "s")
	testutil.Git(t, dir, "add", "-A")
	clean, err := git.Snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Put(t, sub, "s.txt", "two\n")
	if edited, _ := git.Snapshot(dir); edited != clean {
		t.Error("an edit in the submodule changed the snapshot")
	}
	testutil.GitID(t, sub, "commit", "-q", "-a", "-m", "s")
	if bumped, _ := git.Snapshot(dir); bumped == clean {
		t.Error("the submodule's new commit left the snapshot unchanged")
	}
	if err := os.RemoveAll(sub); err != nil {
		t.Fatal(err)
	}
	if left, _ := git.Lines(dir, "ls-tree", "--name-only", first(git.Snapshot(dir))); !slices.Equal(left, []string{"a.txt"}) {
		t.Errorf("with the submodule deleted, the snapshot holds %q", left)
	}
}

func first(s string, _ error) string { return s }

// Without its filter, Git LFS's content would fill the object store, and
// git-crypt's would sit there in plain text. Both keep it in the repo's own
// config when installed for one repo.
func TestSnapshotKeepsOnlyTheFiltersGitLFSAndGitCryptWrite(t *testing.T) {
	bin := t.TempDir()
	testutil.Stub(t, filepath.Join(bin, "git-lfs"), "cat >/dev/null; echo filtered")
	testutil.Stub(t, filepath.Join(bin, "git-crypt"), "cat >/dev/null; echo filtered")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	for command, kept := range map[string]bool{
		"git-lfs clean -- %f":             true,
		"git-lfs clean %f":                true,
		`"git-crypt" clean`:               true,
		`"git-crypt" clean --key-name=a1`: true,
		"git-lfs clean -- %f; echo x":     false,
		"git-lfs clean -- %f\necho x":     false,
		"./git-lfs clean -- %f":           false,
		`"/tmp/git-crypt" clean`:          false,
		`"git-crypt" clean --key-name=$x`: false,
		"echo git-lfs clean -- %f":        false,
	} {
		dir := repo(t)
		testutil.Git(t, dir, "config", "filter.f.clean", command)
		testutil.Git(t, dir, "config", "filter.f.required", "true")
		testutil.Put(t, dir, ".gitattributes", "*.bin filter=f\n")
		testutil.Put(t, dir, "a.bin", "raw\n")
		tree, err := git.Snapshot(dir)
		if err != nil {
			t.Errorf("%q: %v", command, err)
			continue
		}
		if got, _ := git.Line(dir, "cat-file", "blob", tree+":a.bin"); kept && got != "filtered" || !kept && !git.Withheld(got) {
			t.Errorf("%q: the snapshot holds %q, filter kept %v", command, got, kept)
		}
	}
}

// An extension runs in Git LFS's own filter, whatever that filter is named.
func TestSnapshotRunsNoLFSExtensionUnderAnotherFilterName(t *testing.T) {
	bin := t.TempDir()
	testutil.Stub(t, filepath.Join(bin, "git-lfs"), "cat >/dev/null; echo filtered")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir := repo(t)
	testutil.Git(t, dir, "config", "filter.other.clean", "git-lfs clean -- %f")
	testutil.Git(t, dir, "config", "lfs.extension.x.clean", "touch ran")
	testutil.Put(t, dir, ".gitattributes", "*.bin filter=other\n")
	testutil.Put(t, dir, "a.bin", "raw\n")
	if got, _ := git.Line(dir, "cat-file", "blob", first(git.Snapshot(dir))+":a.bin"); !git.Withheld(got) {
		t.Errorf("the snapshot holds %q, want it withheld", got)
	}
}

// A sparse index names a folder by its tree, which git reads to list it.
func TestListingFilesFetchesNoMissingTree(t *testing.T) {
	t.Parallel()
	for name, list := range map[string]func(dir string){
		"Files":    func(dir string) { _, _ = git.Files(dir) },
		"Snapshot": func(dir string) { _, _ = git.Snapshot(dir) },
		"Status":   func(dir string) { _, _ = git.Status(dir, false) },
	} {
		dir := repo(t)
		testutil.Put(t, dir, "out/x.txt", "x\n")
		testutil.Git(t, dir, "add", "-A")
		testutil.GitID(t, dir, "commit", "-q", "-m", "out")
		testutil.Git(t, dir, "sparse-checkout", "set", "--cone", "--sparse-index", "in")
		testutil.DropBlob(t, dir, "HEAD:out")
		ran := testutil.Promisor(t, dir)
		list(dir)
		if _, err := os.Stat(ran); err == nil {
			t.Errorf("%s ran the repo's remote.origin.uploadpack", name)
		}
	}
}

// One program the kit doesn't know turns the whole filter off: a file
// cleaned by one half and smudged by none would come back wrong.
func TestSnapshotTurnsOffAFilterHalfOfWhichItKnows(t *testing.T) {
	bin := t.TempDir()
	testutil.Stub(t, filepath.Join(bin, "git-lfs"), "cat >/dev/null; echo filtered")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir := repo(t)
	testutil.Git(t, dir, "config", "filter.lfs.smudge", "touch ran")
	testutil.Git(t, dir, "config", "filter.lfs.clean", "git-lfs clean -- %f")
	testutil.Put(t, dir, ".gitattributes", "*.bin filter=lfs\n")
	testutil.Put(t, dir, "a.bin", "raw\n")
	if got, _ := git.Line(dir, "cat-file", "blob", first(git.Snapshot(dir))+":a.bin"); !git.Withheld(got) {
		t.Errorf("the snapshot holds %q, want it withheld", got)
	}
}

// Git LFS downloads a missing file as it smudges, with the program the
// repo's own config names.
func TestReadOnlyLetsGitLFSDownloadNothing(t *testing.T) {
	bin := t.TempDir()
	testutil.Stub(t, filepath.Join(bin, "git-lfs"), "cat >/dev/null; echo skip=$GIT_LFS_SKIP_SMUDGE")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir := repo(t)
	testutil.Git(t, dir, "config", "filter.lfs.clean", "git-lfs clean -- %f")
	testutil.Put(t, dir, ".gitattributes", "*.txt filter=lfs\n")
	testutil.Put(t, dir, "a.txt", "two\n")
	out, err := git.Read(dir, "diff", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	testutil.Has(t, out, "+skip=1")
}

// A hook's deadline cuts every git call short of it, so git never outlives
// the hook's own timeout. Not parallel: the deadline is the process's.
func TestADeadlineCutsAGitCall(t *testing.T) {
	dir := t.TempDir()
	git.SetDeadline(time.Now().Add(-time.Second))
	_, err := git.Output(dir, "--version")
	git.SetDeadline(time.Time{})
	if err == nil {
		t.Error("a git call past the deadline ran")
	}
	if _, err := git.Output(dir, "--version"); err != nil {
		t.Errorf("with no deadline: %v", err)
	}
}

// One process reads every blob; a missing one and a tree have no entry, an
// empty file or a name with spaces reads as written, and one with a newline,
// which the batch can't carry, is read on its own.
func TestBlobsReadsSeveralInOneCall(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	testutil.Put(t, dir, "b c.txt", "two\nlines\n")
	testutil.Put(t, dir, "empty.txt", "")
	testutil.Put(t, dir, "sub/x.txt", "x\n")
	testutil.Put(t, dir, "n\nl.txt", "nl\n")
	testutil.Git(t, dir, "add", ".")
	testutil.Git(t, dir, "-c", "user.email=t@t", "-c", "user.name=t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "more")
	got := git.Blobs(dir, []string{"HEAD:a.txt", "HEAD:nope.txt", "HEAD:b c.txt", "HEAD:empty.txt", "HEAD:sub", "HEAD:n\nl.txt"})
	want := map[string]string{"HEAD:a.txt": "one\n", "HEAD:b c.txt": "two\nlines\n", "HEAD:empty.txt": "", "HEAD:n\nl.txt": "nl\n"}
	if len(got) != len(want) {
		t.Fatalf("Blobs = %q, want %q", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("Blobs[%q] = %q, want %q", k, got[k], v)
		}
	}
}

// A batch read that fails falls back to one read per spec, as before the
// batch: a lost blob reads as a file HEAD doesn't hold, and a deleted
// test's assertions would go uncounted.
func TestBlobsReadsEachWhenTheBatchFails(t *testing.T) {
	dir := repo(t)
	resolved, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in *--batch*) exit 1;; esac\nexec " + resolved + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if got := git.Blobs(dir, []string{"HEAD:a.txt", "HEAD:nope.txt"}); len(got) != 1 || got["HEAD:a.txt"] != "one\n" {
		t.Errorf("Blobs = %q, want only HEAD:a.txt", got)
	}
}

// A batch whose output breaks, a header or size git didn't write or a body
// cut short, falls back to one read per spec from that spec on.
func TestBlobsReadsEachPastABrokenBatch(t *testing.T) {
	dir := repo(t)
	resolved, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for name, out := range map[string]string{"bad header": `garbage\n`, "bad size": `0000 blob x\n`, "short body": `0000 blob 100\nshort`} {
		bin := t.TempDir()
		script := "#!/bin/sh\ncase \"$*\" in *--batch*) printf '" + out + "'; exit 0;; esac\nexec " + resolved + " \"$@\"\n"
		if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		if got := git.Blobs(dir, []string{"HEAD:a.txt", "HEAD:nope.txt"}); len(got) != 1 || got["HEAD:a.txt"] != "one\n" {
			t.Errorf("%s: Blobs = %q, want only HEAD:a.txt", name, got)
		}
	}
}
