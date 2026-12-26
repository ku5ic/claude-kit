package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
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
		{"plan-mode-context", "PostToolUse", "EnterPlanMode", 5 * time.Second},
		{"plan-mode-context", "PostToolUse", "ExitPlanMode", 5 * time.Second},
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
	return runHookIn(t, filepath.Join(tmp(t), ".claude"), name, payload)
}

// runHookIn is runHook with claude as Claude's config dir, for hooks that
// leave each other files there.
func runHookIn(t *testing.T, claude, name, payload string) (int, string) {
	t.Helper()
	var out strings.Builder
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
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

// A guard still running at guardLimit asks, but a claim check on what gh
// posts may take longer.
func TestBashDispatchAsksWhenItsGuardsRunLate(t *testing.T) {
	saved := guardLimit
	const limit = 300 * time.Millisecond
	guardLimit = limit
	t.Cleanup(func() { guardLimit = saved })
	const payload = `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"}}`
	// Not guardLimit: a run given up on may still read it during cleanup.
	slow := func(*hook.Hook) error { time.Sleep(2 * limit); return nil }
	swapChecks(t, map[string]hook.Check{"bash-post": slow})
	if status, out := runHook(t, "bash-dispatch", payload); status != 0 || strings.Contains(out, "permissionDecision") {
		t.Errorf("a slow claim check: status %d, output:\n%s", status, out)
	}
	swapChecks(t, map[string]hook.Check{"guard-commit": func(*hook.Hook) error { select {} }})
	if status, out := runHook(t, "bash-dispatch", payload); status != 0 || !strings.Contains(out, `"permissionDecision":"ask"`) {
		t.Errorf("a guard that never ends: status %d, output:\n%s", status, out)
	}
}

// A commit in a command no guard finished reading is scanned once it lands.
// gitleaks goes on PATH, which is the process's, so this isn't parallel.
func TestBashEditsScansACommitThatOutranTheGuards(t *testing.T) {
	saved := guardLimit
	guardLimit = 50 * time.Millisecond
	t.Cleanup(func() { guardLimit = saved })
	swapChecks(t, map[string]hook.Check{
		"guard-bash":   func(*hook.Hook) error { select {} },
		"bash-edits":   func(*hook.Hook) error { return nil },
		"bash-reports": func(*hook.Hook) error { return nil },
	})
	bin := t.TempDir()
	testutil.FakeTool(t, filepath.Join(bin, "gitleaks"), filepath.Join(bin, "calls"), "exit 1")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	repo, claude := tmp(t), filepath.Join(tmp(t), ".claude")
	testutil.Git(t, repo, "init", "-q")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	payload := func(event string) string {
		raw, err := json.Marshal(map[string]any{"hook_event_name": event, "session_id": "s1", "cwd": repo, "tool_name": "Bash", "tool_input": map[string]any{"command": "git commit -am x"}})
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if status, out := runHookIn(t, claude, "bash-dispatch", payload("PreToolUse")); status != 0 || !strings.Contains(out, `"permissionDecision":"ask"`) {
		t.Fatalf("before the command: status %d, output:\n%s", status, out)
	}
	testutil.Put(t, repo, "config.js", "a secret")
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "x")
	if status, out := runHookIn(t, claude, "bash-edits", payload("PostToolUse")); status != 2 || !strings.Contains(out, "gitleaks flagged a secret in a commit") {
		t.Errorf("after the command: status %d, output:\n%s", status, out)
	}
}

// A shell command gets the note of each moment it starts, and no other. Not
// parallel: a hook's run sets the git deadline every test shares.
func TestBashDispatchSendsEachMomentsNote(t *testing.T) {
	repo := tmp(t)
	testutil.Git(t, repo, "init", "-q")
	for _, name := range []string{"a.go", "README.md", "app.css", "data.json"} {
		testutil.Put(t, repo, name, "x\n")
	}
	const slop = "skills/slop-patterns/reference/"
	for _, tc := range []struct {
		command string
		files   []string // the rule files the note opens with, in order
	}{
		{"cat a.go", []string{"skills/engineering-fundamentals/reference/writing-code.md"}},
		{"cat README.md", []string{slop + "docs-and-readme.md"}},
		{"cat app.css", []string{slop + "design.md"}},
		{"git add a.go", []string{slop + "commits-and-prs.md"}},
		{"git diff", []string{slop + "commits-and-prs.md"}},
		{"kit scratch-dir review x", []string{slop + "rewrite.md"}},
		{"git diff && cat README.md", []string{slop + "commits-and-prs.md", slop + "docs-and-readme.md"}},
		{"git status --short && cat data.json", nil},
	} {
		payload, err := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": "s1", "cwd": repo, "tool_name": "Bash", "tool_input": map[string]any{"command": tc.command}})
		if err != nil {
			t.Fatal(err)
		}
		status, out := runHook(t, "bash-dispatch", string(payload))
		var got []string
		for _, note := range strings.Split(out, "The rules for this work.")[1:] {
			_, note, _ = strings.Cut(note, `\n\n`)
			file, _, _ := strings.Cut(note, ":")
			got = append(got, file)
		}
		if status != 0 || !slices.Equal(got, tc.files) {
			t.Errorf("%s: notes open with %q, want %q; status %d, output:\n%s", tc.command, got, tc.files, status, out)
		}
	}
}

// A hook's snapshots share one index per repo, kept in the kit's cache.
func TestAHookKeepsItsSnapshotsIndex(t *testing.T) {
	repo := tmp(t)
	testutil.Git(t, repo, "init", "-q")
	testutil.Put(t, repo, "a.txt", "a")
	var kept []string
	swapChecks(t, map[string]hook.Check{"turn-tree": func(h *hook.Hook) error {
		_, err := git.Snapshot(repo)
		kept, _ = filepath.Glob(filepath.Join(h.Paths.CacheDir(), cache.Indexes, "*"))
		return err
	}})
	if status, out := runHook(t, "turn-tree", `{"hook_event_name":"UserPromptSubmit","session_id":"s1"}`); status != 0 || len(kept) != 1 {
		t.Errorf("status %d, kept %q, output:\n%s", status, kept, out)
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
