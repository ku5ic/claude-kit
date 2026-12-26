package hooks

import (
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/design"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
)

// GuardTokens blocks an edit of a UI file that uses a design token the
// project doesn't define: a var() with no fallback, or a Tailwind color
// shade outside the palette and the project's theme.
// PreToolUse for Edit, Write, and MultiEdit, inside guard-dispatch.
func GuardTokens(h *hook.Hook) error {
	c, err := contentChange(h, func(h *hook.Hook, _ string) bool { return !h.RuleDisabled("ui-undefined-token") })
	if c == nil {
		return err
	}
	undefined := design.UndefinedTokens(h.Paths.CacheDir(), c.path, c.before, c.after)
	if len(undefined) == 0 {
		return nil
	}
	return h.Block("this edit uses "+strings.Join(undefined, ", ")+", which the project never defines\n"+
		layout.KV("do", "use a token the project's CSS or @theme sets, or define it there first"), "ui-undefined-token")
}
