// Package git runs git. Every git call in the kit goes through it, so how
// git is invoked, and how long it may take, has one owner.
package git

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/proc"
)

// Timeout bounds every git call but ReadOnlyFor's: a lock or a hung remote
// must not hang a hook. A hook's own deadline, SetDeadline, cuts it shorter.
const Timeout = 30 * time.Second

// Command is git with args, run in dir ("" is the working directory).
// Optional locks are off: a status refreshing the index would hold
// index.lock against the user's own git add or commit. A worktree git diff
// refreshes it anyway; read that diff with diff-files. core.fsmonitor is
// off: a repo's own config can set it to a program, which git would run. It
// also names the program that fetches what a partial clone lacks, so a
// missing object fails the call.
func Command(dir string, args ...string) *proc.Cmd { return command(Timeout, dir, args) }

// command is Command, killed after limit.
func command(limit time.Duration, dir string, args []string) *proc.Cmd {
	args = append([]string{"-c", "core.fsmonitor=false"}, args...)
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := proc.Command(budget(limit), "git", args...)
	cmd.Env = append(cmd.Environ(), "GIT_OPTIONAL_LOCKS=0", NoLazyFetch)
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
	return lines(out), err
}

// lines is out split into lines, empty ones dropped.
func lines(out string) []string {
	var split []string
	for line := range strings.Lines(out) {
		if line = strings.TrimRight(line, "\r\n"); line != "" {
			split = append(split, line)
		}
	}
	return split
}

// Paths is git's NUL-separated stdout (a -z listing), empty ones dropped.
func Paths(dir string, args ...string) ([]string, error) { return paths(Command(dir, args...)) }

// paths is cmd's NUL-separated stdout, empty ones dropped.
func paths(cmd *proc.Cmd) ([]string, error) {
	out, err := cmd.Output()
	var split []string
	for path := range strings.SplitSeq(string(out), "\x00") {
		if path != "" {
			split = append(split, path)
		}
	}
	return split, err
}

// Files is dir's tracked and untracked-but-not-ignored files matching
// pathspecs (all when none), relative to dir.
func Files(dir string, pathspecs ...string) ([]string, error) {
	return Paths(dir, append([]string{"ls-files", "-z", "--cached", "--others", "--exclude-standard", "--"}, pathspecs...)...)
}

// Untracked is the files under dir its repo doesn't track, ignored ones too,
// relative to dir. It fails when no repo holds dir, and when the environment,
// as a git hook's does, names a repo or index that may be another's.
func Untracked(dir string) ([]string, error) {
	if envSets(discoveryVars...) || envSets("GIT_INDEX_FILE") {
		return nil, errors.New("the environment names the repo or index git reads")
	}
	return Paths(dir, "ls-files", "-z", "--others")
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
// git resolves symlinks, so it's the physical path. git itself is asked only
// where walkTop isn't sure. Found once per dir per process: a hook asks it
// from several places.
func Toplevel(dir string) string {
	if top, ok := toplevels.Load(dir); ok {
		return top.(string)
	}
	top, sure := walkTop(dir)
	if !sure {
		var err error
		if top, err = Line(dir, "rev-parse", "--show-toplevel"); err != nil {
			top = ""
		}
	}
	toplevels.Store(dir, top)
	return top
}

// Locate is the repo root holding file, a path from the current folder, and
// file's path from that root. A link in its folder is followed, one at file
// isn't.
func Locate(file string) (root, rel string, err error) {
	if !fsx.IsFile(file) {
		return "", "", fmt.Errorf("no such file: %s", file)
	}
	// Absolute before physical: a relative dir stays relative to cwd, not
	// the repo root the rel path below is cut from.
	dir, err := filepath.Abs(filepath.Dir(file))
	if err != nil {
		return "", "", err
	}
	dir = fsx.PhysicalPath(dir)
	if root = Toplevel(dir); root == "" {
		return "", "", errors.New("not inside a git repository")
	}
	return root, fsx.Rel(root, filepath.Join(dir, filepath.Base(file))), nil
}

// Worktrees is the physical path of each work tree of dir's repo, as the repo
// lists them: a folder whose .git file only points at the repo isn't one.
func Worktrees(dir string) []string {
	lines, _ := Lines(dir, "worktree", "list", "--porcelain")
	var trees []string
	for _, line := range lines {
		if path, ok := strings.CutPrefix(line, "worktree "); ok {
			trees = append(trees, fsx.PhysicalPath(path))
		}
	}
	return trees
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
// allUntracked lists its files, and an edit inside a submodule is none.
func Status(dir string, allUntracked bool) ([]Change, error) {
	mode := "--untracked-files=normal"
	if allUntracked {
		mode = "--untracked-files=all"
	}
	out, err := Read(dir, "status", "--porcelain", "-z", mode)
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
// Like Toplevel, it asks git only where walkTop isn't sure.
func GitDir(dir string) (string, error) {
	if top, sure := walkTop(dir); sure && top != "" {
		return filepath.Join(top, ".git"), nil
	}
	return Line(dir, "rev-parse", "--absolute-git-dir")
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

// SetDeadline makes every later git call end by t, sooner than its limit when
// t comes first: Claude Code kills a hook at its timeout without a word.
func SetDeadline(t time.Time) { deadline = t }

// Deadline is the time SetDeadline set; zero is none.
func Deadline() time.Time { return deadline }

// budget is limit, cut to what's left before the deadline.
func budget(limit time.Duration) time.Duration {
	if deadline.IsZero() {
		return limit
	}
	return min(limit, time.Until(deadline))
}
