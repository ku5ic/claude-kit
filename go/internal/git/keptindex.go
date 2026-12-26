package git

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// indexDir is where Snapshot keeps each repo's index; "" keeps none. A
// process runs one hook, which sets it once, before any git call.
var indexDir string

// SetIndexDir has every later Snapshot keep its index in dir, so the next one
// rehashes only what changed since.
func SetIndexDir(dir string) { indexDir = dir }

// keptIndex is where Snapshot keeps its index for the work tree at top, whose
// own index is at index. It's named by that index's path and state, so a git
// add or a commit starts it over. "" keeps none: a work tree that holds
// indexDir would have the kept index in its next snapshot.
func keptIndex(top, index string) string {
	if indexDir == "" || fsx.Within(top, fsx.PhysicalPath(indexDir)) || os.MkdirAll(indexDir, 0o755) != nil {
		return ""
	}
	state := "none"
	info, err := os.Stat(index)
	if err == nil {
		// git replaces its index with a new file, so the inode changes too.
		stat, _ := info.Sys().(*syscall.Stat_t)
		state = fmt.Sprintf("%x-%x-%x", info.ModTime().UnixNano(), info.Size(), stat.Ino)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	return filepath.Join(indexDir, cache.RootKey(index)+"-"+state)
}

// keep moves the index at from to kept, and drops the repo's older ones. A
// failure only costs the next snapshot its head start.
func keep(from, kept string) {
	if os.Rename(from, kept) != nil {
		return
	}
	repo, _, _ := strings.Cut(filepath.Base(kept), "-")
	older, _ := filepath.Glob(filepath.Join(indexDir, repo+"-*"))
	for _, path := range older {
		if path != kept {
			_ = os.Remove(path)
		}
	}
}

// entries is each path a git ls-files --stage listing names, and whether it's
// a submodule.
func entries(staged []string) map[string]bool {
	paths := make(map[string]bool, len(staged))
	for _, entry := range staged {
		meta, path, _ := strings.Cut(entry, "\t")
		paths[path] = strings.HasPrefix(meta, "160000 ")
	}
	return paths
}

// leftovers is the paths to take out of a kept index so that it stages as a
// copy of the repo's own would, in the work tree at top. own and kept are the
// two indexes' entries, and untracked is what git neither tracks nor ignores
// there. A file deleted or ignored since goes, and so does a repo, which git
// add would run git status in. false when the kept index lost what the repo's
// own says of a path: a tracked file that was deleted and is back, or one
// that turned from a file to a repo.
func leftovers(top string, own, kept map[string]bool, untracked []string) (drop []string, ok bool) {
	live := make(map[string]bool, len(untracked))
	for _, path := range untracked {
		live[path] = true
	}
	for path, submodule := range kept {
		if was, tracked := own[path]; tracked {
			if was != submodule {
				return nil, false
			}
			continue
		}
		if submodule || !live[path] {
			drop = append(drop, path)
		}
	}
	for path, submodule := range own {
		if _, held := kept[path]; held {
			continue
		}
		if info, err := os.Lstat(filepath.Join(top, path)); err == nil && info.IsDir() == submodule {
			return nil, false
		}
	}
	return drop, true
}
