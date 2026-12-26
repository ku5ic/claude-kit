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

	"github.com/ku5ic/claude-kit/go/internal/proc"
)

// TempIndex is a copy of the index of the repo holding dir, to stage into
// without touching the real one; remove deletes it. With no index yet (a
// repo with nothing staged) no file is at path: git reads a missing index
// as empty, and an empty file as corrupt.
func TempIndex(dir string) (path string, remove func(), err error) {
	gitDir, err := GitDir(dir)
	if err != nil {
		return "", nil, err
	}
	tmpDir, err := os.MkdirTemp("", "kit-index-*")
	if err != nil {
		return "", nil, err
	}
	remove = func() { _ = os.RemoveAll(tmpDir) }
	path = filepath.Join(tmpDir, "index")
	if err := copyIndex(filepath.Join(gitDir, "index"), path); err != nil {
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
// content changed. It stages into a TempIndex, so only changed files are
// rehashed. A file whose filter NoPrograms turns off is held as it is on
// disk once it changed, and until then as the index has it, so a snapshot
// compares with a commit's tree.
func Snapshot(dir string) (string, error) { return snapshot(dir, false) }

// RawSnapshot is Snapshot for a restore, or to compare with another
// RawSnapshot: it holds each file whose filter is off as it is on disk,
// changed or not.
func RawSnapshot(dir string) (string, error) { return snapshot(dir, true) }

func snapshot(dir string, raw bool) (string, error) {
	dir = cmp.Or(Toplevel(dir), dir)
	// These run at once, since every Bash command takes a snapshot.
	var programs [][2]string
	var staged []string
	var programsErr, stagedErr error
	var wg sync.WaitGroup
	wg.Go(func() { programs, programsErr = repoPrograms(dir) })
	wg.Go(func() { staged, stagedErr = Paths(dir, "ls-files", "-z", "--stage") })
	index, remove, err := TempIndex(dir)
	wg.Wait()
	if err != nil {
		return "", err
	}
	defer remove()
	if err := errors.Join(programsErr, stagedErr); err != nil {
		return "", err
	}
	if raw && slices.ContainsFunc(programs, func(set [2]string) bool { return strings.HasPrefix(set[0], "filter.") }) {
		// git rehashes an entry no older than the index, here all of them.
		oldest := time.Unix(1, 0)
		if err := os.Chtimes(index, oldest, oldest); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	run := func(stdin string, args ...string) (string, error) {
		cmd := OnIndex(Command(dir, args...), index)
		cmd.Env = append(cmd.Env, configEnv(programs)...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.Output()
		return string(out), err
	}
	// git add runs git status in each submodule, by the submodule's own
	// config. update-index only reads the commit it's on.
	add := []string{"add", "-A", "--", ":/"}
	var submodules strings.Builder
	for _, entry := range staged {
		if meta, path, _ := strings.Cut(entry, "\t"); strings.HasPrefix(meta, "160000 ") {
			add = append(add, ":(top,exclude,literal)"+path)
			submodules.WriteString(path + "\x00")
		}
	}
	if _, err := run("", add...); err != nil {
		return "", err
	}
	if submodules.Len() > 0 {
		if _, err := run(submodules.String(), "update-index", "--remove", "-z", "--stdin"); err != nil {
			return "", err
		}
	}
	tree, err := run("", "write-tree")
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
