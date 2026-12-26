package hooks

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// noteLimit is the most characters a moment's whole note may hold: longer
// text goes unread.
const noteLimit = 3000

const (
	sourceRule   = "Write the test first."
	markdownRule = "Open with the problem."
	planningRule = "Name the module that owns the change."
	uiRule       = "Read the project's tokens."
	noteYML      = `skill_file_map:
  - on: basename
    globs: ["*.go"]
    skills: [engineering-fundamentals]
rule_notes:
  source: [skills/a/reference/code.md]
  markdown: [skills/a/reference/docs.md]
  planning: [skills/a/reference/plan.md]
  ui: [skills/a/reference/ui.md]
`
)

// noteKit is a kit whose notes are one rule each.
func noteKit(t *testing.T, extraYML string) *sandbox {
	t.Helper()
	k := newPlugin(t)
	k.kitYML(noteYML + extraYML)
	testutil.Put(t, k.paths.Root, "skills/a/reference/code.md", sourceRule+"\n")
	testutil.Put(t, k.paths.Root, "skills/a/reference/docs.md", markdownRule+"\n")
	testutil.Put(t, k.paths.Root, "skills/a/reference/plan.md", planningRule+"\n")
	testutil.Put(t, k.paths.Root, "skills/a/reference/ui.md", uiRule+"\n")
	return k
}

// contextOf is the event and context of the JSON a hook printed, the only
// form Claude Code reads after a tool call.
func contextOf(t *testing.T, r result) (event, context string) {
	t.Helper()
	var out struct {
		HookSpecificOutput struct{ HookEventName, AdditionalContext string }
	}
	if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil {
		t.Fatalf("%v:\n%s", err, r.Output)
	}
	return out.HookSpecificOutput.HookEventName, out.HookSpecificOutput.AdditionalContext
}

func TestThePlanningNoteComesOnceWhenPlanningStarts(t *testing.T) {
	t.Parallel()
	entered := map[string]any{"hook_event_name": "PostToolUse", "tool_name": "EnterPlanMode", "permission_mode": "default"}
	enteredInPlanMode := map[string]any{"hook_event_name": "PostToolUse", "tool_name": "EnterPlanMode", "permission_mode": "plan"}
	message := map[string]any{"hook_event_name": "UserPromptSubmit", "permission_mode": "plan"}
	for name, first := range map[string]map[string]any{
		"Claude enters plan mode":                             entered,
		"Claude enters plan mode, and the payload says so":    enteredInPlanMode,
		"the first message in a plan mode the user turned on": message,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := noteKit(t, "")
			run := func(call map[string]any) result {
				payload := map[string]any{"session_id": "s1", "cwd": k.home}
				maps.Copy(payload, call)
				return k.run("plan-mode-context", payload)
			}
			event, context := contextOf(t, run(first))
			if event != first["hook_event_name"] || !strings.Contains(context, planningRule) {
				t.Errorf("event %q lacks the planning note:\n%s", event, context)
			}
			run(message).Lacks(t, planningRule)
			run(entered).Lacks(t, planningRule)
		})
	}
	for name, call := range map[string]map[string]any{
		"a message outside plan mode": {"hook_event_name": "UserPromptSubmit", "permission_mode": "default"},
		"a plan's approval":           {"hook_event_name": "PostToolUse", "tool_name": "ExitPlanMode", "permission_mode": "default"},
	} {
		t.Run(name+" brings none", func(t *testing.T) {
			t.Parallel()
			call["session_id"] = "s1"
			noteKit(t, "").run("plan-mode-context", call).Lacks(t, planningRule)
		})
	}
	t.Run("skills-nudge off brings none", func(t *testing.T) {
		t.Parallel()
		k := noteKit(t, "disabled_rules: [skills-nudge]\n")
		r := k.run("plan-mode-context", map[string]any{"session_id": "s1", "hook_event_name": "UserPromptSubmit", "permission_mode": "plan"})
		r.Has(t, "investigate")
		r.Lacks(t, planningRule)
	})
}

func TestARuleNoteComesOncePerSessionAndAgent(t *testing.T) {
	t.Parallel()
	k := noteKit(t, "")
	dir := repo(t, filepath.Join(k.home, "proj"))
	for _, step := range []struct {
		name, tool, file, agent string
		start                   string // the source of a session start just before
		noted                   bool
	}{
		{name: "the first source file", tool: "Read", file: "a.go", noted: true},
		{name: "a second source file", tool: "Edit", file: "b.go"},
		{name: "an agent's first source file", tool: "Read", file: "a.go", agent: "a1", noted: true},
		{name: "the agent's second", tool: "Read", file: "b.go", agent: "a1"},
		{name: "another agent's first", tool: "Read", file: "a.go", agent: "a2", noted: true},
		{name: "a source file after a compaction", tool: "Read", file: "a.go", start: "compact", noted: true},
		{name: "an agent the main session's compaction left alone", tool: "Read", file: "a.go", agent: "a1"},
		{name: "a source file after a resume", tool: "Read", file: "a.go", start: "resume", noted: true},
		{name: "a second source file after the resume", tool: "Read", file: "b.go"},
		{name: "an agent the main session's resume left alone", tool: "Read", file: "a.go", agent: "a1"},
	} {
		if step.start != "" {
			k.run("inject-context", map[string]any{"hook_event_name": "SessionStart", "session_id": "s1", "source": step.start, "cwd": dir}).Want(t, 0)
		}
		payload := editPayload(step.tool, filepath.Join(dir, step.file), "s1", dir)
		if step.agent != "" {
			payload["agent_id"] = step.agent
		}
		r := k.run("rule-notes", payload)
		r.Allowed(t)
		if noted := strings.Contains(r.Output, sourceRule); noted != step.noted {
			t.Errorf("%s: noted = %v, want %v:\n%s", step.name, noted, step.noted, r.Output)
		}
	}
}

func TestARuleNoteCoversOnlyItsMoment(t *testing.T) {
	t.Parallel()
	k := noteKit(t, "")
	dir := repo(t, filepath.Join(k.home, "proj"))
	testutil.Mkdir(t, filepath.Join(dir, ".claude", "plans"))
	outside := testutil.Physical(t, t.TempDir())
	linked := filepath.Join(t.TempDir(), "dir")
	if err := os.Symlink(dir, linked); err != nil {
		t.Fatal(err)
	}
	in := func(rel string) string { return filepath.Join(dir, rel) }
	grep := func(input map[string]any) map[string]any {
		return map[string]any{"tool_name": "Grep", "cwd": dir, "tool_input": input}
	}
	bash := map[string]any{"tool_name": "Bash", "cwd": dir, "tool_input": map[string]any{"command": "cat"}}
	for _, tc := range []struct {
		name    string
		payload map[string]any
		reads   []string
		want    string // the one rule the note holds, "" for no note
	}{
		{"a Read of a source file", editPayload("Read", in("a.go"), "", dir), nil, sourceRule},
		{"an Edit of a source file", editPayload("Edit", in("a.go"), "", dir), nil, sourceRule},
		{"a Write of a new source file", editPayload("Write", in("new.go"), "", dir), nil, sourceRule},
		{"a Grep whose glob names source files", grep(map[string]any{"pattern": "x", "glob": "*.go"}), nil, sourceRule},
		{"a Grep of a folder", grep(map[string]any{"pattern": "x", "path": dir}), nil, ""},
		{"a Bash command that reads a source file", bash, []string{in("a.go")}, sourceRule},
		{"a Bash command that reads nothing", bash, nil, ""},
		{"a Markdown file", editPayload("Read", in("README.md"), "", dir), nil, markdownRule},
		{"a Markdown file with its extension in capitals", editPayload("Read", in("README.MD"), "", dir), nil, markdownRule},
		{"a Markdown file with components", editPayload("Read", in("page.mdx"), "", dir), nil, markdownRule},
		{"a component", editPayload("Read", in("Card.tsx"), "", dir), nil, uiRule},
		{"a stylesheet being written", editPayload("Write", in("app.css"), "", dir), nil, uiRule},
		{"a Bash command that reads a page", bash, []string{in("index.html")}, uiRule},
		{"a file no moment covers", editPayload("Read", in("data.json"), "", dir), nil, ""},
		{"a plan", editPayload("Read", in(".claude/plans/p.md"), "", dir), nil, ""},
		{"a plan being written", editPayload("Write", in(".claude/plans/p.md"), "", dir), nil, ""},
		{"a plan by another path to the project", editPayload("Edit", filepath.Join(linked, ".claude/plans/p.md"), "", dir), nil, ""},
		{"a plan in Claude Code's own folder", editPayload("Write", filepath.Join(k.claude, "plans", "p.md"), "", dir), nil, ""},
		{"a scratch report", editPayload("Write", in(".claude/scratch/review.md"), "", dir), nil, ""},
		{"a scratch script", editPayload("Write", in(".claude/scratch/try.go"), "", dir), nil, ""},
		{"a Read outside the project", editPayload("Read", filepath.Join(outside, "a.go"), "", dir), nil, ""},
		{"an Edit outside the project", editPayload("Edit", filepath.Join(outside, "a.go"), "", dir), nil, sourceRule},
		{"a path relative to the working directory", editPayload("Read", "a.go", "", dir), nil, sourceRule},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			payload := map[string]any{"session_id": "s-" + strings.ReplaceAll(tc.name, " ", "-")}
			maps.Copy(payload, tc.payload)
			r := k.run("rule-notes", payload, tc.reads...)
			r.Allowed(t)
			for _, rule := range []string{sourceRule, markdownRule, uiRule} {
				if got := strings.Contains(r.Output, rule); got != (rule == tc.want) {
					t.Errorf("holds %q = %v, want %v:\n%s", rule, got, !got, r.Output)
				}
			}
		})
	}
}

// Claude opens several files in one message, so their hooks run at once.
func TestParallelReadsGetOneRuleNote(t *testing.T) {
	t.Parallel()
	k := noteKit(t, "")
	dir := repo(t, filepath.Join(k.home, "proj"))
	const reads = 16
	outputs := make([]string, reads)
	var wg sync.WaitGroup
	for i := range reads {
		wg.Go(func() {
			outputs[i] = k.run("rule-notes", editPayload("Read", filepath.Join(dir, "a.go"), "s1", dir)).Output
		})
	}
	wg.Wait()
	if got := strings.Count(strings.Join(outputs, "\n"), sourceRule); got != 1 {
		t.Errorf("%d parallel reads got %d notes, want 1", reads, got)
	}
}

func TestRuleNotesStayOffWithTheSkillHints(t *testing.T) {
	t.Parallel()
	k := noteKit(t, "disabled_rules: [skills-nudge]\n")
	dir := repo(t, filepath.Join(k.home, "proj"))
	r := k.run("rule-notes", editPayload("Read", filepath.Join(dir, "a.go"), "s1", dir))
	r.Allowed(t)
	if r.Output != "" {
		t.Errorf("skills-nudge is off, and the note came:\n%s", r.Output)
	}
}

// A wrong path in an overlay costs only its own file. Loading the config warns
// of it.
func TestAMissingRuleFileLeavesTheOthers(t *testing.T) {
	t.Parallel()
	k := noteKit(t, "")
	k.overlay("rule_notes: {source: [skills/a/reference/typo.md], commit: [skills/a/reference/typo.md]}\n")
	dir := repo(t, filepath.Join(k.home, "proj"))
	read := func(file string) result {
		return k.run("rule-notes", editPayload("Read", filepath.Join(dir, file), "s1", dir))
	}
	source := read("a.go")
	source.Has(t, sourceRule)
	source.Lacks(t, "typo.md")
	read("Card.tsx").Has(t, uiRule)
}

func TestTheKitsOwnRuleNotesAreShortEnoughToFollow(t *testing.T) {
	t.Parallel()
	notes := testutil.KitConfig(t).RuleNotes
	if len(notes) == 0 {
		t.Fatal("kit.d/skills.yml has no rule_notes")
	}
	for moment, files := range notes {
		for _, file := range files {
			if !fsx.IsFile(filepath.Join(kitRoot, file)) {
				t.Errorf("rule_notes %s: no file %s", moment, file)
			}
		}
		if n := utf8.RuneCountInString(noteText(kitRoot, files)); n > noteLimit {
			t.Errorf("rule_notes %s is %d characters, over %d; cut its files or take one out", moment, n, noteLimit)
		}
	}
}

// The note doesn't wait for the skill, or stand in for the skills gate.
func TestTheSourceNoteComesWhateverSkillsAreLoaded(t *testing.T) {
	t.Parallel()
	// The skill hint names the same file, so the note's own opening is matched.
	note := "The rules for this work. Their paths start at " + kitRoot + ".\n\nskills/engineering-fundamentals/reference/writing-code.md:\n\n# Writing code"
	for _, tc := range []struct{ name, tool, overlay, skillsLog string }{
		{"with the skill loaded", "Read", "", strings.ReplaceAll(bashSkillLoaded, "bash-patterns", "engineering-fundamentals") + "\n"},
		{"with nothing loaded", "Read", "", ""},
		{"beside the skills gate's deny", "Edit", "guard_skills: true\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.overlay(tc.overlay)
			testutil.Write(t, k.paths.LogFile(kitlog.Skills), tc.skillsLog)
			dir := repo(t, filepath.Join(k.home, "proj"))
			event, context := contextOf(t, k.run("guard-dispatch", editPayload(tc.tool, filepath.Join(dir, "a.go"), "s1", dir)))
			if event != "PreToolUse" || !strings.Contains(context, note) {
				t.Errorf("event %q lacks %q:\n%s", event, note, context)
			}
		})
	}
}

// A skill whose rules arrive as notes is named by no hint to load it, so
// Claude never gets a rule twice. With the notes off, the hint is back.
func TestNoHintNamesASkillTheNotesCover(t *testing.T) {
	t.Parallel()
	const noted, hinted = "engineering-fundamentals", "go-patterns"
	for _, tc := range []struct {
		name, overlay string
		named         bool
	}{
		{"with the notes on", "", false},
		{"with the notes off", "disabled_rules: [skills-nudge]\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.overlay(tc.overlay)
			testutil.Write(t, k.paths.LogFile(kitlog.Skills), "")
			dir := repo(t, filepath.Join(k.home, "proj"))
			testutil.Put(t, dir, "a.go", "package a\n")
			start := k.run("inject-context", map[string]any{"hook_event_name": "SessionStart", "session_id": "s1", "source": "startup", "cwd": dir})
			agent := k.run("inject-subagent-context", map[string]any{"hook_event_name": "SubagentStart", "session_id": "s1", "agent_id": "a1", "cwd": dir})
			for name, r := range map[string]result{"the session's start": start, "an agent's start": agent} {
				_, block, _ := strings.Cut(r.Output, "<suggested-skills>")
				if !strings.Contains(block, hinted) {
					t.Errorf("%s doesn't suggest %s:\n%s", name, hinted, r.Output)
				}
				if got := strings.Contains(block, noted); got != tc.named {
					t.Errorf("%s suggests %s = %v, want %v:\n%s", name, noted, got, tc.named, block)
				}
			}
			if tc.named {
				return
			}
			nudge := k.run("skills-nudge", editPayload("Read", filepath.Join(dir, "a.go"), "s1", dir))
			nudge.Has(t, hinted+" covers this file")
			nudge.Lacks(t, noted+" covers this file")
		})
	}
}

// Claude Code cuts what one hook prints past its limit, so a note with no
// room left waits for a later call, and isn't marked as sent.
func TestANoteWithNoRoomWaitsForALaterCall(t *testing.T) {
	t.Parallel()
	k := noteKit(t, "")
	long := strings.Repeat("Read this rule. ", 400) // 6,400 characters, so two don't fit
	testutil.Put(t, k.paths.Root, "skills/a/reference/code.md", sourceRule+" "+long)
	testutil.Put(t, k.paths.Root, "skills/a/reference/docs.md", markdownRule+" "+long)
	dir := repo(t, filepath.Join(k.home, "proj"))
	bash := map[string]any{"tool_name": "Bash", "session_id": "s1", "cwd": dir, "tool_input": map[string]any{"command": "cat"}}
	both := []string{filepath.Join(dir, "a.go"), filepath.Join(dir, "README.md")}

	first := k.run("rule-notes", bash, both...)
	first.Has(t, sourceRule)
	first.Lacks(t, markdownRule)
	if _, context := contextOf(t, first); len(context) > contextRoom {
		t.Errorf("one call printed %d bytes, over %d", len(context), contextRoom)
	}
	second := k.run("rule-notes", bash, both...)
	second.Has(t, markdownRule)
	second.Lacks(t, sourceRule)
}

// With guard_skills on, the gate asks for the skill, so the hint names it too.
func TestHintsNameANotedSkillTheGateAsksFor(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.overlay("guard_skills: true\n")
	testutil.Write(t, k.paths.LogFile(kitlog.Skills), "")
	dir := repo(t, filepath.Join(k.home, "proj"))
	testutil.Put(t, dir, "a.go", "package a\n")
	k.run("skills-nudge", editPayload("Read", filepath.Join(dir, "a.go"), "s1", dir)).Has(t, "engineering-fundamentals covers this file")
	k.run("inject-context", map[string]any{"hook_event_name": "SessionStart", "session_id": "s1", "source": "startup", "cwd": dir}).
		Has(t, "engineering-fundamentals: ")
}

// An overlay may add one file of a pattern skill to a note. The rest of that
// skill still needs its hint.
func TestAnOverlaysNoteFileLeavesItsSkillsHint(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.overlay("rule_notes: {planning: [skills/go-patterns/reference/practices.md]}\n")
	testutil.Write(t, k.paths.LogFile(kitlog.Skills), "")
	dir := repo(t, filepath.Join(k.home, "proj"))
	r := k.run("skills-nudge", editPayload("Read", filepath.Join(dir, "a.go"), "s1", dir))
	r.Has(t, "go-patterns covers this file")
	r.Lacks(t, "engineering-fundamentals covers this file")
}
