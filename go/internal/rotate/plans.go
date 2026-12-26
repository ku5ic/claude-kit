package rotate

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/planfile"
)

// planDays is how long a finished plan is kept, whatever scratch_days says.
const planDays = 14

// prunePlans deletes the finished plans past planDays from the .claude/plans
// beside scratch, a registered dir. A linked folder is left alone, and so is
// a config folder's own, which every project shares.
func (r *rotator) prunePlans(scratch, home string) {
	claude := filepath.Dir(scratch)
	dir := filepath.Join(claude, "plans")
	if filepath.Base(claude) != ".claude" || !fsx.IsDir(dir) || fsx.IsLink(dir) ||
		sameDir(dir, r.shared) || sameDir(dir, filepath.Join(home, ".claude", "plans")) {
		return
	}
	gone := slices.DeleteFunc(r.finishedPlans(dir), func(path string) bool { return !r.dryRun && os.Remove(path) != nil })
	r.record(gone)
	fmt.Fprintf(r.stdout, "scratch-rotate: %s %d finished plan(s) older than %dd from %s\n", r.pruned, len(gone), planDays, dir)
}

// finishedPlans is each .md file directly in dir that is past planDays, has
// every box ticked, is named by no open plan there, and isn't tracked by git.
// None when git or a plan there can't be read: either could be the reason to
// keep one.
func (r *rotator) finishedPlans(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var finished []string
	var open strings.Builder
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		data, err := fsx.ReadRegular(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil
		}
		info, err := entry.Info()
		switch {
		case planfile.Unfinished(data):
			open.Write(data)
		case err == nil && info.Mode().IsRegular() && cache.Older(info.ModTime(), planDays, r.now) && planfile.Done().Match(planfile.Steps(data)):
			finished = append(finished, entry.Name())
		}
	}
	finished = slices.DeleteFunc(finished, func(name string) bool {
		return strings.Contains(open.String(), strings.TrimSuffix(name, ".md"))
	})
	if len(finished) == 0 {
		return nil
	}
	untracked, err := git.Untracked(dir)
	if err != nil {
		return nil
	}
	var paths []string
	for _, name := range finished {
		if slices.Contains(untracked, name) {
			paths = append(paths, filepath.Join(dir, name))
		}
	}
	return paths
}

// sameDir is whether a and b are one folder on disk, however each is spelled.
func sameDir(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}
