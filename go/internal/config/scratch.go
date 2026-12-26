package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// IsScratch is true for a path in, or at, a project's .claude/scratch, the
// home scratch, which $CLAUDE_CONFIG_DIR can move, or this user's Claude
// Code session scratchpad. Any other directory named scratch is project
// code and gets every check.
func (p Paths) IsScratch(path string) bool {
	_, ok := p.ScratchRoot(path)
	return ok
}

// ScratchRoot is the scratch directory path is in or at, as IsScratch finds
// it, written as path writes it.
func (p Paths) ScratchRoot(path string) (string, bool) {
	clean := filepath.Clean(path)
	if fsx.Within(p.ScratchHome(), clean) {
		return p.ScratchHome(), true
	}
	if i := strings.Index(clean+"/", "/.claude/scratch/"); i >= 0 {
		return clean[:i+len("/.claude/scratch")], true
	}
	if m := sessionScratchpad.FindString(clean); m != "" {
		return strings.TrimSuffix(m, "/"), true
	}
	return "", false
}

// ScratchLinked is whether a symlink sits at dir, a project's scratch, or at
// the .claude holding it. A clone can carry either one, leading to the user's
// own files.
func ScratchLinked(dir string) bool {
	return fsx.IsLink(dir) || fsx.IsLink(filepath.Dir(dir))
}

// sessionScratchpad is the throwaway folder Claude Code gives each session,
// /tmp/claude-<uid>/<project>/<session>/scratchpad, as macOS's /private/tmp
// too.
var sessionScratchpad = regexp.MustCompile(fmt.Sprintf(`^(?:/private)?/tmp/claude-%d/[^/]+/[^/]+/scratchpad(?:/|$)`, os.Getuid()))
