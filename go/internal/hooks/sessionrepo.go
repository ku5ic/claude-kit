package hooks

import (
	"os"
	"slices"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// saveSessionStart records the folder the session started in, once: a resume
// or a compaction reports the cwd a later cd moved to.
func saveSessionStart(h *hook.Hook) {
	file := h.Paths.SessionFile(cache.SessionStart, h.Payload.SessionID())
	if file == "" || fsx.IsFile(file) {
		return
	}
	_ = fsx.WriteAtomic(file, []byte(fsx.PhysicalPath(h.Payload.Cwd())), 0o600)
}

// inSessionRepo is whether dir, physical, is in the repo the session started
// in, or one of its linked worktrees; for a session started outside git, in
// that folder and outside git too. With no start on record, the payload's cwd
// stands in.
func inSessionRepo(h *hook.Hook, dir string) bool {
	start := fsx.PhysicalPath(h.Payload.Cwd())
	if file := h.Paths.SessionFile(cache.SessionStart, h.Payload.SessionID()); file != "" {
		if data, err := os.ReadFile(file); err == nil {
			start = string(data)
		}
	}
	// By where .git sits, since a repo's core.worktree can name any folder.
	top, own := fsx.RepoRoot(dir), fsx.RepoRoot(start)
	if own == "" {
		return top == "" && fsx.Within(start, dir)
	}
	return top == own || top != "" && slices.Contains(git.Worktrees(own), top)
}
