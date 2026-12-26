package e2e

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// The note to check each claim opens what Claude gets each time it's about to
// write for a reader, since one said early in a long turn is far behind by then.
func TestTheClaimsNoteComesBeforeEachText(t *testing.T) {
	t.Parallel()
	const opens = `"additionalContext":"kit: Before you write anything a person will read, check every claim in it`
	bash := func(command string) map[string]any {
		return map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": map[string]any{"command": command}}
	}
	for name, tc := range map[string]struct {
		hook  string
		call  map[string]any
		noted bool
	}{
		"the user sends a message":         {"prompt-dispatch", map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": "go"}, true},
		"Claude starts planning":           {"plan-mode-context", map[string]any{"hook_event_name": "PostToolUse", "tool_name": "EnterPlanMode"}, true},
		"Claude asks for a report's path":  {"bash-dispatch", bash("kit scratch-dir review x"), true},
		"an agent asks for a draft's path": {"bash-dispatch", merged(bash("f=$(kit scratch-dir pr-reply 7)"), map[string]any{"agent_id": "a1"}), true},
		"an agent starts":                  {"inject-subagent-context", map[string]any{"hook_event_name": "SubagentStart", "agent_id": "a1"}, true},
		"a plan is approved":               {"plan-mode-context", map[string]any{"hook_event_name": "PostToolUse", "tool_name": "ExitPlanMode"}, false},
		"a command that writes no text":    {"bash-dispatch", bash("ls"), false},
		"a command that reads a diff":      {"bash-dispatch", bash("git diff"), false},
		"another kit command":              {"bash-dispatch", bash("kit plan"), false},
		"a command that only names it":     {"bash-dispatch", bash("echo kit scratch-dir review x"), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := New(t)
			dir := filepath.Join(t.TempDir(), "proj")
			Mkdir(t, dir)
			k.Git(dir, "init", "-q")
			payload := merged(tc.call, map[string]any{"session_id": "s1", "cwd": dir})
			for range 2 {
				r := k.Hook(tc.hook, payload)
				r.Want(t, 0)
				if noted := strings.Contains(r.Stdout, opens); noted != tc.noted {
					t.Errorf("opens with the note = %v, want %v:\n%s", noted, tc.noted, r.Stdout)
				}
			}
			k.Overlay("disabled_rules: [claims]\n")
			k.Hook(tc.hook, payload).Lacks(t, "check every claim in it")
		})
	}
}

func merged(a, b map[string]any) map[string]any {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}
