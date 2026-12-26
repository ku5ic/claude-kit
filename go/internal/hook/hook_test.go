package hook

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/config"
)

func newHook(t *testing.T, payload string) (*Hook, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	h := &Hook{
		Name:    "test.sh",
		Payload: ParsePayload([]byte(payload)),
		Paths:   config.Paths{ClaudeDir: t.TempDir()},
		Stdout:  &stdout,
		Stderr:  &stderr,
		Now:     func() time.Time { return time.Date(2026, 9, 28, 12, 0, 0, 0, time.UTC) },
	}
	h.SetConfig(&config.Config{})
	return h, &stdout, &stderr
}

func blocker(h *Hook) error { return h.Block("nope", "some-rule") }

// The dispatcher contract: a check that panics or errors fails open with a
// notice under its own name, and the next check still runs. Its block is
// JSON, so the fail-open notice reaches the user beside it.
func TestRunIsolatesAFailingCheck(t *testing.T) {
	for name, faulty := range map[string]Check{
		"panic": func(*Hook) error { panic("boom") },
		"error": func(*Hook) error { return errors.New("broken") },
	} {
		t.Run(name, func(t *testing.T) {
			h, stdout, stderr := newHook(t, `{"session_id":"s1"}`)
			status := Run(h, NamedCheck{"first.sh", faulty}, NamedCheck{"second.sh", blocker})
			if status != 0 {
				t.Errorf("status = %d, want 0 with the block as JSON", status)
			}
			if !strings.Contains(stderr.String(), "first.sh: unexpected error, failing open") {
				t.Errorf("stderr = %q", stderr)
			}
			if out := stdout.String(); !strings.Contains(out, `"decision":"block"`) || !strings.Contains(out, `kit second.sh: BLOCKED nope\n\nrule  some-rule`) ||
				!strings.Contains(out, "kit first.sh: FAILED OPEN") {
				t.Errorf("stdout = %q", out)
			}
		})
	}
}

func TestRunStopsAtTheFirstBlock(t *testing.T) {
	h, _, _ := newHook(t, `{}`)
	ran := false
	status := Run(h, NamedCheck{"a.sh", blocker}, NamedCheck{"b.sh", func(*Hook) error { ran = true; return nil }})
	if status != 2 || ran {
		t.Errorf("status=%d, second ran=%v", status, ran)
	}
}

// A block after a notice prints as JSON so the notice still reaches the
// user: exit 2 would show Claude the reason and drop it.
func TestABlockKeepsTheNotice(t *testing.T) {
	h, stdout, stderr := newHook(t, `{}`)
	notifyThenBlock := func(h *Hook) error { h.Notify("checks: 0 passed, 1 failed, 0 skipped"); return blocker(h) }
	if status := Run(h, NamedCheck{"a.sh", notifyThenBlock}); status != 0 || stderr.Len() > 0 {
		t.Fatalf("status %d, stderr %q", status, stderr)
	}
	if got, want := stdout.String(), `{"decision":"block","reason":"kit a.sh: BLOCKED nope\n\nrule  some-rule","systemMessage":"checks: 0 passed, 1 failed, 0 skipped"}`+"\n"; got != want {
		t.Errorf("stdout %s, want %s", got, want)
	}
}

// Two notices, a review sheet and a receipt, print with a blank line
// between them, so neither runs into the other.
func TestNoticesAreSeparatedByABlankLine(t *testing.T) {
	h, stdout, _ := newHook(t, `{}`)
	two := func(h *Hook) error { h.Notify("kit review: a"); h.Notify("kit stop: b"); return nil }
	Run(h, NamedCheck{"a.sh", two})
	if got, want := stdout.String(), `{"systemMessage":"kit review: a\n\nkit stop: b"}`+"\n"; got != want {
		t.Errorf("stdout %s, want %s", got, want)
	}
}

// In a dispatcher, one check's plain text and another's context both reach
// Claude: stdout takes one JSON object, so the plain text joins it.
func TestPlainTextJoinsAnotherChecksContext(t *testing.T) {
	h, stdout, _ := newHook(t, `{"hook_event_name":"UserPromptSubmit"}`)
	printer := func(h *Hook) error { h.Print("Active plan p.md has open steps.\n"); return nil }
	adder := func(h *Hook) error { h.AddContext("UserPromptSubmit", "check each claim"); return nil }
	if status := Run(h, NamedCheck{"a", printer}, NamedCheck{"b", adder}); status != 0 {
		t.Fatalf("status %d", status)
	}
	want := `{"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":"kit: Active plan p.md has open steps.\nkit: check each claim"}}` + "\n"
	if got := stdout.String(); got != want {
		t.Errorf("stdout %s, want %s", got, want)
	}
}

// Every nudge opens with its own "kit:" label, so Claude can tell the
// kit's context from the harness's; a block keeps its own headline.
func TestContextForClaudeOpensWithTheKitLabel(t *testing.T) {
	tests := map[string]struct {
		check Check
		want  string
	}{
		"plain text": {func(h *Hook) error { h.Print("Plan mode: load the investigate skill.\n"); return nil },
			"kit: Plan mode: load the investigate skill.\n"},
		"a leading newline": {func(h *Hook) error { h.Print("\n<repo-context>\nroot: /r\n</repo-context>\n"); return nil },
			"kit: <repo-context>\nroot: /r\n</repo-context>\n"},
		"empty text":       {func(h *Hook) error { h.Print(""); return nil }, ""},
		"already labelled": {func(h *Hook) error { h.Print("kit: once\n"); return nil }, "kit: once\n"},
		"two contexts": {func(h *Hook) error {
			h.AddContext("PreToolUse", "first")
			h.AddContext("PreToolUse", "second")
			return nil
		}, `{"hookSpecificOutput":{"hookEventName":"PreToolUse","additionalContext":"kit: first\nkit: second"}}` + "\n"},
		"a block": {blocker, ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h, stdout, stderr := newHook(t, `{}`)
			Run(h, NamedCheck{"a.sh", tc.check})
			if got := stdout.String(); got != tc.want {
				t.Errorf("stdout %q, want %q", got, tc.want)
			}
			if name == "a block" && !strings.HasPrefix(stderr.String(), "kit a.sh: BLOCKED nope") {
				t.Errorf("block reason %q lost its headline", stderr)
			}
		})
	}
}

func TestBlockLogsAndHonorsDisabledRules(t *testing.T) {
	h, _, _ := newHook(t, `{"session_id":"s1","cwd":"/nonexistent/proj","tool_input":{"command":"rm -rf /"}}`)
	h.SetContext("path  /x")
	err := h.Block("nope\nfix   do this", "some-rule")
	var b *Blocked
	// The headline, what to do, and what blocked it, a blank line apart.
	if !errors.As(err, &b) || b.Reason != "kit test.sh: BLOCKED nope\n\nfix   do this\n\nrule  some-rule\npath  /x" {
		t.Fatalf("err = %v", err)
	}
	h.SetConfig(&config.Config{DisabledRules: []string{"some-rule"}})
	if err := h.Block("nope", "some-rule"); err != nil {
		t.Errorf("disabled rule still blocked: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(h.Paths.LogDir(), "guards.jsonl"))
	// The block names a hash of the command, never the command, and the project.
	want := `{"ts":"2026-09-28T12:00:00Z","hook":"test.sh","event":"block","session_id":"s1","rule":"some-rule","target":"5c7923bd67b0","project":"proj"}` + "\n" +
		`{"ts":"2026-09-28T12:00:00Z","hook":"test.sh","event":"disabled","session_id":"s1","rule":"some-rule"}` + "\n"
	if string(data) != want {
		t.Errorf("guards.jsonl =\n%s\nwant\n%s", data, want)
	}
	if info, err := os.Stat(filepath.Join(h.Paths.LogDir(), "guards.jsonl")); err != nil {
		t.Error(err)
	} else if info.Mode().Perm() != 0o600 {
		t.Errorf("guards.jsonl is %v, want 0600", info.Mode())
	}
}

// A subagent's block names its agent type, and an ask is logged under its
// rule, so kit stats can tell where blocks land and count the prompts a
// user sees by what raised them.
func TestBlocksNameTheAgentTypeAndAsksAreLoggedByRule(t *testing.T) {
	h, _, _ := newHook(t, `{"session_id":"s1","cwd":"/nonexistent/proj","agent_id":"a1","agent_type":"kit:gatherer","tool_input":{"command":"rm -rf /"}}`)
	h.Deny("nope", "some-rule")
	h.Ask("confirm it", "some-ask")
	data, _ := os.ReadFile(filepath.Join(h.Paths.LogDir(), "guards.jsonl"))
	want := `{"ts":"2026-09-28T12:00:00Z","hook":"test.sh","event":"block","session_id":"s1","agent_id":"a1","rule":"some-rule","target":"5c7923bd67b0","agent_type":"kit:gatherer","project":"proj"}` + "\n" +
		`{"ts":"2026-09-28T12:00:00Z","hook":"test.sh","event":"ask","session_id":"s1","agent_id":"a1","rule":"some-ask","target":"5c7923bd67b0","agent_type":"kit:gatherer","project":"proj"}` + "\n"
	if string(data) != want {
		t.Errorf("guards.jsonl =\n%s\nwant\n%s", data, want)
	}
}

// A shadowed rule blocks and denies nothing, and logs what it would have
// blocked, so a rule can be tried before it costs a turn.
func TestAShadowedRuleLogsAndLetsThrough(t *testing.T) {
	h, stdout, _ := newHook(t, `{"session_id":"s1","cwd":"/nonexistent/proj","tool_input":{"command":"rm -rf /"}}`)
	h.SetConfig(&config.Config{ShadowRules: []string{"some-rule"}})
	check := func(h *Hook) error {
		h.Deny("nope", "some-rule")
		return h.Block("nope", "some-rule")
	}
	if status := Run(h, NamedCheck{"test.sh", check}); status != 0 {
		t.Errorf("status %d, want 0", status)
	}
	if stdout.Len() > 0 {
		t.Errorf("shadowed rule decided: %s", stdout)
	}
	data, _ := os.ReadFile(filepath.Join(h.Paths.LogDir(), "guards.jsonl"))
	line := `{"ts":"2026-09-28T12:00:00Z","hook":"test.sh","event":"shadow","session_id":"s1","rule":"some-rule","target":"5c7923bd67b0","project":"proj"}` + "\n"
	if string(data) != line+line {
		t.Errorf("guards.jsonl =\n%s\nwant two of\n%s", data, line)
	}
}

// A rule blocks only when neither disabled nor shadowed, and with no
// config nothing is enforced.
func TestRuleEnforced(t *testing.T) {
	tests := map[string]struct {
		cfg  *config.Config
		want bool
	}{
		"on by default": {&config.Config{}, true},
		"disabled":      {&config.Config{DisabledRules: []string{"r"}}, false},
		"shadowed":      {&config.Config{ShadowRules: []string{"r"}}, false},
		"another rule":  {&config.Config{DisabledRules: []string{"other"}}, true},
		"no config":     {nil, false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h, _, _ := newHook(t, `{}`)
			h.SetConfig(tc.cfg)
			if got := h.RuleEnforced("r"); got != tc.want {
				t.Errorf("RuleEnforced = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAFailOpenLogsItsError(t *testing.T) {
	h, _, stderr := newHook(t, `{"session_id":"s1"}`)
	RunCheck(h, "first.sh", func(*Hook) error { return errors.New("broken pipe") })
	if !strings.Contains(stderr.String(), "first.sh: unexpected error, failing open: broken pipe") {
		t.Errorf("stderr = %q", stderr)
	}
	data, _ := os.ReadFile(filepath.Join(h.Paths.LogDir(), "guards.jsonl"))
	if !strings.Contains(string(data), `"event":"fail-open","session_id":"s1","error":"broken pipe"`) {
		t.Errorf("guards.jsonl = %s", data)
	}
}

// The user hears of a session's first fail-open; later ones go to the log.
func TestAFailOpenTellsTheUserOncePerSession(t *testing.T) {
	broken := func(*Hook) error { return errors.New("broken pipe") }
	claude := t.TempDir()
	run := func(session string) string {
		h, stdout, _ := newHook(t, `{"session_id":"`+session+`"}`)
		h.Paths.ClaudeDir = claude
		Run(h, NamedCheck{"first.sh", broken})
		return stdout.String()
	}
	if out := run("s1"); !strings.Contains(out, `"systemMessage":"kit first.sh: FAILED OPEN, the call went through unchecked: broken pipe`) {
		t.Errorf("first fail-open: stdout = %q", out)
	}
	if out := run("s1"); strings.Contains(out, "FAILED OPEN") {
		t.Errorf("second fail-open in the session told the user again: %q", out)
	}
	if out := run("s2"); !strings.Contains(out, "FAILED OPEN") {
		t.Errorf("another session's first fail-open: stdout = %q", out)
	}
}

// A kit.yml that stops loading mid-session leaves every guard without
// config; the user hears of it.
func TestAConfigThatFailsToLoadTellsTheUser(t *testing.T) {
	base := filepath.Join(t.TempDir(), "kit.yml")
	if err := os.WriteFile(base, []byte("slop: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	h := &Hook{Name: "test.sh", Payload: ParsePayload([]byte(`{"session_id":"s1"}`)), Paths: config.Paths{ClaudeDir: t.TempDir(), Base: base},
		Stdout: &stdout, Stderr: &bytes.Buffer{}}
	Run(h, NamedCheck{"first.sh", func(h *Hook) error { h.Config(); return nil }})
	if !strings.Contains(stdout.String(), "FAILED OPEN") || !strings.Contains(stdout.String(), "kit.yml") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestLogEmptyValuesAreNull(t *testing.T) {
	h, _, _ := newHook(t, `{}`)
	h.Log("skills", "PostToolUse", "skill_file", "a<b>&", "tool_name", "")
	data, _ := os.ReadFile(filepath.Join(h.Paths.LogDir(), "skills.jsonl"))
	want := `{"ts":"2026-09-28T12:00:00Z","hook":"test.sh","event":"PostToolUse","session_id":null,"skill_file":"a<b>&","tool_name":null}` + "\n"
	if string(data) != want {
		t.Errorf("got %s", data)
	}
}

func TestDecide(t *testing.T) {
	decide := func(d, reason string) NamedCheck {
		return NamedCheck{"c", func(h *Hook) error { h.decide(d, reason); return nil }}
	}
	tests := map[string]struct {
		checks []NamedCheck
		want   string
	}{
		"one ask": {[]NamedCheck{decide("ask", "confirm <this>")},
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"confirm <this>"}}` + "\n"},
		"ask outranks allow": {[]NamedCheck{decide("allow", "safe"), decide("ask", "confirm")},
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"confirm"}}` + "\n"},
		"asks join": {[]NamedCheck{decide("ask", "a"), decide("ask", "b")},
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"a; b"}}` + "\n"},
		"the same ask twice joins once": {[]NamedCheck{decide("ask", "a; confirm"), decide("ask", "b"), decide("ask", "a; confirm")},
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"a; confirm; b"}}` + "\n"},
		"denies join, each once, so one round trip names every reason": {[]NamedCheck{decide("deny", "too long"), decide("deny", "bad citation"), decide("deny", "too long")},
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"too long\n\nbad citation"}}` + "\n"},
		"deny outranks ask": {[]NamedCheck{decide("ask", "confirm"), decide("deny", "load x"), decide("ask", "later")},
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"load x"}}` + "\n"},
		"context rides with a decision": {[]NamedCheck{
			{"n", func(h *Hook) error { h.AddContext("PreToolUse", "dense"); return nil }}, decide("ask", "confirm")},
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"confirm","additionalContext":"kit: dense"}}` + "\n"},
		"none": {[]NamedCheck{{"c", func(*Hook) error { return nil }}}, ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h, stdout, _ := newHook(t, `{}`)
			Run(h, tc.checks...)
			if stdout.String() != tc.want {
				t.Errorf("got %s", stdout)
			}
		})
	}
}

func TestPayload(t *testing.T) {
	p := ParsePayload([]byte(`{"tool_input":{"file_path":"/a","n":3}}`))
	if got := p.FilePath(); got != "/a" {
		t.Errorf("FilePath = %q", got)
	}
	if got := p.String("tool_input.n"); got != "" {
		t.Errorf("String of a number = %q, want empty", got)
	}
	nested := ParsePayload([]byte(`{"in":{"code":"x","b":"y","c":[{"code":"z","d":"w"}]}}`))
	if got := nested.Strings("in", "code"); !slices.Equal(got, []string{"y", "w"}) {
		t.Errorf("Strings skipping code = %q, want [y w]", got)
	}
	if ParsePayload([]byte("not json")).Err == nil || ParsePayload(nil).Err == nil {
		t.Error("bad payloads must set Err")
	}
}

// A guard that outlasts its limit asks: Claude Code lets a call through when
// its hook times out. The last check has a limit of its own.
func TestRunWithinAsksWhenTheChecksRunLate(t *testing.T) {
	t.Parallel()
	const limit = 50 * time.Millisecond
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	pass := NamedCheck{"pass", func(*Hook) error { return nil }}
	block := NamedCheck{"block", func(h *Hook) error { return h.Block("no", "r") }}
	stuck := NamedCheck{"stuck", func(*Hook) error { <-release; return nil }}
	slow := NamedCheck{"slow", func(h *Hook) error { time.Sleep(3 * limit); h.Ask("from the last check", "r"); return nil }}
	for _, tc := range []struct {
		name   string
		checks []NamedCheck
		status int
		has    string
	}{
		{"in time", []NamedCheck{pass, pass}, 0, ""},
		{"a block in time", []NamedCheck{block, stuck}, 2, "BLOCKED no"},
		{"a guard that never ends", []NamedCheck{pass, stuck, pass}, 0, `"permissionDecision":"ask"`},
		{"a last check past the limit", []NamedCheck{pass, slow}, 0, "from the last check"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, stdout, stderr := newHook(t, `{"tool_input":{"command":"ls"}}`)
			marked := false
			if got := RunWithin(h, limit, func(*Hook) { marked = true }, tc.checks...); got != tc.status {
				t.Errorf("status %d, want %d", got, tc.status)
			}
			out := stdout.String() + stderr.String()
			if tc.has == "" && out != "" || !strings.Contains(out, tc.has) {
				t.Errorf("output %q, want %q", out, tc.has)
			}
			if late := tc.name == "a guard that never ends"; marked != late {
				t.Errorf("onLate ran = %v, want %v", marked, late)
			}
			if tc.name == "a guard that never ends" && !strings.Contains(out, "still checking this command after 0.05 seconds") {
				t.Errorf("the ask doesn't say why: %s", out)
			}
		})
	}
}

// Whatever onLate does, the ask still goes out, well before the 300 seconds
// that end the hook.
func TestRunWithinAsksWhenOnLateFails(t *testing.T) {
	t.Parallel()
	for name, onLate := range map[string]func(release <-chan struct{}){
		"it panics":     func(<-chan struct{}) { panic("boom") },
		"it never ends": func(release <-chan struct{}) { <-release },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				release := make(chan struct{})
				defer close(release)
				h, stdout, _ := newHook(t, `{"tool_input":{"command":"ls"}}`)
				start := time.Now()
				status := RunWithin(h, time.Minute, func(*Hook) { onLate(release) }, NamedCheck{"stuck", func(*Hook) error { <-release; return nil }}, NamedCheck{"last", func(*Hook) error { return nil }})
				if took := time.Since(start); took > 3*time.Minute {
					t.Errorf("the ask took %v", took)
				}
				if status != 0 || !strings.Contains(stdout.String(), `"permissionDecision":"ask"`) {
					t.Errorf("status %d, output %q", status, stdout)
				}
			})
		})
	}
}
