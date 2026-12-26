package hooks

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// Each rule a /config row turns off stops its own effect, and every other
// check on the same call still runs. other is empty where nothing else reads
// the call.
func TestARuleTurnedOffStopsOnlyItself(t *testing.T) {
	t.Parallel()
	const (
		deadRef  = "src/stop.go:40"
		goSkill  = "go-patterns covers this file"
		adrTitle = "Hooks in Go"
	)
	// write is a Write of text to rel, in a repo with an ADR that cites it.
	write := func(rel, text string) func(*testing.T, string) result {
		return func(t *testing.T, overlay string) result {
			k := newSandbox(t)
			k.overlay(overlay)
			// skills-nudge says nothing with no skills log.
			testutil.Write(t, k.paths.LogFile(kitlog.Skills), "")
			dir := repo(t, filepath.Join(k.home, "proj"))
			testutil.Put(t, dir, "app.css", "@import \"tailwindcss\";\n@theme { --color-brand-500: #2563eb; }\n")
			testutil.Put(t, dir, "docs/adr/0001-x.md", "# 1. "+adrTitle+"\n\n## Status\n\nAccepted\n\n## Decision\n\nWe keep `"+rel+"`.\n")
			call := toolCall("Write", map[string]any{"file_path": filepath.Join(dir, rel), "content": text})
			call["cwd"] = dir
			return k.run("guard-dispatch", call)
		}
	}
	card := write("Card.tsx", "// "+tell+"\nexport const Card = () => <div className=\"bg-primary-600\" />\n")
	goTest := write("pkg/a_test.go", "package a\n\nfunc TestA(t *testing.T) {\n\tt.Skip(\"flaky\")\n}\n")
	goFile := write("pkg/a.go", "package a\n\n// "+tell+"\n")
	// submit sends a plan with a dead reference and an unconfirmed claim, which
	// the verifier reads only once the plan was critiqued.
	submit := func(t *testing.T, overlay string, critiqued bool) result {
		k := newSandbox(t)
		k.verifier(overlay, claim)
		dir := repo(t, filepath.Join(k.home, "proj"))
		testutil.Put(t, dir, "src/stop.go", "a\n")
		file, transcript := filepath.Join(dir, ".claude/plans/plan-x.md"), filepath.Join(k.home, "session.jsonl")
		testutil.AppendJSONL(t, transcript, testutil.ToolUse("w", "Write", map[string]any{"file_path": file}))
		if critiqued {
			testutil.AppendJSONL(t, transcript, testutil.ToolUse("c", "Agent", map[string]any{"subagent_type": "kit:plan-critic"}))
		}
		return k.run("plan-dispatch", map[string]any{"hook_event_name": "PreToolUse", "session_id": "s", "cwd": dir, "tool_name": "ExitPlanMode",
			"transcript_path": transcript, "tool_input": map[string]any{"plan": easyTop + "- " + deadRef + " returns early.\n\n" + claim, "planFilePath": file}})
	}
	plan := func(t *testing.T, overlay string) result { return submit(t, overlay, false) }
	post := func(t *testing.T, overlay string) result {
		k := newSandbox(t)
		k.overlay(overlay)
		return k.run("connector-dispatch", toolCall("mcp__github__add_issue_comment", map[string]any{"body": tell + "\n\nClaude-Session: x"}))
	}

	cases := map[string]struct {
		own, other string
		run        func(t *testing.T, overlay string) result
	}{
		"slop":               {"rule  slop", adrTitle, goFile},
		"ui-undefined-token": {"--color-primary-600", "rule  slop", card},
		"weaken":             {"weakens a check", goSkill, goTest},
		"skills-nudge":       {goSkill, adrTitle, goFile},
		"adr-nudge":          {adrTitle, goSkill, goFile},
		"plan-critic":        {"kit:plan-critic", deadRef, plan},
		"citations":          {deadRef, "kit:plan-critic", plan},
		"ai-attribution":     {"AI attribution", "rule  slop", post},
		"claims":             {"git log -S Foo", deadRef, func(t *testing.T, overlay string) result { return submit(t, overlay, true) }},
		"plan-changes": {"rule  plan-changes", "", func(t *testing.T, overlay string) result {
			e := planChangesSetup(t)
			e.overlay(overlay)
			e.submit(planV1)
			return e.submit(planV2)
		}},
		"plan-done": {"rule  plan-done", "1 of 1 checks failed", func(t *testing.T, overlay string) result {
			e := stopSetup(t)
			testutil.Touch(t, e.path("fail"))
			e.k.overlay(read(t, e.k.paths.Overlay) + overlay)
			e.turn("Edit", e.path("a.ts"), e.plan("## Steps\n\n- [x] 1. a\n"))
			return e.stop(false)
		}},
		"review-pick": {"rule  review-pick", "", func(t *testing.T, overlay string) result {
			e := stopSetup(t)
			e.k.overlay(overlay)
			e.turn("Edit", e.path("a.ts"))
			e.review()
			e.finish("<tool-use-id>toolu_r1</tool-use-id>", "completed")
			call := editPayload("Edit", e.path("a.ts"), "s1", e.repo)
			call["transcript_path"] = e.transcript
			return e.k.run("review-pick", call)
		}},
		"chat-slop": {"The last reply held AI tells", "", func(t *testing.T, overlay string) result {
			k := newSandbox(t)
			k.overlay(overlay)
			k.run("chat-slop", chatStop(tell))
			return k.run("chat-slop", chatPrompt)
		}},
		"scratch-rotate": {"pruned", "<tooling>", func(t *testing.T, overlay string) result {
			e := contextSetup(t)
			e.overlay(overlay)
			old := filepath.Join(e.claude, "scratch", "old.md")
			testutil.Write(t, old, "")
			testutil.Age(t, 40*24*time.Hour, old)
			r := e.inject("s1", "")
			if _, err := os.Stat(old); err != nil {
				r.Output += "pruned"
			}
			return r
		}},
	}
	for key, choices := range config.Rows {
		for _, choice := range choices {
			if _, ok := cases[choice.Rule]; choice.Off && choice.Rule != "" && !ok {
				t.Errorf("the %s row turns off %s, which no case here covers", key, choice.Rule)
			}
		}
	}
	for rule, tc := range cases {
		t.Run(rule, func(t *testing.T) {
			t.Parallel()
			tc.run(t, "").Has(t, tc.own)
			off := tc.run(t, "disabled_rules: ["+rule+"]\n")
			off.Lacks(t, tc.own)
			off.Has(t, tc.other)
		})
	}
}
