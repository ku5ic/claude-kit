package git

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"syscall"
)

// discoveryVars change where git looks for a repo.
var discoveryVars = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_CEILING_DIRECTORIES", "GIT_DISCOVERY_ACROSS_FILESYSTEM"}

var (
	headRef = regexp.MustCompile(`^(?:ref:\s*refs/|[0-9a-f]{40}(?:[0-9a-f]{24})?\s*$)`)
	// plainCore is a config line that leaves the work tree where .git is.
	plainCore = regexp.MustCompile(`(?im)^\s*(?:bare\s*=\s*false|repositoryformatversion\s*=\s*[01])\s*$`)
	// movesTop is a setting that can move the work tree, or make git refuse
	// the repo.
	movesTop = regexp.MustCompile(`(?i)worktree|bare|repositoryformatversion|extensions`)
)

// envSets is whether the environment sets any of names, empty included.
func envSets(names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { _, set := os.LookupEnv(name); return set })
}

// walkTop is the root of the work tree holding dir, "" outside one, found as
// git finds it but with no process started. sure is false for anything but
// a plain .git folder of the user's own, where git has to answer: a linked
// worktree, a submodule, a bare repo, a setting that moves the work tree,
// an owner git distrusts, or another filesystem.
func walkTop(dir string) (top string, sure bool) {
	if envSets(discoveryVars...) {
		return "", false
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	start, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", false
	}
	from, err := os.Stat(start)
	if err != nil || !from.IsDir() {
		return "", false
	}
	for at := start; ; at = filepath.Dir(at) {
		if _, err := os.Lstat(filepath.Join(at, "HEAD")); !errors.Is(err, fs.ErrNotExist) {
			return "", false // at may be a repo's own folder
		}
		switch _, err := os.Lstat(filepath.Join(at, ".git")); {
		case err == nil:
			return at, plainRepo(at, from) && spelled(at)
		case !errors.Is(err, fs.ErrNotExist):
			return "", false
		case at == filepath.Dir(at):
			return "", true
		}
	}
}

// plainRepo is whether top's .git is a whole repo folder git trusts, on the
// filesystem of from, with no setting that moves its work tree.
func plainRepo(top string, from fs.FileInfo) bool {
	dotGit := filepath.Join(top, ".git")
	for _, path := range []string{top, dotGit, filepath.Join(dotGit, "objects"), filepath.Join(dotGit, "refs")} {
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() || !trusted(info, from) {
			return false
		}
	}
	head, err := os.ReadFile(filepath.Join(dotGit, "HEAD"))
	if err != nil || !headRef.Match(head) {
		return false
	}
	if _, err := os.Lstat(filepath.Join(dotGit, "commondir")); !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	config, err := os.ReadFile(filepath.Join(dotGit, "config"))
	return (err == nil || errors.Is(err, fs.ErrNotExist)) && !movesTop.Match(plainCore.ReplaceAll(config, nil))
}

// trusted is whether the user owns info's folder and it's on from's
// filesystem.
func trusted(info, from fs.FileInfo) bool {
	a, ok := info.Sys().(*syscall.Stat_t)
	b, fromOK := from.Sys().(*syscall.Stat_t)
	return ok && fromOK && a.Dev == b.Dev && int(a.Uid) == os.Geteuid()
}

// spelled is whether path is spelled as the disk has it. macOS finds a
// folder in any letter case, and git prints the disk's.
func spelled(path string) bool {
	for path != filepath.Dir(path) {
		parent, err := os.Open(filepath.Dir(path))
		if err != nil {
			return false
		}
		names, err := parent.Readdirnames(-1)
		_ = parent.Close()
		if err != nil || !slices.Contains(names, filepath.Base(path)) {
			return false
		}
		path = filepath.Dir(path)
	}
	return true
}
