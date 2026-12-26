// Package scratchdir makes the directory temporary files go to. Finding its
// path is project.ScratchDir.
package scratchdir

import (
	"context"
	"os"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/rotate"
)

// Make creates cwd's scratch directory and returns it. A project's own is
// registered in scratch-registry.txt, so `kit scratch-rotate`'s cwd-less run
// can prune it. A registry it can't write, as in a sandbox that keeps Bash
// out of the config dir, leaves the dir unregistered and still returns it.
func Make(paths config.Paths, cwd string) (string, error) {
	dir := project.ScratchDir(paths, cwd)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if dir != paths.ScratchHome() {
		_ = rotate.Register(context.Background(), paths, dir)
	}
	return dir, nil
}
