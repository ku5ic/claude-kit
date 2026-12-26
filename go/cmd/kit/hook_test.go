package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// The registry and hooks/hooks.json describe the same hooks: every command
// hooks.json runs is a registered hook under an event the registry names,
// every event the registry names has hooks.json run it, and every step is a
// check.
func TestRegistryMatchesHooksJSON(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../hooks/hooks.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hooks map[string][]struct {
			Hooks []struct{ Command string }
		}
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	wired := map[string][]string{} // hook name -> events hooks.json runs it on
	for event, groups := range file.Hooks {
		for _, g := range groups {
			for _, h := range g.Hooks {
				_, rest, ok := strings.Cut(h.Command, " hook ")
				if !ok {
					t.Errorf("%s: %q isn't a kit hook", event, h.Command)
					continue
				}
				name := strings.Fields(rest)[0]
				def, known := registry[name]
				switch {
				case !known:
					t.Errorf("%s runs %q, which isn't registered", event, name)
				case !slices.Contains(def.events, event):
					t.Errorf("%s runs %q, whose events are %v", event, name, def.events)
				}
				wired[name] = append(wired[name], event)
			}
		}
	}
	for name, def := range registry {
		for _, event := range def.events {
			if !slices.Contains(wired[name], event) {
				t.Errorf("%s lists %s, but hooks.json doesn't run it there", name, event)
			}
		}
		steps := def.steps
		if steps == nil && def.run == nil {
			steps = []string{name}
		}
		for _, step := range steps {
			if _, ok := hookChecks[step]; !ok {
				t.Errorf("%s: step %q is no check", name, step)
			}
		}
	}
}

// A hook's timeout comes from hooks/hooks.json, by its event and, where a
// matcher picks the tool, the tool it runs on.
func TestHookTimeoutComesFromHooksJSON(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, event, tool string
		want              time.Duration
	}{
		{"bash-dispatch", "PreToolUse", "Bash", 300 * time.Second},
		{"guard-dispatch", "PreToolUse", "Read", 5 * time.Second},
		{"guard-dispatch", "PreToolUse", "Write", 300 * time.Second},
		{"prompt-dispatch", "UserPromptSubmit", "", 15 * time.Second},
		{"log-skills", "UserPromptExpansion", "", 5 * time.Second},
		{"no-such-hook", "PreToolUse", "Bash", 0},
	} {
		if got := hookTimeout("../../..", tc.name, tc.event, tc.tool); got != tc.want {
			t.Errorf("hookTimeout(%s, %s, %s) = %s, want %s", tc.name, tc.event, tc.tool, got, tc.want)
		}
	}
}

// swapChecks stands fakes in for hookChecks' entries until t ends. Its tests
// aren't parallel: parallel tests, which read the map, wait for them.
func swapChecks(t *testing.T, fakes map[string]hook.Check) {
	t.Helper()
	for name, check := range fakes {
		saved := hookChecks[name]
		hookChecks[name] = check
		t.Cleanup(func() { hookChecks[name] = saved })
	}
}

// runHook runs `kit hook name` on payload, with a throwaway kit home.
func runHook(t *testing.T, name, payload string) (int, string) {
	t.Helper()
	var out strings.Builder
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	claude := filepath.Join(tmp(t), ".claude")
	e := &env{paths: config.Paths{Root: root, ClaudeDir: claude, Base: filepath.Join(root, "kit.yml"), Overlay: filepath.Join(claude, "none.yml")},
		stdout: &out, stderr: &out}
	return cmdHook(e, []string{name}, strings.NewReader(payload)), out.String()
}

// blocks is a check that blocks with reason.
func blocks(reason string) hook.Check {
	return func(h *hook.Hook) error { return h.Block(reason, "fake") }
}

// A secret in a commit doesn't stop the Stop's gate from running: stop-checks
// skips a retried Stop, so a block ahead of it would skip it for good.
func TestStopDispatchRunsTheGateBesideACommitScanBlock(t *testing.T) {
	gated := false
	swapChecks(t, map[string]hook.Check{
		"scan-commits": blocks("a secret in a commit"),
		"stop-checks":  func(*hook.Hook) error { gated = true; return nil },
	})
	status, out := runHook(t, "stop-dispatch", `{"hook_event_name":"Stop","session_id":"s1"}`)
	if !gated || status != 2 || !strings.Contains(out, "a secret in a commit") {
		t.Errorf("gate ran %v, status %d, output:\n%s", gated, status, out)
	}
}

// After a Bash command, a secret in its commit and a problem in a file it
// changed are reported together, so neither waits for the next command.
func TestBashEditsReportsEveryBlock(t *testing.T) {
	swapChecks(t, map[string]hook.Check{
		"scan-commits": blocks("a secret in a commit"),
		"bash-edits":   blocks("a tell in a changed file"),
		"bash-reports": func(*hook.Hook) error { return nil },
	})
	status, out := runHook(t, "bash-edits", `{"hook_event_name":"PostToolUse","session_id":"s1","tool_name":"Bash"}`)
	if status != 2 || !strings.Contains(out, "a secret in a commit") || !strings.Contains(out, "a tell in a changed file") {
		t.Errorf("status %d, output:\n%s", status, out)
	}
}
