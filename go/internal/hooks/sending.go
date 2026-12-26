package hooks

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/connector"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// sending is a plan, scratch report, or post a tool call is about to send:
// its config.Kinds kind, how a message names it, and what a message says to do
// after a rewrite.
type sending struct {
	kind, where, retry string
	// texts is its text: one, or each field of a connector post.
	texts []string
	// prose is texts without what no one reads as it's written: a connector
	// post's raw_fields.
	prose []string
	// to is its destination, the part of a marker's name after the session.
	to []string
	// partial is whether an edit makes the text, one of several maybe.
	partial bool
}

// text is all of s's text.
func (s sending) text() string { return strings.Join(s.texts, "\n\n") }

// sendingOf is what the PreToolUse call sends. A scratch report is one of
// checkedReports, at any depth. A subagent's report isn't one: it's sent back
// by returnReport or verifyHandback, once per agent.
func sendingOf(h *hook.Hook) (sending, bool) {
	p := h.Payload
	tool := p.String(hook.KeyToolName)
	switch {
	case tool == "ExitPlanMode":
		// Claude Code injects the plan's text and path (code.claude.com/docs/en/hooks).
		plan := filepath.Base(p.String(hook.KeyInputPlanFilePath))
		text := []string{p.String(hook.KeyInputPlan)}
		return sending{kind: config.KindPlan, where: "the plan " + plan, retry: "call ExitPlanMode again",
			texts: text, prose: text, to: []string{"plan", plan}}, true
	case slices.Contains(filePathTools, tool):
		path := p.FilePath()
		if !scratchReport(h, path, checkedReports...) {
			return sending{}, false
		}
		_, after, ok := written(p, path)
		name := filepath.Base(path)
		text := []string{after}
		return sending{kind: config.KindScratch, where: name, retry: "write the report again",
			texts: text, prose: text, to: []string{"file", name}, partial: tool != "Write"}, ok
	}
	cfg := h.Config()
	if cfg == nil || !connector.IsWrite(cfg.Connectors, tool) {
		return sending{}, false
	}
	code, raw := cfg.Connectors.CodeFields, cfg.Connectors.RawFields
	return sending{kind: config.KindPost, where: "the " + tool + " input", retry: "send it again",
		texts: p.Strings(hook.KeyToolInput, code...), prose: p.Strings(hook.KeyToolInput, slices.Concat(code, raw)...), to: []string{"tool", tool}}, true
}

// bashPost is text a Bash command posts, read from where, one destination per
// where, so a send-back passes only its rewrite.
func bashPost(text, where string) sending {
	texts := []string{text}
	return sending{kind: config.KindPost, where: where, retry: "send it again", texts: texts, prose: texts, to: []string{"tool", "Bash", textHash(where)[:12]}}
}

// marker is the session's marker in cache dir kind for s's destination.
func (s sending) marker(h *hook.Hook, kind string) string {
	return h.Paths.SessionFile(kind, h.Payload.SessionID(), s.to...)
}

// revised is whether s is a document revised in place, a plan or a scratch
// report, which goes back once per session. A post is a new text each time.
func (s sending) revised() bool { return s.kind != config.KindPost }
