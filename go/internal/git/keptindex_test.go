package git_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// keepIndexes has Snapshot keep its index until t ends. Its tests aren't
// parallel: the folder is the process's.
func keepIndexes(t *testing.T) (dir string) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), "indexes")
	git.SetIndexDir(dir)
	t.Cleanup(func() { git.SetIndexDir("") })
	return dir
}

// snap is a snapshot of dir, which must succeed.
func snap(t *testing.T, dir string) string {
	t.Helper()
	tree, err := git.Snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// fresh is a snapshot of dir that uses no kept index.
func fresh(t *testing.T, dir, indexes string) string {
	t.Helper()
	git.SetIndexDir("")
	defer git.SetIndexDir(indexes)
	return snap(t, dir)
}

// logHashed has git log each file it hashes, through a filter of the user's
// own, which a snapshot runs. hashed is those files since its last call.
func logHashed(t *testing.T) (hashed func() []string) {
	t.Helper()
	home := t.TempDir()
	log, attributes, config := filepath.Join(home, "log"), filepath.Join(home, "attributes"), filepath.Join(home, "config")
	testutil.Write(t, attributes, "* filter=log\n")
	testutil.Write(t, config, "")
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	testutil.Git(t, home, "config", "--global", "core.attributesFile", attributes)
	testutil.Git(t, home, "config", "--global", "filter.log.clean", "echo %f >>'"+log+"'; cat")
	return func() []string {
		files, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return slices.Compact(slices.Sorted(strings.FieldsSeq(string(files))))
	}
}

func TestASecondSnapshotHashesOnlyWhatChanged(t *testing.T) {
	hashed := logHashed(t)
	keepIndexes(t)
	dir := repo(t)
	for _, name := range []string{"b.txt", "c.txt", "sub/d.txt"} {
		testutil.Put(t, dir, name, name)
		testutil.Age(t, time.Hour, filepath.Join(dir, name))
	}
	testutil.Age(t, time.Hour, filepath.Join(dir, "a.txt"))
	snap(t, dir)
	hashed()
	snap(t, dir)
	if got := hashed(); len(got) != 0 {
		t.Errorf("with nothing changed, the second snapshot hashed %q", got)
	}
	testutil.Put(t, dir, "b.txt", "new")
	snap(t, dir)
	if got := hashed(); !slices.Equal(got, []string{"b.txt"}) {
		t.Errorf("with b.txt changed, the snapshot hashed %q", got)
	}
}

// git hashes a file as new as the index, which could have changed since in
// the same second. A command's files and its snapshot often share one.
func TestAFileAsNewAsTheIndexIsHashedOnce(t *testing.T) {
	hashed := logHashed(t)
	indexes := keepIndexes(t)
	dir := repo(t)
	testutil.Put(t, dir, "b.txt", "b")
	testutil.Age(t, time.Hour, filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt"))
	snap(t, dir)
	kept, _ := filepath.Glob(filepath.Join(indexes, "*"))
	testutil.Age(t, 2*time.Hour, kept...)
	hashed()
	snap(t, dir)
	if got := hashed(); !slices.Contains(got, "b.txt") {
		t.Errorf("with b.txt newer than the index, the snapshot hashed %q", got)
	}
	snap(t, dir)
	if got := hashed(); len(got) != 0 {
		t.Errorf("the snapshot after that hashed %q", got)
	}
}

// Every snapshot is compared with one from before, which may have started its
// index over, so both must hold the same files.
func TestAKeptIndexGivesTheTreeAFreshOneDoes(t *testing.T) {
	put := func(name, body string) func(*testing.T, string) {
		return func(t *testing.T, dir string) { t.Helper(); testutil.Put(t, dir, name, body) }
	}
	run := func(args ...string) func(*testing.T, string) {
		return func(t *testing.T, dir string) { t.Helper(); testutil.GitID(t, dir, args...) }
	}
	remove := func(name string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			t.Helper()
			if err := os.RemoveAll(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	rename := func(from, to string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			t.Helper()
			if err := os.Rename(filepath.Join(dir, from), filepath.Join(dir, to)); err != nil {
				t.Fatal(err)
			}
		}
	}
	nest := func(name string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			t.Helper()
			sub := filepath.Join(dir, name)
			testutil.Put(t, sub, "nested.txt", "n\n")
			testutil.Git(t, sub, "init", "-q")
			testutil.Git(t, sub, "add", "-A")
			testutil.GitID(t, sub, "commit", "-q", "-m", "n")
		}
	}
	type step = func(*testing.T, string)
	// Each case starts from a.txt and forced.log tracked, *.log ignored, and
	// new.txt and sub/s.txt untracked. A snapshot follows each step.
	for name, steps := range map[string][]step{
		"a file ignored":                       {put(".gitignore", "*.log\nnew.txt\n")},
		"a folder ignored":                     {put(".gitignore", "*.log\nsub/\n")},
		"a file ignored in its own folder":     {put("sub/.gitignore", "s.txt\n")},
		"a file ignored for this clone":        {put(".git/info/exclude", "new.txt\n")},
		"a file no longer ignored":             {put("x.log", "x"), put(".gitignore", "")},
		"a same-size rewrite":                  {put("new.txt", "NEW\n")},
		"a same-size rewrite of a tracked one": {put("a.txt", "ONE\n")},
		"a file deleted":                       {remove("new.txt")},
		"a file now a folder":                  {remove("new.txt"), put("new.txt/x", "x")},
		"a folder now a file":                  {remove("sub"), put("sub", "x")},
		"a letter's case changed":              {rename("new.txt", "NEW.txt")},
		"a tracked ignored file gone":          {remove("forced.log")},
		"a tracked ignored file back":          {remove("forced.log"), put("forced.log", "back\n")},
		"a file staged":                        {run("add", "new.txt"), put("new.txt", "after\n")},
		"a file staged, then unstaged":         {run("add", "new.txt"), run("rm", "-q", "--cached", "new.txt")},
		"a tracked file untracked":             {run("rm", "-q", "--cached", "forced.log")},
		"a commit":                             {run("add", "-A"), run("commit", "-q", "-m", "all"), put("late.txt", "l\n")},
		"a folder now a repo":                  {nest("sub")},
		"a repo's new commit":                  {nest("sub"), put("sub/nested.txt", "m\n"), run("-C", "sub", "commit", "-q", "-a", "-m", "m")},
		"a repo now a folder":                  {nest("sub"), remove("sub/.git")},
		"a tracked file now a repo and back":   {remove("a.txt"), nest("a.txt"), remove("a.txt"), put("a.txt", "again\n")},
		"a submodule now a file and back":      {nest("sub"), run("add", "sub"), rename("sub", ".git/sub"), put("sub", "x"), remove("sub"), rename(".git/sub", "sub")},
		"a mode only the index holds":          {run("config", "core.fileMode", "false"), run("update-index", "--chmod=+x", "a.txt")},
	} {
		t.Run(name, func(t *testing.T) {
			indexes := keepIndexes(t)
			dir := repo(t)
			testutil.Put(t, dir, ".gitignore", "*.log\n")
			testutil.Put(t, dir, "forced.log", "f\n")
			testutil.Git(t, dir, "add", "-f", ".gitignore", "forced.log")
			testutil.GitID(t, dir, "commit", "-q", "-m", "forced")
			testutil.Put(t, dir, "new.txt", "new\n")
			testutil.Put(t, dir, "sub/s.txt", "s\n")
			snap(t, dir)
			for i, step := range steps {
				step(t, dir)
				if kept, want := snap(t, dir), fresh(t, dir, indexes); kept != want {
					diff, _ := git.TreeDiff(dir, want, kept)
					t.Errorf("after step %d, the kept index differs on %q", i+1, diff)
				}
			}
		})
	}
}

// Objects a snapshot wrote are in no commit, so git gc deletes them.
func TestASnapshotOutlivesItsObjects(t *testing.T) {
	keepIndexes(t)
	dir := repo(t)
	testutil.Put(t, dir, "new.txt", "new\n")
	testutil.Age(t, time.Hour, filepath.Join(dir, "new.txt")) // or git add would write it again
	before := snap(t, dir)
	testutil.Git(t, dir, "prune", "--expire=now")
	if after := snap(t, dir); after != before {
		t.Errorf("snapshot %s, want %s", after, before)
	}
	if blob, err := git.Output(dir, "cat-file", "blob", before+":new.txt"); blob != "new\n" {
		t.Errorf("the snapshot holds %q: %v", blob, err)
	}
}

// Hooks of parallel tool calls, and of other sessions, share the index.
func TestSnapshotsTakenAtOnceAgree(t *testing.T) {
	indexes := keepIndexes(t)
	dir := repo(t)
	for i := range 5 {
		testutil.Put(t, dir, "new.txt", strings.Repeat("x", i+1))
		testutil.Put(t, dir, strings.Repeat("n", i+1), "x")
		trees, errs := make([]string, 8), make([]error, 8)
		var wg sync.WaitGroup
		for at := range trees {
			wg.Go(func() { trees[at], errs[at] = git.Snapshot(dir) })
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatal(err)
		}
		if got := slices.Compact(trees); !slices.Equal(got, []string{fresh(t, dir, indexes)}) {
			t.Errorf("round %d: %q", i, got)
		}
	}
}

func TestABrokenKeptIndexStartsOver(t *testing.T) {
	indexes := keepIndexes(t)
	dir := repo(t)
	testutil.Put(t, dir, "new.txt", "new\n")
	want := snap(t, dir)
	kept, _ := filepath.Glob(filepath.Join(indexes, "*"))
	if len(kept) != 1 {
		t.Fatalf("kept %q, want one index", kept)
	}
	testutil.Write(t, kept[0], "not an index")
	if got := snap(t, dir); got != want {
		t.Errorf("snapshot %s, want %s", got, want)
	}
}

// A new index for each git add would fill the cache.
func TestOnlyARepoNewestIndexIsKept(t *testing.T) {
	indexes := keepIndexes(t)
	dir, other := repo(t), repo(t)
	testutil.Put(t, other, "b.txt", "x")
	snap(t, other)
	for _, name := range []string{"b.txt", "c.txt"} {
		testutil.Put(t, dir, name, "x")
		snap(t, dir)
		testutil.Git(t, dir, "add", name)
	}
	testutil.Put(t, dir, "d.txt", "x")
	snap(t, dir)
	if kept, _ := filepath.Glob(filepath.Join(indexes, "*")); len(kept) != 2 {
		t.Errorf("kept %q, want one for each of 2 repos", kept)
	}
}

// With no index kept, a snapshot starts two git calls fewer.
func TestAnUnchangedWorkTreeKeepsNoIndex(t *testing.T) {
	indexes := keepIndexes(t)
	dir := repo(t)
	testutil.Age(t, time.Hour, filepath.Join(dir, "a.txt"))
	testutil.Git(t, dir, "add", "-A")
	testutil.GitID(t, dir, "commit", "-q", "--allow-empty", "-m", "b")
	snap(t, dir)
	if kept, _ := filepath.Glob(filepath.Join(indexes, "*")); len(kept) != 0 {
		t.Errorf("kept %q", kept)
	}
}

// git add runs git status in a repo it already lists, by that repo's config.
func TestAKeptIndexRunsNoProgramANestedRepoNames(t *testing.T) {
	keepIndexes(t)
	for _, at := range []string{"nested", "a.txt"} { // a.txt is a tracked file
		dir := repo(t)
		hostile, ran := testutil.HostileRepo(t)
		if err := os.RemoveAll(filepath.Join(dir, at)); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(hostile, filepath.Join(dir, at)); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			snap(t, dir)
		}
		if got := ran(); got != "" {
			t.Errorf("at %s, ran %s", at, got)
		}
	}
}

// An index kept inside the work tree would be part of the next snapshot.
func TestNoIndexIsKeptInsideTheWorkTree(t *testing.T) {
	keepIndexes(t)
	dir := repo(t)
	git.SetIndexDir(filepath.Join(dir, "cache"))
	first := snap(t, dir)
	if second := snap(t, dir); second != first {
		t.Error("the second snapshot of an unchanged tree differs")
	}
}
