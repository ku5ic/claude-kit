// Package rotate is scratch-rotate: it prunes scratch artifacts past a
// retention window, and finished plans past their own.
//
// The project tier deletes files of any extension at any depth, so every
// scratch-registry.txt line is validated before anything under it is
// touched: absolute, under $HOME, a real directory named exactly scratch,
// neither it nor its parent a symlink, not a repo. A single bad line would otherwise mean
// unrecoverable mass deletion. Every deleted path goes to the rotate log.
package rotate

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
)

// Run is `kit scratch-rotate [days] [--dry-run]`; it returns the exit status.
// Registry entries must sit under home.
func Run(paths config.Paths, home string, n int, dryRun bool, stdout, stderr io.Writer) int {
	r := newRotator(paths, dryRun, stdout, stderr)
	r.pruneScratch(paths.ScratchHome(), n)
	for _, d := range cache.Dirs {
		if dir := filepath.Join(paths.CacheDir(), d.Name); d.Days != cache.Forever && fsx.IsDir(dir) {
			fmt.Fprintf(stdout, "scratch-rotate: %s %d %s older than %dd from %s\n", r.pruned, r.pruneState(dir, d.Days), d.What, d.Days, dir)
		}
	}
	r.registry(context.Background(), paths.ScratchRegistry(), home, n)
	return 0
}

func newRotator(paths config.Paths, dryRun bool, stdout, stderr io.Writer) *rotator {
	r := &rotator{now: time.Now(), dryRun: dryRun, log: rotateLog(paths), verb: "deleted", pruned: "pruned", shared: paths.PlansHome(), stdout: stdout, stderr: stderr}
	if dryRun {
		r.verb, r.pruned = "would-delete", "would prune"
	}
	return r
}

// pruneState deletes what's expired in dir, a state dir, records it in the
// rotate log, and returns how much went.
func (r *rotator) pruneState(dir string, days int) int {
	expired := slices.DeleteFunc(cache.Expired(dir, days, r.now), func(path string) bool { return !r.dryRun && os.RemoveAll(path) != nil })
	r.record(expired)
	return len(expired)
}

// pruneScratch prunes the files in scratch, the scratch home or a project
// scratch dir, older than n days, and the folders that leaves empty.
func (r *rotator) pruneScratch(scratch string, n int) {
	if fsx.IsDir(scratch) {
		files, checkouts, folders := r.prune(scratch, n)
		r.emptyFolders(folders, n, slices.Concat(files, checkouts))
		fmt.Fprintf(r.stdout, "scratch-rotate: %s %d artifact(s) older than %dd from %s\n", r.pruned, len(files), n, scratch)
	}
}

// logLines caps the rotate log. It's no JSONL log, which log_max_lines caps.
const logLines = 10_000

func rotateLog(paths config.Paths) string { return filepath.Join(paths.LogDir(), "scratch-rotate.log") }

func dailyStamp(paths config.Paths) string {
	return filepath.Join(paths.CacheDir(), "scratch-rotate.stamp")
}

// Daily prunes the scratch home and every registered project's scratch at
// most once a day, past days, and each project's finished plans, printing
// nothing; the rotate log lists what went. The cache dirs are cache.Prune's,
// run every session.
func Daily(paths config.Paths, home string, days int, now time.Time) {
	stamp := dailyStamp(paths)
	if !due(stamp, now) {
		return
	}
	// Stamped first: a walk the hook's timeout kills waits a day, not a session.
	_ = os.MkdirAll(paths.CacheDir(), 0o755)
	_ = os.WriteFile(stamp, []byte(now.UTC().Format(time.RFC3339)+"\n"), 0o644)
	r := newRotator(paths, false, io.Discard, io.Discard)
	r.pruneScratch(paths.ScratchHome(), days)
	r.registry(context.Background(), paths.ScratchRegistry(), home, days)
}

// due is whether the run stamp records is more than a day before now.
func due(stamp string, now time.Time) bool {
	data, err := os.ReadFile(stamp)
	if err != nil {
		return true
	}
	last, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	return err != nil || last.After(now) || cache.Older(last, 1, now)
}

// registry prunes every project scratch dir the registry lists by age
// alone (project scratch holds test artifacts and POC files of any
// extension) and the finished plans beside it, dropping entries whose
// directory is gone.
func (r *rotator) registry(ctx context.Context, registry, home string, n int) {
	data, err := os.ReadFile(registry)
	if err != nil {
		return
	}
	dropping := "dropping"
	if r.dryRun {
		dropping = "would drop"
	}
	var keep, stale []string
	for _, dir := range registered(data) {
		switch {
		case !fsx.IsDir(dir):
			stale = append(stale, dir)
		case !validScratchDir(dir, home):
			fmt.Fprintf(r.stderr, "scratch-rotate: REFUSING registry entry %s (not a plain scratch/ dir under $HOME)\n", dir)
			keep = append(keep, dir)
		default:
			r.pruneScratch(dir, n)
			r.prunePlans(dir, home)
			keep = append(keep, dir)
		}
	}
	dropped := func() {
		for _, dir := range stale {
			fmt.Fprintf(r.stdout, "scratch-rotate: %s stale registry entry %s (directory no longer exists)\n", dropping, dir)
		}
	}
	if r.dryRun {
		dropped()
		return
	}
	unlock, err := lockRegistry(ctx, registry)
	if err != nil {
		fmt.Fprintf(r.stderr, "scratch-rotate: left %s as it was, the next run rewrites it: %v\n", registry, err)
		return
	}
	defer unlock()
	now, err := os.ReadFile(registry)
	if err == nil {
		err = writeLines(registry, withAddedSince(registered(data), registered(now), keep))
	}
	if err != nil {
		fmt.Fprintf(r.stderr, "scratch-rotate: can't rewrite %s: %v\n", registry, err)
		return
	}
	dropped()
}

type rotator struct {
	now    time.Time
	dryRun bool
	verb   string // the rotate log's word for a delete
	pruned string // the output's
	log    string
	shared string // the plans folder every project shares
	stdout io.Writer
	stderr io.Writer
}

// removeWorktree deletes a linked worktree in scratch whatever it holds:
// scratch is throwaway. git removes it, a second --force taking a locked
// one, so its repo forgets it; when git can't, the folder goes anyway.
func (r *rotator) removeWorktree(wt string) error {
	if r.dryRun {
		return nil
	}
	if git.Command(wt, "worktree", "remove", "--force", "--force", wt).Run() == nil {
		return nil
	}
	return os.RemoveAll(wt)
}

// folder is a folder under a pruned dir and its mtime before the prune:
// deleting a file inside sets it to now.
type folder struct {
	path string
	mod  time.Time
}

// prune deletes the regular files and symlinks under dir whose
// modification is more than days whole days old, records each in the
// rotate log, and returns them with the folders under dir, parents before
// children. It never deletes part of a nested git checkout, which would
// corrupt it: removeCheckout takes one whole once its newest entry is past
// checkoutDays, and it's returned in checkouts, not files.
func (r *rotator) prune(dir string, days int) (files, checkouts []string, folders []folder) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return nil
		}
		if d.IsDir() {
			if isCheckout(path) {
				if r.removeCheckout(path, checkoutDays(dir, path, days)) {
					checkouts = append(checkouts, path)
				}
				return filepath.SkipDir
			}
			if info, err := d.Info(); err == nil {
				folders = append(folders, folder{path, info.ModTime()})
			}
			return nil
		}
		if r.pruneFile(path, d, days) {
			files = append(files, path)
		}
		return nil
	})
	r.record(files)
	return files, checkouts, folders
}

// pruneFile deletes the regular file or symlink at path when it is more
// than days whole days old, and reports whether it went (would go, on a
// dry run).
func (r *rotator) pruneFile(path string, d fs.DirEntry, days int) bool {
	if !d.Type().IsRegular() && d.Type()&fs.ModeSymlink == 0 {
		return false
	}
	info, err := d.Info()
	if err != nil || !cache.Older(info.ModTime(), days, r.now) {
		return false
	}
	return r.dryRun || os.Remove(path) == nil
}

// reviewDays is the most a review-* checkout directly under a pruned dir
// keeps: a review that ended without cleaning up leaves one behind.
const reviewDays = 1

// checkoutDays is the window for the checkout at path under dir: days, at
// most reviewDays for a review-* one directly under dir.
func checkoutDays(dir, path string, days int) int {
	if filepath.Dir(path) == dir && strings.HasPrefix(filepath.Base(path), "review-") {
		return min(days, reviewDays)
	}
	return days
}

// removeCheckout deletes a nested checkout whose newest entry is more than
// days old, and reports whether it went (would go, on a dry run), with a
// line of its own naming its window, and in the rotate log. A linked
// worktree goes through removeWorktree; a repo of its own goes whole.
func (r *rotator) removeCheckout(path string, days int) bool {
	if changedWithin(path, days, r.now) {
		return false
	}
	if fsx.IsFile(filepath.Join(path, ".git")) {
		if err := r.removeWorktree(path); err != nil {
			fmt.Fprintf(r.stderr, "scratch-rotate: can't remove worktree %s: %v\n", path, err)
			return false
		}
	} else if !r.dryRun {
		if err := os.RemoveAll(path); err != nil {
			fmt.Fprintf(r.stderr, "scratch-rotate: can't remove checkout %s: %v\n", path, err)
			return false
		}
	}
	fmt.Fprintf(r.stdout, "scratch-rotate: %s checkout older than %dd %s\n", r.verb, days, path)
	r.record([]string{path})
	return true
}

// changedWithin is true when anything under dir, dir included, was modified
// within days of now, symlinks read as links. The walk stops at the first.
func changedWithin(dir string, days int, now time.Time) bool {
	changed := false
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if info, err := d.Info(); err == nil && !cache.Older(info.ModTime(), days, now) {
			changed = true
			return fs.SkipAll
		}
		return nil
	})
	return changed
}

// emptyFolders deletes, deepest first, each of folders past days by its
// mtime before the prune that holds nothing but what this run removed
// (would remove, on a dry run), and records each in the rotate log.
func (r *rotator) emptyFolders(folders []folder, days int, removed []string) {
	gone := map[string]bool{}
	for _, p := range removed {
		gone[p] = true
	}
	var deleted []string
	for _, f := range slices.Backward(folders) {
		if !cache.Older(f.mod, days, r.now) {
			continue
		}
		entries, err := os.ReadDir(f.path)
		if err != nil || slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return !gone[filepath.Join(f.path, e.Name())] }) {
			continue
		}
		// os.Remove refuses a folder that isn't empty: the last guard.
		if !r.dryRun && os.Remove(f.path) != nil {
			continue
		}
		gone[f.path] = true
		deleted = append(deleted, f.path)
	}
	r.record(deleted)
}

// record appends each deleted path to the rotate log.
func (r *rotator) record(paths []string) {
	if len(paths) == 0 {
		return
	}
	prefix := r.now.UTC().Format(kitlog.TimeLayout) + " " + r.verb + " "
	var lines strings.Builder
	for _, p := range paths {
		lines.WriteString(prefix + p + "\n")
	}
	_ = kitlog.Append(r.log, []byte(lines.String()), logLines)
}

// isCheckout reports whether dir is a git checkout: a repo or a worktree.
func isCheckout(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

// validScratchDir treats a registry line as untrusted: absolute, clean (a
// ".." or a trailing slash would hide what a check below looks for),
// under home, named exactly scratch, a real directory, and not a
// repository, with no symlink there (config.ScratchLinked). Under home is
// judged with links resolved, so one further up can't lead out of it.
func validScratchDir(dir, home string) bool {
	if !filepath.IsAbs(dir) || dir != filepath.Clean(dir) || home == "" || !underHome(dir, home) || filepath.Base(dir) != "scratch" {
		return false
	}
	resolved, err := filepath.EvalSymlinks(dir)
	realHome, homeErr := filepath.EvalSymlinks(home)
	if err != nil || homeErr != nil || !strings.HasPrefix(resolved, realHome+"/") {
		return false
	}
	if !fsx.IsDir(dir) || config.ScratchLinked(dir) {
		return false
	}
	_, err = os.Lstat(filepath.Join(dir, ".git"))
	return os.IsNotExist(err)
}

// underHome is whether dir is under home, as $HOME spells it or as it
// resolves: project.Root returns a physical path.
func underHome(dir, home string) bool {
	if strings.HasPrefix(dir, home+"/") {
		return true
	}
	realHome, err := filepath.EvalSymlinks(home)
	return err == nil && strings.HasPrefix(dir, realHome+"/")
}

// registered is the scratch dirs a registry's data lists, one per line.
func registered(data []byte) []string {
	return slices.DeleteFunc(strings.Split(string(data), "\n"), func(dir string) bool { return dir == "" })
}

// Register adds a project scratch dir to the registry, once, so the
// cwd-less run can prune it. This package owns the registry: Register adds
// to it and registry rewrites it. A dir validScratchDir refuses, as it
// would on every run, is skipped, so dir must already exist.
func Register(ctx context.Context, paths config.Paths, dir string) error {
	if home, err := os.UserHomeDir(); err != nil || !validScratchDir(dir, home) {
		return nil
	}
	registry := paths.ScratchRegistry()
	unlock, err := lockRegistry(ctx, registry)
	if err != nil {
		return err
	}
	defer unlock()
	data, err := os.ReadFile(registry)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if slices.Contains(registered(data), dir) {
		return nil
	}
	return fsx.Append(registry, []byte(dir+"\n"))
}

// registryWait bounds how long a registry writer waits for another.
const registryWait = 2 * time.Second

// lockRegistry takes the lock every registry writer shares, waiting at
// most registryWait.
func lockRegistry(ctx context.Context, registry string) (unlock func(), err error) {
	ctx, cancel := context.WithTimeout(ctx, registryWait)
	defer cancel()
	return cache.Lock(ctx, registryLock(registry))
}

// registryLock is the lock file beside the registry.
func registryLock(registry string) string { return registry + ".lock" }

// writeLines replaces path atomically with lines, one per line.
func writeLines(path string, lines []string) error {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return fsx.WriteAtomic(path, []byte(b.String()), 0o600)
}

// Clean is `kit clean [--yes]`: it removes the kit's own state, for an
// uninstall, and with no --yes only lists it. Each path is named, never a
// whole folder the kit shares with Claude Code (~/.claude/cache, logs).
// Project scratch folders sit in their repos, so they're listed for the
// user to delete, never removed; --yes drops the registry that names them.
func Clean(paths config.Paths, yes bool, stdout io.Writer) int {
	owned := slices.Grow([]string{paths.ScratchRegistry(), registryLock(paths.ScratchRegistry()), rotateLog(paths), paths.ConfigCache(), dailyStamp(paths), paths.ScratchHome()},
		len(kitlog.Logs)+len(cache.Dirs))
	for _, name := range kitlog.Logs {
		owned = append(owned, paths.LogFile(name))
	}
	for _, d := range cache.Dirs {
		owned = append(owned, filepath.Join(paths.CacheDir(), d.Name))
	}
	projects, _ := os.ReadFile(paths.ScratchRegistry())
	code, found := 0, 0
	for _, p := range owned {
		if _, err := os.Lstat(p); err != nil {
			continue
		}
		found++
		if !yes {
			fmt.Fprintln(stdout, "would remove", p)
		} else if err := os.RemoveAll(p); err != nil {
			fmt.Fprintf(stdout, "clean: %v\n", err)
			code = 1
		} else {
			fmt.Fprintln(stdout, "removed", p)
		}
	}
	for _, dir := range registered(projects) {
		if fsx.IsDir(dir) {
			fmt.Fprintf(stdout, "left in its repo, delete it yourself: %s\n", dir)
		}
	}
	if found == 0 {
		fmt.Fprintln(stdout, "kit clean: nothing to remove")
	} else if !yes {
		fmt.Fprintln(stdout, "kit clean --yes removes them")
	}
	return code
}

// withAddedSince is keep plus the registry lines in after that before
// lacked: a project registered while the walk ran.
func withAddedSince(before, after, keep []string) []string {
	for _, dir := range after {
		if !slices.Contains(before, dir) && !slices.Contains(keep, dir) {
			keep = append(keep, dir)
		}
	}
	return keep
}
