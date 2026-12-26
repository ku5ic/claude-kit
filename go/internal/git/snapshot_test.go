package git

import (
	"errors"
	"path/filepath"
	"testing"
)

// Another session can delete a kept index while this one starts from it.
func TestAKeptIndexThatIsGoneIsAnError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := Command(dir, "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(t.TempDir(), "kept")
	if tree, err := (snapshotter{top: dir}).take(kept, kept, nil); !errors.Is(err, errKeptGone) {
		t.Errorf("tree %q, error %v, want errKeptGone", tree, err)
	}
	if _, err := (snapshotter{top: dir}).take(filepath.Join(dir, ".git", "index"), kept, nil); err != nil {
		t.Errorf("a repo with nothing staged: %v", err)
	}
}
