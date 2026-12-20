package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/gapfill"
	"github.com/ku5ic/claude-kit/go/internal/sources"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// reviewEnv is one review-checks case: a git repo whose package.json has a
// lint script classified as a lint check, a recording npm first on PATH,
// and the reviewer's transcript.
type reviewEnv struct {
	k                          *sandbox
	project, calls, transcript string
}

// Not parallel: each case puts its recording npm on PATH.
func TestReviewChecks(t *testing.T) {
	// setup writes the fork's .forked-skill.json sidecar unless it is "";
	// npm runs body, so "exit 1" fails the lint gate.
	setup := func(t *testing.T, sidecar, body string) reviewEnv {
		tmp := t.TempDir()
		e := reviewEnv{k: newSandbox(t), project: filepath.Join(tmp, "project"), calls: filepath.Join(tmp, "npm.calls"),
			transcript: filepath.Join(tmp, "agent-x.jsonl")}
		testutil.Mkdir(t, e.project)
		testutil.Git(t, e.project, "init", "-q", "-b", "main")
		testutil.Write(t, filepath.Join(e.project, "package.json"), `{"scripts":{"lint":"eslint ."}}`+"\n")
		testutil.FakeTool(t, filepath.Join(tmp, "stubs", "npm"), e.calls, body)
		t.Setenv("PATH", filepath.Join(tmp, "stubs")+":"+os.Getenv("PATH"))
		lint := sources.Entry{Source: "package-scripts", File: "package.json", Name: "lint", Dir: ".", Body: sources.Body{Text: "eslint ."}}
		e.k.classify(e.project, envelope(t, []map[string]any{verdict(lint, map[string]any{"role": "check", "kind": "lint"})}, nil, nil))
		testutil.Write(t, e.transcript, "")
		if sidecar != "" {
			testutil.Write(t, filepath.Join(tmp, "agent-x.forked-skill.json"), sidecar)
		}
		return e
	}
	// stop is the SubagentStop payload; a parent transcript is sent when set.
	stop := func(e reviewEnv, cwd, parent string) result {
		p := map[string]any{"hook_event_name": "SubagentStop", "agent_type": "general-purpose",
			"agent_transcript_path": e.transcript, "stop_hook_active": false, "cwd": cwd}
		if parent != "" {
			p["transcript_path"] = parent
		}
		return e.k.run("review-checks", p)
	}
	// ran wants the full gate to have run the lint script and shown the user
	// every verdict.
	ran := func(t *testing.T, e reviewEnv, r result) map[string]string {
		t.Helper()
		r.Want(t, 0)
		var out map[string]string
		if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil || !strings.HasPrefix(out["systemMessage"], "kit full gate: ") {
			t.Errorf("want a receipt for the user:\n%s", r.Output)
		}
		if calls := testutil.Calls(t, e.calls); !strings.Contains(strings.Join(calls, "\n"), "run lint") {
			t.Errorf("npm calls %q, want run lint", calls)
		}
		return out
	}
	quiet := func(t *testing.T, e reviewEnv, r result) {
		t.Helper()
		r.Want(t, 0)
		r.Empty(t)
		if calls := testutil.Calls(t, e.calls); calls != nil {
			t.Errorf("ran: %s", calls)
		}
	}

	t.Run("a review of the checkout runs the full gate and keeps the tree it checked", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, "")
		out := ran(t, e, stop(e, e.project, ""))
		if out["decision"] != "" || !strings.HasPrefix(out["systemMessage"], "kit full gate: 0 failed, 1 skipped, 1 passed") ||
			!strings.Contains(out["systemMessage"], "\n  pass  lint") {
			t.Errorf("a pass lets the reviewer stop: %+v", out)
		}
		if _, err := os.Stat(cache.FullGateTree(e.k.paths.CacheDir(), testutil.Physical(t, e.project))); err != nil {
			t.Errorf("the checked tree wasn't kept: %v", err)
		}
	})
	// second adds a second package.json script, with its verdict, beside lint.
	lint := sources.Entry{Source: "package-scripts", File: "package.json", Name: "lint", Dir: ".", Body: sources.Body{Text: "eslint ."}}
	second := func(t *testing.T, e reviewEnv, name, body string, v map[string]any) {
		testutil.Write(t, filepath.Join(e.project, "package.json"), `{"scripts":{"lint":"eslint .","`+name+`":"`+body+`"}}`+"\n")
		other := sources.Entry{Source: "package-scripts", File: "package.json", Name: name, Dir: ".", Body: sources.Body{Text: body}}
		e.k.classify(e.project, envelope(t, []map[string]any{verdict(lint, map[string]any{"role": "check", "kind": "lint"}), verdict(other, v)}, nil, nil))
	}
	t.Run("a review checks the whole tree, not only what changed since the git base", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, "")
		// Its own entry: gapfill asks only for verdicts its cache lacks, so
		// setup's lint verdict can't gain a file form.
		testutil.Write(t, filepath.Join(e.project, "package.json"), `{"scripts":{"style":"eslint ."}}`+"\n")
		style := sources.Entry{Source: "package-scripts", File: "package.json", Name: "style", Dir: ".", Body: sources.Body{Text: "eslint ."}}
		e.k.classify(e.project, envelope(t, []map[string]any{verdict(style, map[string]any{"role": "check", "kind": "lint", "file_form": "eslint {files}", "globs": []string{"*.ts"}})}, nil, nil))
		testutil.Git(t, e.project, "add", "-A")
		testutil.Git(t, e.project, "commit", "-qm", "init")
		testutil.Git(t, e.project, "switch", "-qc", "feature")
		r := stop(e, e.project, "")
		r.Want(t, 0)
		if calls := testutil.Calls(t, e.calls); !strings.Contains(strings.Join(calls, "\n"), "run style") || strings.Contains(r.Stdout, "nothing changed since") {
			t.Errorf("want the style check run whole, though nothing changed since main; npm calls %q:\n%s", calls, r.Stdout)
		}
	})
	kept := func(e reviewEnv) bool {
		_, err := os.Stat(cache.FullGateTree(e.k.paths.CacheDir(), testutil.Physical(t, e.project)))
		return err == nil
	}
	t.Run("a gate skipped for one another gate's run covers still keeps the tree", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, "")
		second(t, e, "lint:all", "eslint .", map[string]any{"role": "check", "kind": "lint", "covered_by": gapfill.Key(lint)})
		out := ran(t, e, stop(e, e.project, ""))
		if !strings.Contains(out["systemMessage"], "covered by lint") || !kept(e) {
			t.Errorf("want a covered skip and the tree kept: %+v", out)
		}
	})
	t.Run("a gate skipped unchecked keeps no tree, so Stop checks it again", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, `case "$*" in *typecheck*) exit 127;; esac`)
		second(t, e, "typecheck", "tsc --noEmit", map[string]any{"role": "check", "kind": "typecheck"})
		out := ran(t, e, stop(e, e.project, ""))
		if !strings.Contains(out["systemMessage"], "not installed") || kept(e) {
			t.Errorf("want an unchecked skip and no tree kept: %+v", out)
		}
	})
	t.Run("a failing gate sends the reviewer back with it", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, "exit 1")
		out := ran(t, e, stop(e, e.project, ""))
		if out["decision"] != "block" || !strings.Contains(out["reason"], "FAIL lint (package.json: lint)") ||
			out["systemMessage"] != "kit full gate: 1 failed, 1 skipped, 0 passed\n\n  FAIL  lint (package.json: lint)" {
			t.Errorf("want a block naming the failure: %+v", out)
		}
		if _, err := os.Stat(cache.FullGateTree(e.k.paths.CacheDir(), testutil.Physical(t, e.project))); err == nil {
			t.Error("a failed tree was kept, so Stop would skip a known failure")
		}
	})
	t.Run("a review of a PR checked out in a worktree is left to its CI", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, "")
		testutil.AppendJSONL(t, e.transcript, testutil.ToolUse("t1", "Bash", map[string]any{"command": `git worktree add --detach "$(kit scratch-dir)/review-7"`}))
		quiet(t, e, stop(e, e.project, ""))
	})
	t.Run("git -C or EnterWorktree is a worktree review too", func(t *testing.T) {
		for _, call := range []map[string]any{
			testutil.ToolUse("t1", "Bash", map[string]any{"command": "cd /x && git -C /repo worktree add --detach /tmp/review-7"}),
			testutil.ToolUse("t1", "Bash", map[string]any{"command": `git -C "$REPO" worktree add --detach "$(kit scratch-dir)/review-7"`}),
			testutil.ToolUse("t1", "EnterWorktree", map[string]any{"name": "review-7"}),
		} {
			e := setup(t, `{"skillName":"code-review"}`, "")
			testutil.AppendJSONL(t, e.transcript, call)
			quiet(t, e, stop(e, e.project, ""))
		}
	})
	t.Run("a command that only quotes git worktree add is no worktree review", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, "")
		testutil.AppendJSONL(t, e.transcript, testutil.ToolUse("t1", "Bash", map[string]any{"command": `rg -n "git worktree add" rules/`}))
		ran(t, e, stop(e, e.project, ""))
	})
	t.Run("a review outside any project stops freely", func(t *testing.T) {
		e := setup(t, `{"skillName":"code-review"}`, "")
		quiet(t, e, stop(e, t.TempDir(), ""))
	})
	t.Run("another forked skill stops freely", func(t *testing.T) {
		e := setup(t, `{"skillName":"simplify"}`, "")
		quiet(t, e, stop(e, e.project, ""))
	})
	t.Run("a plain subagent, with no sidecar, stops freely", func(t *testing.T) {
		e := setup(t, "", "")
		quiet(t, e, stop(e, e.project, ""))
	})

	// A model-invoked foreground fork writes no .forked-skill.json; the
	// parent's pending Skill call names it.
	parent := func(t *testing.T, lines ...any) string {
		path := filepath.Join(t.TempDir(), "parent.jsonl")
		testutil.AppendJSONL(t, path, lines...)
		return path
	}
	skillCall := testutil.ToolUse("s1", "Skill", map[string]any{"skill": "code-review"})
	t.Run("a fork with no sidecar is a review when the parent's code-review Skill call is pending", func(t *testing.T) {
		e := setup(t, "", "")
		ran(t, e, stop(e, e.project, parent(t, skillCall)))
	})
	t.Run("a subagent after a finished review call stops freely", func(t *testing.T) {
		e := setup(t, "", "")
		done := testutil.ToolResult("s1", `Skill "code-review" completed (forked execution).`)
		quiet(t, e, stop(e, e.project, parent(t, skillCall, done)))
	})
}

// With no sidecar, a foreground fork counts as /code-review only while
// the parent's code-review Skill call has no result, a result line that
// names the skill or not.
func TestForkedSkillReadsThePendingReviewCall(t *testing.T) {
	t.Parallel()
	agent := filepath.Join(t.TempDir(), "agent.jsonl")
	call := testutil.ToolUse("toolu_review", "Skill", map[string]any{"skill": "code-review"})
	for _, tc := range []struct {
		name  string
		lines []any
		want  string
	}{
		{"a call with no result is pending", []any{call}, "code-review"},
		{"a result names the call by id only", []any{call, testutil.ToolResult("toolu_review", "done")}, ""},
	} {
		parent := filepath.Join(t.TempDir(), "parent.jsonl")
		testutil.AppendJSONL(t, parent, tc.lines...)
		if got := forkedSkill(agent, parent); got != tc.want {
			t.Errorf("%s: forkedSkill = %q, want %q", tc.name, got, tc.want)
		}
	}
}
