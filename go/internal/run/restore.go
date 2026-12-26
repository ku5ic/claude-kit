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
// created) is left. It returns the paths it restored. Git LFS may download one
// here with a program the repo names, since a restore point exists only once
// a check of the repo's own ran.
func Restore(root string, m enforce.Mark) ([]string, error) {
	if m.Ref == "" || !git.Verify(root, m.Ref) {
		return nil, ErrNoRestorePoint
	}
	held, err := git.Paths(root, append([]string{"--literal-pathspecs", "ls-tree", "-r", "-z", "--name-only", m.Ref, "--"}, m.Paths...)...)
	if err != nil || len(held) == 0 {
		return nil, err
	}
	cmd, err := git.Safe(root, append([]string{"--literal-pathspecs", "restore", "--source=" + m.Ref, "--worktree", "--overlay", "--"}, held...)...)
	if err != nil {
		return nil, err
	}
	return held, cmd.Run()
}
