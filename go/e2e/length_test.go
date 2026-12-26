package e2e

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// An easy text goes through at any length, and an overlay left with a word
// budget only hears that the key means nothing now.
func TestNoTextGoesBackForItsLength(t *testing.T) {
	t.Parallel()
	const overlay = "size_budgets: {plan: 100, report: 100, scratch: 100, post: 100}\ndisabled_rules: [plan-critic]\n"
	long := "# Counts\n\n- **Result:** It works.\n- **Decide:** none\n- **Risks:** none\n- **Numbers:** 4 steps\n\n" +
		strings.Repeat("## Part\n\nOne two three four five six seven eight nine.\n\n", 560)
	dir := t.TempDir()
	for name, tc := range map[string]struct {
		hook, tool string
		input      map[string]any
	}{
		"a plan":              {"plan-dispatch", "ExitPlanMode", map[string]any{"plan": long, "planFilePath": filepath.Join(dir, ".claude/plans/p.md")}},
		"an agent's report":   {"handback-dispatch", "SubagentHandback", map[string]any{"message": long}},
		"a scratch report":    {"guard-dispatch", "Write", map[string]any{"file_path": filepath.Join(dir, ".claude/scratch/explore-x.md"), "content": long}},
		"a connector's post":  {"connector-dispatch", "mcp__chat__send_message", map[string]any{"text": long}},
		"a post by a command": {"bash-dispatch", "Bash", map[string]any{"command": "gh pr create --title Counts --body '" + long + "'"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := New(t)
			k.Overlay(overlay)
			r := k.Hook(tc.hook, map[string]any{"hook_event_name": "PreToolUse", "session_id": "s1", "agent_id": "a1", "cwd": dir, "tool_name": tc.tool, "tool_input": tc.input})
			r.Want(t, 0)
			r.Lacks(t, `"deny"`, "allowance")
		})
	}
	t.Run("the overlay gets one warning", func(t *testing.T) {
		t.Parallel()
		k := New(t)
		k.Overlay(overlay)
		if r := k.Run("", "config", "--check"); strings.Count(r.Output, "claude-kit.local.yml") != 1 || !strings.Contains(r.Output, "field size_budgets not found") {
			t.Errorf("want one unknown-key warning:\n%s", r.Output)
		}
	})
}

// Nothing Claude gets states a number of words for a reply, whatever the
// prompt, even with an overlay that still sets one.
func TestNoPromptStatesAReplyLength(t *testing.T) {
	t.Parallel()
	const overlay = "reply_length: terse\nreply_slack: none\nreply_limits:\n  write: {commit: 40}\n"
	stated := regexp.MustCompile(`(?i)\d+[- ]words?\b|reply target|the last reply ran`)
	k := New(t)
	k.Overlay(overlay)
	start := k.Hook("inject-context", map[string]any{"hook_event_name": "SessionStart", "session_id": "s1", "source": "startup", "cwd": t.TempDir()})
	if found := stated.FindString(start.Output); found != "" {
		t.Errorf("the session's start says %q", found)
	}
	for _, text := range []string{"go", "Why does this fail?", "/write-commit", "/brainstorm the export format", "Tell me in detail.", "That was too verbose, shorten it", "/verify this branch"} {
		r := k.Hook("prompt-dispatch", map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s1", "prompt": text})
		r.Has(t, "Before you write anything", "Write for a reader who skims")
		if found := stated.FindString(r.Output); found != "" {
			t.Errorf("%q brings %q", text, found)
		}
		k.Hook("stop-dispatch", map[string]any{"hook_event_name": "Stop", "session_id": "s1", "last_assistant_message": strings.Repeat("One two three.\n\n", 60)}).Want(t, 0)
	}
	r := k.Run("", "config", "--check")
	for _, key := range []string{"reply_length", "reply_slack", "reply_limits"} {
		if strings.Count(r.Output, "field "+key+" not found") != 1 {
			t.Errorf("want one unknown-key warning for %s:\n%s", key, r.Output)
		}
	}
}
