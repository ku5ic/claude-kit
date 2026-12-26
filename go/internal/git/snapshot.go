package git

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/proc"
)

// TempIndex is a copy of the index of the repo holding dir, to stage into
// without touching the real one; remove deletes it. With no index yet (a
// repo with nothing staged) no file is at path: git reads a missing index
// as empty, and an empty file as corrupt.
func TempIndex(dir string) (path string, remove func(), err error) {
	index, err := indexPath(dir)
	if err != nil {
		return "", nil, err
	}
	return tempIndex("", index)
}

// indexPath is the index of the repo holding dir.
func indexPath(dir string) (string, error) {
	gitDir, err := GitDir(dir)
	return filepath.Join(gitDir, "index"), err
}

// tempIndex is TempIndex for the index at from, in a new folder in dir, ""
// for the system's temp folder.
func tempIndex(dir, from string) (path string, remove func(), err error) {
	tmpDir, err := os.MkdirTemp(dir, "kit-index-*")
	if err != nil {
		return "", nil, err
	}
	remove = func() { _ = os.RemoveAll(tmpDir) }
	path = filepath.Join(tmpDir, "index")
	if err := copyIndex(from, path); err != nil {
		remove()
		return "", nil, err
	}
	return path, remove, nil
}

// copyIndex copies the index at from to a new file at to, modification time
// included: git rehashes an entry no older than the index file (a racy one),
// and a copy dated now would make it trust a same-size rewrite's stat. A
// missing from copies nothing.
func copyIndex(from, to string) error {
	index, err := os.ReadFile(from)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.WriteFile(to, index, 0o600); err != nil {
		return err
	}
	info, err := os.Stat(from)
	if err != nil {
		return err
	}
	return os.Chtimes(to, info.ModTime(), info.ModTime())
}

// Snapshot is a tree object holding dir's working tree as it is now,
// tracked and untracked files alike, ignored ones left out, a submodule as
// the commit it's on: two snapshots are equal only when no such file's
// content changed. It stages into a copy of the repo's index, or of the one
// SetIndexDir kept, so only changed files are rehashed. A file whose filter
// NoPrograms turns off is held as a keyed hash once it changed, since its text
// may be a secret, and until then as the index has it, so a snapshot compares
// with a commit's tree.
func Snapshot(dir string) (string, error) { return snapshot(dir, false) }

// RawSnapshot is Snapshot for a restore, or to compare with another
// RawSnapshot: it holds each file whose filter is off as a keyed hash, changed
// or not.
func RawSnapshot(dir string) (string, error) { return snapshot(dir, true) }

func snapshot(dir string, raw bool) (string, error) {
	s := snapshotter{top: cmp.Or(Toplevel(dir), dir), raw: raw}
	// These run at once, since every Bash command takes a snapshot.
	var staged, keptStaged, untracked []string
	var programsErr, stagedErr, keptErr, untrackedErr error
	var wg sync.WaitGroup
	wg.Go(func() { s.programs, programsErr = repoPrograms(s.top) })
	wg.Go(func() { staged, stagedErr = Paths(s.top, "ls-files", "-z", "--stage") })
	index, err := indexPath(s.top)
	kept := ""
	if err == nil && !raw {
		kept = keptIndex(s.top, index)
	}
	started := kept != "" && fsx.IsFile(kept)
	if started {
		wg.Go(func() { keptStaged, keptErr = paths(OnIndex(Command(s.top, "ls-files", "-z", "--stage"), kept)) })
		wg.Go(func() {
			untracked, untrackedErr = Paths(s.top, "ls-files", "-z", "--others", "--exclude-standard")
		})
	}
	wg.Wait()
	if err := errors.Join(err, programsErr, stagedErr); err != nil {
		return "", err
	}
	s.staged = entries(staged)
	if started && keptErr == nil && untrackedErr == nil {
		if drop, ok := leftovers(s.top, s.staged, entries(keptStaged), untracked); ok {
			// It fails when git gc deleted what an earlier snapshot wrote.
			if tree, err := s.take(kept, kept, drop); err == nil {
				return tree, nil
			}
		}
	}
	return s.take(index, kept, nil)
}

// errKeptGone is a kept index another session's snapshot deleted. git would read
// it as empty, and lose each tracked file that's also ignored.
var errKeptGone = errors.New("the kept index is gone")

// snapshotter takes one snapshot of the work tree at top.
type snapshotter struct {
	top      string
	raw      bool
	programs [][2]string
	staged   map[string]bool // the real index's entries
}

// take is the snapshot staged into a copy of the index at from, less the
// paths in drop. A copy git changed is kept at kept, "" for nowhere.
func (s snapshotter) take(from, kept string, drop []string) (string, error) {
	var dir string
	if kept != "" {
		dir = indexDir // a rename into it needs the same filesystem
	}
	index, remove, err := tempIndex(dir, from)
	if err != nil {
		return "", err
	}
	defer remove()
	if from == kept && kept != "" && !fsx.IsFile(index) {
		return "", errKeptGone
	}
	if s.raw && slices.ContainsFunc(s.programs, func(set [2]string) bool { return strings.HasPrefix(set[0], "filter.") }) {
		// git rehashes an entry no older than the index, here all of them.
		oldest := time.Unix(1, 0)
		if err := os.Chtimes(index, oldest, oldest); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	copied, _ := os.Stat(index)
	tree, err := s.stage(index, drop)
	if err == nil && kept != "" {
		// A copy git left as it was would save the next snapshot nothing. The
		// inode alone can't tell: Linux gives a deleted file's to the next one.
		if staged, err := os.Stat(index); err == nil && (!os.SameFile(copied, staged) || !staged.ModTime().Equal(copied.ModTime())) {
			keep(index, kept)
		}
	}
	return tree, err
}

// stage is the tree of the work tree staged into index, less the paths
// in drop.
func (s snapshotter) stage(index string, drop []string) (string, error) {
	run := func(stdin []string, args ...string) (string, error) {
		cmd := OnIndex(Command(s.top, args...), index)
		cmd.Env = append(cmd.Env, configEnv(s.programs)...)
		cmd.Stdin = strings.NewReader(strings.Join(stdin, "\x00"))
		out, err := cmd.Output()
		return string(out), err
	}
	if len(drop) > 0 {
		if _, err := run(drop, "update-index", "--force-remove", "-z", "--stdin"); err != nil {
			return "", err
		}
	}
	filtered, err := s.filtered()
	if err != nil {
		return "", err
	}
	// git add runs git status in each submodule, by the submodule's own
	// config. update-index only reads the commit it's on.
	add := []string{":/"}
	var submodules []string
	for path, submodule := range s.staged {
		if submodule {
			add = append(add, ":(top,exclude,literal)"+path)
			submodules = append(submodules, path)
		}
	}
	if key := keyWithin(s.top); key != "" {
		add = append(add, ":(top,exclude,literal)"+key)
	}
	for _, path := range filtered {
		add = append(add, ":(top,exclude,literal)"+path)
	}
	if _, err := run(add, "add", "-A", "--pathspec-from-file=-", "--pathspec-file-nul"); err != nil {
		return "", err
	}
	if len(submodules) > 0 {
		if _, err := run(submodules, "update-index", "--remove", "-z", "--stdin"); err != nil {
			return "", err
		}
	}
	if err := s.withhold(filtered, run); err != nil {
		return "", err
	}
	tree, err := run(nil, "write-tree")
	return strings.TrimSpace(tree), err
}

// OnIndex is cmd, git or a program that runs it, reading and writing the
// index at path instead of the repo's own.
func OnIndex(cmd *proc.Cmd, path string) *proc.Cmd {
	cmd.Env = append(cmd.Environ(), "GIT_INDEX_FILE="+path)
	return cmd
}

// TreeDiff is the paths, from the repo root, whose content differs between
// trees from and to.
func TreeDiff(dir, from, to string) ([]string, error) {
	return Paths(dir, "diff-tree", "-r", "-z", "--name-only", "--no-renames", from, to)
}
