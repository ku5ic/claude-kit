package run

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/enforce"
	"github.com/ku5ic/claude-kit/go/internal/git"
)

// refPrefix holds the restore points: each a RawSnapshot of the work tree as a
// full-gate run found it, named by when, in nanoseconds.
const refPrefix = "refs/kit/gates/"

// keepDays is how long a restore point lives.
const keepDays = 30

// keep stores tree as a restore point in root's repo; "" when git can't.
func keep(root, tree string, now time.Time) string {
	ref := refPrefix + strconv.FormatInt(now.UnixNano(), 10)
	cmd, err := git.Safe(root, "update-ref", ref, tree)
	if err != nil || cmd.Run() != nil {
		return ""
	}
	return ref
}

// PruneRestorePoints deletes root's restore points older than keepDays.
func PruneRestorePoints(root string, now time.Time) {
	refs, _ := git.Lines(root, "for-each-ref", "--format=%(refname)", refPrefix)
	var deletes strings.Builder
	for _, ref := range refs {
		nanos, err := strconv.ParseInt(strings.TrimPrefix(ref, refPrefix), 10, 64)
		if err == nil && cache.Older(time.Unix(0, nanos), keepDays, now) {
			deletes.WriteString("delete " + ref + "\n")
		}
	}
	if deletes.Len() > 0 {
		cmd, err := git.Safe(root, "update-ref", "--stdin")
		if err != nil {
			return
		}
		cmd.Stdin = strings.NewReader(deletes.String())
		_ = cmd.Run()
	}
}

// ErrNoRestorePoint is Restore's error for a mark whose restore point is
// gone: a mark lives until it's reset, and a restore point keepDays.
var ErrNoRestorePoint = errors.New("its restore point is gone")

// Restore puts m's paths back in root's work tree as its restore point
// holds them, the index untouched; a path it doesn't hold (a file the gate
// created) is left. It returns the paths it restored, and those it can't, whose
// filter is off, so the restore point has only their hash. Git LFS may download one
// here with a program the repo names, since a restore point exists only once
// a check of the repo's own ran.
func Restore(root string, m enforce.Mark) (restored, withheld []string, err error) {
	if m.Ref == "" || !git.Verify(root, m.Ref) {
		return nil, nil, ErrNoRestorePoint
	}
	held, err := git.Paths(root, append([]string{"--literal-pathspecs", "ls-tree", "-r", "-z", "--name-only", m.Ref, "--"}, m.Paths...)...)
	if err != nil {
		return nil, nil, err
	}
	specs := make([]string, len(held))
	for i, path := range held {
		specs[i] = m.Ref + ":" + path
	}
	blobs := git.Blobs(root, specs)
	for i, path := range held {
		if git.Withheld(blobs[specs[i]]) {
			withheld = append(withheld, path)
		} else {
			restored = append(restored, path)
		}
	}
	if len(restored) == 0 {
		return nil, withheld, nil
	}
	cmd, err := git.Safe(root, append([]string{"--literal-pathspecs", "restore", "--source=" + m.Ref, "--worktree", "--overlay", "--"}, restored...)...)
	if err != nil {
		return nil, withheld, err
	}
	return restored, withheld, cmd.Run()
}
