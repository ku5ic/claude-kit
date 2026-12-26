package git_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// A repo that encrypts files with a filter of its own has none of their text in
// .git after a snapshot, and each change to one still shows.
func TestSnapshotStoresNoTextItsRepoEncrypts(t *testing.T) {
	keepIndexes(t)
	for name, take := range map[string]func(string) (string, error){"Snapshot": git.Snapshot, "RawSnapshot": git.RawSnapshot} {
		t.Run(name, func(t *testing.T) {
			dir := repo(t)
			testutil.Git(t, dir, "config", "filter.crypt.clean", "tr a-z n-za-m")
			testutil.Git(t, dir, "config", "filter.crypt.smudge", "tr a-z n-za-m")
			testutil.Put(t, dir, ".gitattributes", "*.key filter=crypt\n")
			testutil.Put(t, dir, "sub/my a.key", "plaintextsecret one\n")
			testutil.GitID(t, dir, "add", "-A")
			testutil.GitID(t, dir, "commit", "-q", "-m", "keys")
			seen := map[string]string{}
			at := func(step string) string {
				t.Helper()
				tree, err := take(dir)
				if err != nil {
					t.Fatalf("%s: %v", step, err)
				}
				if again, _ := take(dir); again != tree {
					t.Errorf("%s: an unchanged tree snapshots differently", step)
				}
				if was, ok := seen[tree]; ok {
					t.Errorf("%s has the snapshot of %s", step, was)
				}
				seen[tree] = step
				return tree
			}
			at("the commit")
			testutil.Put(t, dir, "sub/my a.key", "plaintextsecret two\n")
			at("an edit")
			testutil.Put(t, dir, "sub/my a.key", "plaintextsecret six\n")
			at("a second edit")
			testutil.Put(t, dir, "new.key", "plaintextsecret new\n")
			tree := at("a new file")
			if err := os.Remove(filepath.Join(dir, "sub/my a.key")); err != nil {
				t.Fatal(err)
			}
			at("a delete")
			if blob, _ := git.Line(dir, "cat-file", "blob", tree+":new.key"); !git.Withheld(blob) {
				t.Errorf("the snapshot holds %q", blob)
			}
			objects, err := git.Output(dir, "cat-file", "--batch-all-objects", "--batch")
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(objects, "plaintextsecret") {
				t.Error(".git holds the plain text")
			}
		})
	}
}

// A file whose filter attribute is empty doesn't hide the ones after it.
func TestSnapshotWithholdsPastAnEmptyFilterName(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	testutil.Git(t, dir, "config", "filter.crypt.clean", "tr a-z n-za-m")
	testutil.Put(t, dir, ".gitattributes", "a.txt filter=\nb.txt -filter\n*.key filter=crypt\n")
	testutil.Put(t, dir, "b.txt", "x\n")
	testutil.Put(t, dir, "z.key", "plaintextsecret\n")
	if got, _ := git.Line(dir, "cat-file", "blob", snap(t, dir)+":z.key"); !git.Withheld(got) {
		t.Errorf("the snapshot holds %q", got)
	}
}

// In a home folder that is a repo, the key's own folder is in the work tree.
func TestSnapshotLeavesItsKeyOut(t *testing.T) {
	dir := repo(t)
	git.SetIndexDir(filepath.Join(dir, "cache"))
	t.Cleanup(func() { git.SetIndexDir("") })
	testutil.Git(t, dir, "config", "filter.crypt.clean", "tr a-z n-za-m")
	testutil.Put(t, dir, ".gitattributes", "*.key filter=crypt\n")
	testutil.Put(t, dir, "z.key", "plaintextsecret\n")
	snap(t, dir)
	names, err := git.Lines(dir, "ls-tree", "-r", "--name-only", snap(t, dir))
	if err != nil || strings.Contains(strings.Join(names, " "), "withheld.key") {
		t.Errorf("the snapshot holds %q, %v", names, err)
	}
}

// The indexes are pruned after a day, and an open session's next snapshot must
// still match its last.
func TestTheWithheldKeyOutlivesItsIndexes(t *testing.T) {
	indexes := keepIndexes(t)
	dir := repo(t)
	testutil.Git(t, dir, "config", "filter.crypt.clean", "tr a-z n-za-m")
	testutil.Put(t, dir, ".gitattributes", "*.key filter=crypt\n")
	testutil.Put(t, dir, "z.key", "plaintextsecret\n")
	before := snap(t, dir)
	if err := os.RemoveAll(indexes); err != nil {
		t.Fatal(err)
	}
	if snap(t, dir) != before {
		t.Error("an unchanged file snapshots differently once the indexes are gone")
	}
}
