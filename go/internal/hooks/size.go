package hooks

import (
	"fmt"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/md"
)

// CheckSize sends back a deliverable whose prose runs over its kind's
// kit.yml size_budgets entry, fenced code excluded, once per destination,
// so its rewrite goes through. It needs no model run, so it goes before
// verify-claims in each dispatcher. It measures:
//   - the plan, at PreToolUse for ExitPlanMode
//   - a subagent's report, at PreToolUse for SubagentHandback and at SubagentStop
//   - an explore or debug report in scratch, at PreToolUse for Edit, Write, and MultiEdit
//   - the post, at PreToolUse for a connector tool that writes
func CheckSize(h *hook.Hook) error {
	p := h.Payload
	if p.Err != nil {
		return p.Err
	}
	cfg := h.Config()
	if cfg == nil {
		return nil
	}
	if earlierDeny(h) {
		return nil
	}
	switch {
	case p.String(hook.KeyHookEventName) == "SubagentStop":
		return reportSize(h, p.String(hook.KeyLastAssistantMessage), "send the shorter report", cfg.SizeBudgets.Report)
	case p.String(hook.KeyToolName) == "SubagentHandback":
		return reportSize(h, p.String(hook.KeyInputMessage), "hand back the shorter report", cfg.SizeBudgets.Report)
	}
	s, ok := sendingOf(h)
	if !ok || s.kind == config.KindScratch && !MeasuredReport(s.where) {
		return nil
	}
	sizeOnce(h, s)
	return nil
}

// reportSize sends a subagent's report text back when it runs over
// budget, once per agent, by the stop or the hand-back. A marker, not
// stop_hook_active: another check may have blocked the first stop.
func reportSize(h *hook.Hook, text, then string, budget int) error {
	once := func(marker, _ string) bool { return !wasSentBack(marker) }
	return returnReport(h, handbackMarker(h, cache.Size), text, "size", once, func() string {
		if n, limit := md.Words(text, false), allowance(h, budget); budget > 0 && n > limit {
			return sizeMessage("your report", n, limit, then)
		}
		return ""
	})
}

// allowance is budget plus reply_slack: how long a text may run before
// it's sent back.
func allowance(h *hook.Hook, budget int) int {
	if cfg := h.Config(); cfg != nil {
		return cfg.ReplyLimits.Allowance(budget)
	}
	return budget
}

// sizeOnce denies the call sending s when its prose runs past its allowance,
// once: a document's every revision after goes through. So does the next post
// there, a rewrite, whatever its length, and the one after is measured again.
func sizeOnce(h *hook.Hook, s sending) {
	budget, marker := h.Config().SizeBudgets.Of(s.kind), s.marker(h, cache.Size)
	if budget <= 0 || marker == "" {
		return
	}
	if s.revised() && sentBackBefore(marker) || !s.revised() && rewriteOf(marker) {
		return
	}
	n, limit := md.Words(s.text(), false), allowance(h, budget)
	if n > limit && markOnce(h, marker, []byte(sentBackMark), "size") && h.Deny(sizeMessage(s.where, n, limit, s.retry), "size") {
		skipLost(h, s)
	}
}

// wasSentBack is whether a subagent's size marker records a send-back.
func wasSentBack(marker string) bool {
	n, _ := sentBack(marker)
	return n > 0
}

// sizeMessage says how far over its allowance, the budget plus
// reply_slack, a deliverable runs, then what to do.
func sizeMessage(where string, n, limit int, then string) string {
	return strings.Join([]string{
		fmt.Sprintf("%s runs %d words, over the %d-word allowance", where, n, limit),
		layout.KV("do", "cut what doesn't serve the problem it answers; fenced code doesn't count"),
		layout.KV("then", then+", or send it unchanged to keep this length"),
	}, "\n")
}
