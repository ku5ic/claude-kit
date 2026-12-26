// Package git runs git. Every git call in the kit goes through it, so how
// git is invoked, and how long it may take, has one owner.
package git

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/proc"
)

// Timeout bounds every git call: a lock or a hung remote must not hang a
// hook. A hook's own deadline, SetDeadline, cuts it shorter.
const Timeout = 30 * time.Second

// Command is git with args, run in dir ("" is the working directory).
// Optional locks are off: a status refreshing the index would hold
// index.lock against the user's own git add or commit. A worktree git diff
// refreshes it anyway; read that diff with diff-files. core.fsmonitor is
// off: a repo's own config can set it to a program, which git would run.
func Command(dir string, args ...string) *proc.Cmd {
	args = append([]string{"-c", "core.fsmonitor=false"}, args...)
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := proc.Command(budget(), "git", args...)
	cmd.Env = append(cmd.Environ(), "GIT_OPTIONAL_LOCKS=0")
	return cmd
}

// Output is git's stdout, as written.
func Output(dir string, args ...string) (string, error) {
	out, err := Command(dir, args...).Output()
	return string(out), err
}

// Line is git's stdout without surrounding whitespace.
func Line(dir string, args ...string) (string, error) {
	out, err := Output(dir, args...)
	return strings.TrimSpace(out), err
}

// Lines is git's stdout split into lines, empty ones dropped.
func Lines(dir string, args ...string) ([]string, error) {
	out, err := Output(dir, args...)
	var lines []string
	for line := range strings.Lines(out) {
		if line = strings.TrimRight(line, "\r\n"); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, err
}

// Paths is git's NUL-separated stdout (a -z listing), empty ones dropped.
func Paths(dir string, args ...string) ([]string, error) {
	out, err := Output(dir, args...)
	var paths []string
	for path := range strings.SplitSeq(out, "\x00") {
		if path != "" {
			paths = append(paths, path)
		}
	}
	return paths, err
}

// Files is dir's tracked and untracked-but-not-ignored files matching
// pathspecs (all when none), relative to dir.
func Files(dir string, pathspecs ...string) ([]string, error) {
	return Paths(dir, append([]string{"ls-files", "-z", "--cached", "--others", "--exclude-standard", "--"}, pathspecs...)...)
}

// Ignored is which of paths (absolute, inside dir's repo) git ignores; a
// failure reads as none.
func Ignored(dir string, paths []string) map[string]bool {
	ignored := map[string]bool{}
	if len(paths) == 0 {
		return ignored
	}
	cmd := Command(dir, "check-ignore", "-z", "--stdin")
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	out, _ := cmd.Output() // exit 1 means none ignored
	for path := range strings.SplitSeq(string(out), "\x00") {
		if path != "" {
			ignored[path] = true
		}
	}
	return ignored
}

// Blobs is the content of each blob spec, "<tree>:<path>" as cat-file names
// one, read by a single git process; a spec git can't find has no entry.
// A spec holding a newline, which the batch protocol can't carry, and every
// spec past a failed batch read are read on their own.
func Blobs(dir string, specs []string) map[string]string {
	blobs := map[string]string{}
	var batch []string
	for _, spec := range specs {
		if !strings.Contains(spec, "\n") {
			batch = append(batch, spec)
		} else {
			readBlob(dir, spec, blobs)
		}
	}
	if len(batch) == 0 {
		return blobs
	}
	cmd := Command(dir, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(batch, "\n") + "\n")
	out, err := cmd.Output()
	if err != nil {
		out = nil
	}
	r := bufio.NewReader(bytes.NewReader(out))
	for i, spec := range batch {
		if !readBatched(r, spec, blobs) {
			for _, rest := range batch[i:] {
				readBlob(dir, rest, blobs)
			}
			break
		}
	}
	return blobs
}

// readBlob puts spec's blob in blobs, read by its own git call; a spec git
// can't find gets no entry.
func readBlob(dir, spec string, blobs map[string]string) {
	if out, err := Output(dir, "cat-file", "blob", spec); err == nil {
		blobs[spec] = out
	}
}

// readBatched reads spec's entry from a cat-file --batch output into blobs;
// false when the output ends or breaks before it.
func readBatched(r *bufio.Reader, spec string, blobs map[string]string) bool {
	header, err := r.ReadString('\n')
	if err != nil {
		return false
	}
	if strings.HasSuffix(header, " missing\n") || strings.HasSuffix(header, " ambiguous\n") {
		return true
	}
	// "<oid> <type> <size>", then the content and a newline.
	fields := strings.Fields(header)
	if len(fields) != 3 {
		return false
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil {
		return false
	}
	data := make([]byte, size+1)
	if _, err := io.ReadFull(r, data); err != nil {
		return false
	}
	if fields[1] == "blob" {
		blobs[spec] = string(data[:size])
	}
	return true
}

var toplevels sync.Map // dir -> its work tree's root, "" outside one

// Toplevel is the root of the git work tree holding dir, "" outside one;
// git resolves symlinks, so it's the physical path. Asked once per dir per
// process: a hook asks it from several places.
func Toplevel(dir string) string {
	if top, ok := toplevels.Load(dir); ok {
		return top.(string)
	}
	top, err := Line(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		top = ""
	}
	toplevels.Store(dir, top)
	return top
}

// Branch is the branch checked out in dir's repo, "" on a detached HEAD; it
// errors outside a repo.
func Branch(dir string) (string, error) {
	return Line(dir, "branch", "--show-current")
}

// IsBinary is git's binary heuristic: a NUL byte in the first 8000 bytes.
func IsBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0
}

// Change is one path git status reports: XY its two status letters ("??"
// untracked), Path its path from the repo root, the new one for a rename.
type Change struct{ XY, Path string }

// Status is the working tree's changes in dir's repo, as git status
// --porcelain lists them: an untracked directory is one entry unless
// allUntracked lists its files.
func Status(dir string, allUntracked bool) ([]Change, error) {
	mode := "--untracked-files=normal"
	if allUntracked {
		mode = "--untracked-files=all"
	}
	out, err := Output(dir, "status", "--porcelain", "-z", mode)
	if err != nil {
		return nil, err
	}
	var changes []Change
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		if len(fields[i]) < 4 {
			continue
		}
		c := Change{fields[i][:2], fields[i][3:]}
		if strings.ContainsAny(c.XY, "RC") {
			i++ // the rename's or copy's source follows
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// GitDir is the absolute git dir of the repo holding dir, as git finds it.
func GitDir(dir string) (string, error) {
	return Line(dir, "rev-parse", "--absolute-git-dir")
}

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
// tracked and untracked files alike, ignored ones left out: two snapshots
// are equal only when no such file's content changed. It stages into a
// TempIndex, so only changed files are rehashed.
func Snapshot(dir string) (string, error) {
	index, remove, err := TempIndex(dir)
	if err != nil {
		return "", err
	}
	defer remove()
	if err := OnIndex(Command(dir, "add", "-A", "--", ":/"), index).Run(); err != nil {
		return "", err
	}
	tree, err := OnIndex(Command(dir, "write-tree"), index).Output()
	return strings.TrimSpace(string(tree)), err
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

// Verify reports whether ref names a commit in dir's repo.
func Verify(dir, ref string) bool {
	_, err := Line(dir, "rev-parse", "--verify", "--quiet", ref)
	return err == nil
}

// Base is the base ref for the repository at dir ("" is the working
// directory), as kit git-base finds it: explicit when it resolves, else the
// branch's stackParent, else the upstream unless that's only this branch's
// own push target, else origin/HEAD, else main, master, develop, or trunk.
// False when nothing resolves.
func Base(dir, explicit string) (string, bool) {
	run := func(args ...string) (string, error) { return Line(dir, args...) }
	if explicit != "" && Verify(dir, explicit) {
		return explicit, true
	}
	if parent, ok := stackParent(dir); ok {
		return parent, true
	}
	if upstream, err := run("rev-parse", "--abbrev-ref", "@{upstream}"); err == nil {
		current, _ := run("rev-parse", "--abbrev-ref", "HEAD")
		if branchOf(upstream) != current {
			return upstream, true
		}
	}
	return defaultBranch(dir)
}

// defaultBranch is origin/HEAD, else main, master, develop, or trunk.
func defaultBranch(dir string) (string, bool) {
	if _, err := Line(dir, "symbolic-ref", "refs/remotes/origin/HEAD"); err == nil {
		if resolved, err := Line(dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil && Verify(dir, resolved) {
			return resolved, true
		}
	}
	for _, b := range []string{"main", "master", "develop", "trunk"} {
		if Verify(dir, b) {
			return b, true
		}
	}
	return "", false
}

// stackParent is the branch that gh's own setting for a branch's base
// (branch.<current>.gh-merge-base, gh pr create --help) says the current one
// is stacked on, local or else on origin, while HEAD still builds on it. False
// on a detached HEAD, when the setting names no other branch, or when the
// parent landed: HEAD left it, as after a squash merge and a rebase onto
// main, or the default branch holds it.
func stackParent(dir string) (string, bool) {
	parent, ok := namedParent(dir)
	if !ok {
		return "", false
	}
	if _, err := Line(dir, "merge-base", "--is-ancestor", parent, "HEAD"); err != nil {
		return "", false
	}
	if def, ok := defaultBranch(dir); ok {
		if _, err := Line(dir, "merge-base", "--is-ancestor", parent, def); err == nil {
			return "", false
		}
	}
	return parent, true
}

// namedParent is the branch gh-merge-base names for the current one, local
// or else on origin.
func namedParent(dir string) (string, bool) {
	current, err := Branch(dir)
	if err != nil || current == "" {
		return "", false
	}
	parent, err := Line(dir, "config", "--get", "branch."+current+".gh-merge-base")
	if err != nil || parent == "" || parent == current {
		return "", false
	}
	switch {
	case Verify(dir, "refs/heads/"+parent):
		return parent, true
	case Verify(dir, "refs/remotes/origin/"+parent):
		return "origin/" + parent, true
	}
	return "", false
}

// branchOf is ref with its remote name dropped, ${ref#*/}; no slash leaves
// it whole.
func branchOf(ref string) string {
	if _, rest, found := strings.Cut(ref, "/"); found {
		return rest
	}
	return ref
}

// ForkPoint is the merge base of HEAD and dir's Base, the commit HEAD
// left it at. False when no base resolves, or when that is HEAD on the
// base's own branch, as on a local main whose base is main: HEAD there
// holds the commits this session made. A new branch with no commits yet
// gets HEAD.
func ForkPoint(dir string) (string, bool) {
	base, ok := Base(dir, "")
	if !ok {
		return "", false
	}
	mb, err := Line(dir, "merge-base", base, "HEAD")
	if err != nil {
		return "", false
	}
	head, err := Line(dir, "rev-parse", "HEAD")
	if err != nil {
		return "", false
	}
	if mb != head {
		return mb, true
	}
	current, err := Line(dir, "rev-parse", "--abbrev-ref", "HEAD")
	return mb, err == nil && current != branchOf(base)
}

// deadline is when the running hook's own timeout ends; zero is none. A
// process runs one hook, which sets it once, before any git call.
var deadline time.Time

// SetDeadline makes every later git call end by t, sooner than Timeout when
// t comes first: Claude Code kills a hook at its timeout without a word.
func SetDeadline(t time.Time) { deadline = t }

// Deadline is the time SetDeadline set; zero is none.
func Deadline() time.Time { return deadline }

// budget is how long the next git call may take.
func budget() time.Duration {
	if deadline.IsZero() {
		return Timeout
	}
	return min(Timeout, time.Until(deadline))
}
