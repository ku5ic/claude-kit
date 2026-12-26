package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// agentStart is a SubagentStart payload for agent, "" for one without an id.
func agentStart(t *testing.T, agent string) map[string]any {
	p := map[string]any{"hook_event_name": "SubagentStart", "session_id": "s1", "cwd": t.TempDir()}
	if agent != "" {
		p["agent_id"] = agent
	}
	return p
}

// InjectContext logs the rules as loaded for the sources ruleSources lists, so
// hooks.json must run the hooks that print them for the same ones.
func TestRuleSourcesMatchHooksJSON(t *testing.T) {
	t.Parallel()
	var file struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct{ Command string }
		}
	}
	if err := json.Unmarshal([]byte(testutil.Read(t, "../../../hooks/hooks.json")), &file); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"inject-rules", "inject-more-rules"} {
		found := false
		for _, group := range file.Hooks["SessionStart"] {
			for _, h := range group.Hooks {
				if strings.HasSuffix(h.Command, " hook "+name) {
					found = true
					if want := strings.Join(ruleSources, "|"); group.Matcher != want {
						t.Errorf("SessionStart runs %s on %q, want %q", name, group.Matcher, want)
					}
				}
			}
		}
		if !found {
			t.Errorf("SessionStart doesn't run %s", name)
		}
	}
}

func TestRulesGate(t *testing.T) {
	t.Parallel()
	// mainLoad is a skills.jsonl line: kit-rules loaded in session s1 by the
	// Skill tool in the main session.
	const mainLoad = `{"event":"PostToolUse","session_id":"s1","skill_file":"kit:kit-rules","tool_name":"Skill"}`
	setup := func(t *testing.T, log string) *sandbox {
		k := newPlugin(t)
		k.kitYML("")
		testutil.Write(t, k.paths.LogFile(kitlog.Skills), log)
		return k
	}
	call := func(k *sandbox, tool, agent string, input map[string]any) result {
		p := map[string]any{"hook_event_name": "PreToolUse", "session_id": "s1", "tool_name": tool, "tool_input": input}
		if agent != "" {
			p["agent_id"] = agent
		}
		return k.run("rules-gate", p)
	}
	bash := map[string]any{"command": "ls"}

	t.Run("a tool call before the load is denied, naming how to load it", func(t *testing.T) {
		t.Parallel()
		r := call(setup(t, ""), "Bash", "", bash)
		r.Denied(t)
		r.Has(t, "the kit-rules skill isn't loaded yet", "Loading a skill isn't enough.", "rule  rules-gate")
	})
	t.Run("the Skill tool, a Read of the skill, and a hand-back pass before the load", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		call(k, "Skill", "", map[string]any{"skill": "kit:kit-rules"}).Allowed(t)
		call(k, "Read", "a1", map[string]any{"file_path": filepath.Join(k.paths.Root, "skills", "kit-rules", "reference", "output.md")}).Allowed(t)
		call(k, "SubagentHandback", "a1", map[string]any{"message": "done"}).Allowed(t)
		call(k, "StructuredOutput", "a1", map[string]any{"line": "done"}).Allowed(t)
		call(k, "Read", "", map[string]any{"file_path": filepath.Join(k.paths.Root, "skills", "go-patterns", "SKILL.md")}).Denied(t)
	})
	t.Run("a logged Read of a SKILL.md outside the skills dirs loads nothing", func(t *testing.T) {
		t.Parallel()
		k := setup(t, `{"event":"PostToolUse","session_id":"s1","skill_file":"/Users/foo/notes/skills/kit-rules/SKILL.md","tool_name":"Read"}`+"\n")
		call(k, "Bash", "", bash).Denied(t)
	})
	t.Run("a Read of a kit-rules folder outside the skills dirs is denied", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		call(k, "Read", "", map[string]any{"file_path": "/Users/foo/notes/skills/kit-rules/secret.txt"}).Denied(t)
		call(k, "Read", "", map[string]any{"file_path": filepath.Join(k.paths.Root, "skills", "kit-rules", "..", "..", "secret.txt")}).Denied(t)
	})
	t.Run("the main session's load lets it through, and not a subagent that didn't load it", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		call(k, "Bash", "", bash).Allowed(t)
		call(k, "Bash", "a1", bash).Denied(t)
	})
	t.Run("a subagent with no Skill tool loads by Read, for itself alone", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		testutil.Write(t, k.paths.LogFile(kitlog.Skills), `{"event":"PostToolUse","session_id":"s1","agent_id":"a1","skill_file":"`+filepath.Join(k.paths.Root, "skills", "kit-rules", "SKILL.md")+`","tool_name":"Read"}`+"\n")
		call(k, "Grep", "a1", map[string]any{"pattern": "x"}).Allowed(t)
		call(k, "Bash", "", bash).Denied(t)
		call(k, "Bash", "a2", bash).Denied(t)
	})
	// started is a session transcript whose subagent a1 began with lines.
	started := func(t *testing.T, lines ...string) string {
		main := filepath.Join(t.TempDir(), "s1.jsonl")
		testutil.Write(t, main, "")
		testutil.Write(t, filepath.Join(strings.TrimSuffix(main, ".jsonl"), "subagents", "agent-a1.jsonl"), strings.Join(lines, "\n")+"\n")
		return main
	}
	inAgent := func(k *sandbox, main string) result {
		return k.run("rules-gate", map[string]any{"hook_event_name": "PreToolUse", "session_id": "s1", "agent_id": "a1",
			"agent_type": "web-fetch", "transcript_path": main, "tool_name": "WebFetch", "tool_input": map[string]any{"url": "https://example.com"}})
	}
	shape := func(tools ...string) string {
		var named []map[string]any
		for _, tool := range tools {
			named = append(named, map[string]any{"name": tool})
		}
		line, _ := json.Marshal(map[string]any{"type": "api-request-shape", "shape": map[string]any{"system": []any{}, "tools": named}})
		return string(line)
	}
	const prompt = `{"type":"user","message":{"role":"user","content":"Fetch it."}}`
	t.Run("an agent Claude Code gave neither Skill nor Read passes, logged", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		inAgent(k, started(t, prompt, shape("WebFetch", "SubagentHandback"))).Allowed(t)
		if log := testutil.Read(t, k.paths.LogFile(kitlog.Guards)); !strings.Contains(log, "rules-gate-unloadable") {
			t.Errorf("guards log lacks the skip:\n%s", log)
		}
	})
	t.Run("an agent given Read or Skill is still gated", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		inAgent(k, started(t, prompt, shape("WebFetch", "Read"))).Denied(t)
		inAgent(k, started(t, prompt, shape("WebFetch", "Skill"))).Denied(t)
	})
	t.Run("an agent whose tools can't be read is gated", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		inAgent(k, started(t, prompt)).Denied(t)
		inAgent(k, filepath.Join(t.TempDir(), "none.jsonl")).Denied(t)
	})
	t.Run("the deny names only the load the agent was given", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		skill := filepath.Join(k.paths.Root, "skills", "kit-rules", "SKILL.md")
		r := inAgent(k, started(t, prompt, shape("WebFetch", "Read")))
		r.Has(t, "Read "+skill+" now")
		r.Lacks(t, "Skill tool")
		r = inAgent(k, started(t, prompt, shape("WebFetch", "Skill")))
		r.Has(t, "call the Skill tool now")
		r.Lacks(t, "Read "+skill)
	})
	// startAgent is agent's first start hook, agent "" for a payload without one.
	startAgent := func(t *testing.T, k *sandbox, agent string) result {
		return k.run("inject-rules", agentStart(t, agent))
	}
	t.Run("a subagent the start hook gave the rules passes its first call", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		testutil.Write(t, filepath.Join(k.paths.Root, "skills", "kit-rules", "SKILL.md"), "# Kit rules\n\nRead every file in this table.\n")
		r := startAgent(t, k, "a1")
		r.Has(t, `<required-skill name=\"kit-rules\">`, "Base directory for this skill: "+filepath.Join(k.paths.Root, "skills", "kit-rules"), "# Kit rules")
		call(k, "Bash", "a1", bash).Allowed(t)
		call(k, "Bash", "a2", bash).Denied(t)
		call(k, "Bash", "", bash).Denied(t)
		// With no agent_id there's no one to log the load for.
		r = startAgent(t, k, "")
		r.Lacks(t, "<required-skill ")
		r.Has(t, "in these skills: kit-rules. ")
	})
	t.Run("rules too big for the context aren't injected or logged as loaded", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		testutil.Write(t, filepath.Join(k.paths.Root, "skills", "kit-rules", "SKILL.md"), "# Kit rules\n\n"+strings.Repeat("x", contextRoom)+"\n")
		startAgent(t, k, "a1").Lacks(t, "<required-skill ")
		call(k, "Bash", "a1", bash).Denied(t)
	})
	t.Run("one skill too big for the context is named, and the others are injected", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		k.kitYML("global_skills: [big, small]\n")
		for name, body := range map[string]string{"kit-rules": "# Kit rules", "big": strings.Repeat("x", contextRoom), "small": "# Small"} {
			testutil.Write(t, filepath.Join(k.paths.Root, "skills", name, "SKILL.md"), body+"\n")
		}
		r := startAgent(t, k, "a1")
		r.Has(t, `<required-skill name=\"kit-rules\">`, `<required-skill name=\"small\">`, "in these skills: big. The rules gate denies")
		r.Lacks(t, `<required-skill name=\"big\">`)
		if n := strings.Count(r.Output, "Loading a skill isn't enough."); n != 1 {
			t.Errorf("the subagent is told %d times that loading isn't enough, want once:\n%s", n, r.Output)
		}
		denied := call(k, "Bash", "a1", bash)
		denied.Denied(t)
		denied.Has(t, "the big skill isn't loaded yet")
	})
	// bodies gives each skill a SKILL.md of n bytes.
	bodies := func(t *testing.T, k *sandbox, n int, skills ...string) {
		for _, skill := range skills {
			testutil.Write(t, filepath.Join(k.paths.Root, "skills", skill, "SKILL.md"), "# "+skill+"\n"+strings.Repeat("x", n)+"\n")
		}
	}
	t.Run("a skill the first start hook has no room for comes in with the second", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		k.kitYML("global_skills: [second]\n")
		bodies(t, k, contextRoom/2, "kit-rules", "second")
		first, more := startAgent(t, k, "a1"), k.run("inject-more-rules", agentStart(t, "a1"))
		first.Has(t, `<required-skill name=\"kit-rules\">`)
		first.Lacks(t, "second")
		more.Has(t, `<required-skill name=\"second\">`)
		more.Lacks(t, `<required-skill name=\"kit-rules\">`)
		call(k, "Bash", "a1", bash).Allowed(t)
	})
	t.Run("the second start hook says nothing when the first has room for all", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		bodies(t, k, 10, "kit-rules")
		if r := k.run("inject-more-rules", agentStart(t, "a1")); r.Output != "" {
			t.Errorf("got output:\n%s", r.Output)
		}
	})
	t.Run("a kit agent is told to read its own list, and any other each file before its work", func(t *testing.T) {
		t.Parallel()
		const own, each = "replaces each skill's", "table names before the work it covers"
		for _, gate := range []string{"", "disabled_rules: [rules-gate]\n"} {
			k := setup(t, "")
			k.kitYML(gate)
			bodies(t, k, 10, "kit-rules")
			for agent, want := range map[string]string{"kit:auditor": own, "auditor": each, "general-purpose": each, "": each} {
				start := agentStart(t, "a1")
				start["agent_type"] = agent
				r := k.run("inject-rules", start)
				r.Has(t, want)
				r.Lacks(t, map[string]string{own: each, each: own}[want], "as soon as the skill loads")
				if body := strings.Index(r.Output, "</required-skill>"); want == own && strings.Index(r.Output, own) < body {
					t.Errorf("%s is told of its list before the skills whose tables it replaces:\n%s", agent, r.Output)
				}
			}
		}
	})
	t.Run("a mistyped global_skills name is named, and the others are injected", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		k.kitYML("global_skills: [slop-pattern]\n")
		testutil.Write(t, filepath.Join(k.paths.Root, "skills", "kit-rules", "SKILL.md"), "# Kit rules\n")
		startAgent(t, k, "a1").Has(t, `<required-skill name=\"kit-rules\">`, "in these skills: slop-pattern. ")
	})
	t.Run("a project's skill is injected only from a SKILL.md inside the project", func(t *testing.T) {
		t.Parallel()
		// Each links the skill named mine to where its text is, and gives that place.
		tests := map[string]struct {
			links map[string]string // link, from the project's root: its target
			holds string            // the file with the skill's text, from the project's root
			want  bool
		}{
			"its own file":                          {holds: ".claude/skills/mine/SKILL.md", want: true},
			"a skills folder kept elsewhere in it":  {links: map[string]string{".claude/skills": "../agents"}, holds: "agents/mine/SKILL.md", want: true},
			"a file linked to another skill's":      {links: map[string]string{".claude/skills/mine/SKILL.md": "../../../agents/SKILL.md"}, holds: "agents/SKILL.md", want: true},
			"a file linked out":                     {links: map[string]string{".claude/skills/mine/SKILL.md": "../../../../out/SKILL.md"}, holds: "../out/SKILL.md"},
			"a file linked to the project's .env":   {links: map[string]string{".claude/skills/mine/SKILL.md": "../../../.env"}, holds: ".env"},
			"its folder linked out":                 {links: map[string]string{".claude/skills/mine": "../../../out"}, holds: "../out/SKILL.md"},
			"the skills folder linked out":          {links: map[string]string{".claude/skills": "../../out"}, holds: "../out/mine/SKILL.md"},
			".claude linked out":                    {links: map[string]string{".claude": "../out"}, holds: "../out/skills/mine/SKILL.md"},
			"a link through a folder linked deeper": {links: map[string]string{".claude/skills/mine": "../../a/b/c/d", "a/b/c/d/SKILL.md": "../../../../../out/SKILL.md"}, holds: "../out/SKILL.md"},
		}
		for name, tt := range tests {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				k := setup(t, "")
				k.kitYML("global_skills: [mine]\n")
				bodies(t, k, 10, "kit-rules")
				proj := filepath.Join(testutil.Physical(t, t.TempDir()), "proj")
				testutil.Mkdir(t, filepath.Join(proj, ".git"))
				testutil.Write(t, filepath.Join(proj, tt.holds), "TEXT OF MINE\n")
				for link, target := range tt.links {
					testutil.Mkdir(t, filepath.Dir(filepath.Join(proj, link)))
					if strings.HasSuffix(link, "d/SKILL.md") {
						testutil.Mkdir(t, filepath.Join(proj, "a/b/c/d"))
					}
					if err := os.Symlink(target, filepath.Join(proj, link)); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := os.Stat(filepath.Join(proj, ".claude/skills/mine/SKILL.md")); err != nil {
					t.Fatalf("the skill can't be reached, so refusing it proves nothing: %v", err)
				}
				for _, start := range []map[string]any{agentStart(t, "a1"), {"hook_event_name": "SessionStart", "source": "startup", "session_id": "s1"}} {
					start["cwd"] = proj
					r := k.run("inject-rules", start)
					if got := strings.Contains(r.Output, "TEXT OF MINE"); got != tt.want {
						t.Errorf("%s: injected %v, want %v\n%s", start["hook_event_name"], got, tt.want, r.Output)
					}
					if !tt.want {
						r.Has(t, "in these skills: mine. The rules gate denies")
					}
				}
			})
		}
	})
	t.Run("the user's own skill is injected wherever its folder is linked", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		k.kitYML("global_skills: [mine]\n")
		bodies(t, k, 10, "kit-rules")
		dotfiles := t.TempDir()
		testutil.Write(t, filepath.Join(dotfiles, "SKILL.md"), "TEXT OF MINE\n")
		testutil.Mkdir(t, filepath.Join(k.claude, "skills"))
		if err := os.Symlink(dotfiles, filepath.Join(k.claude, "skills", "mine")); err != nil {
			t.Fatal(err)
		}
		startAgent(t, k, "a1").Has(t, "TEXT OF MINE")
	})
	t.Run("no rules are injected while the gate is off", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		k.kitYML("disabled_rules: [rules-gate]\n")
		r := startAgent(t, k, "a1")
		r.Lacks(t, "<required-skill ")
		r.Has(t, "in these skills: kit-rules. Each loads through the Skill tool.")
		if log := testutil.Read(t, k.paths.LogFile(kitlog.Skills)); strings.Contains(log, kitlog.EventInjectedSkill) {
			t.Errorf("an injection was logged with the gate off:\n%s", log)
		}
	})
	t.Run("a fork counts its parent's load", func(t *testing.T) {
		t.Parallel()
		fork := `{"type":"fork-context-ref","agentId":"a1"}`
		inAgent(setup(t, mainLoad+"\n"), started(t, fork, prompt)).Allowed(t)
		inAgent(setup(t, ""), started(t, fork, prompt)).Denied(t)
	})
	t.Run("no session_id lets the call through, telling the user", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		k.failsOpen = true
		r := k.run("rules-gate", map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": bash})
		r.Allowed(t)
		r.Has(t, "kit rules-gate: FAILED OPEN")
	})
	t.Run("no skills log counts as nothing loaded", func(t *testing.T) {
		t.Parallel()
		k := newPlugin(t)
		k.kitYML("")
		r := call(k, "Bash", "", bash)
		r.Denied(t)
		r.Has(t, "the kit-rules skill isn't loaded yet")
	})
	t.Run("no skills log after a Skill call lets the call through, telling the user", func(t *testing.T) {
		t.Parallel()
		k := newPlugin(t)
		k.kitYML("")
		k.failsOpen = true
		main := filepath.Join(t.TempDir(), "s1.jsonl")
		line, _ := json.Marshal(testutil.ToolUse("toolu_s1", "Skill", map[string]any{"skill": "kit:kit-rules"}))
		testutil.Write(t, main, string(line)+"\n")
		r := k.run("rules-gate", map[string]any{"hook_event_name": "PreToolUse", "session_id": "s1", "transcript_path": main, "tool_name": "Bash", "tool_input": bash})
		r.Allowed(t)
		r.Has(t, "kit rules-gate: FAILED OPEN", "the skills log is missing")
	})
	t.Run("a skills log that can't be read lets the call through, telling the user", func(t *testing.T) {
		t.Parallel()
		k := newPlugin(t)
		k.kitYML("")
		k.failsOpen = true
		testutil.Mkdir(t, k.paths.LogFile(kitlog.Skills))
		r := call(k, "Bash", "", bash)
		r.Allowed(t)
		r.Has(t, "kit rules-gate: FAILED OPEN", "the skills log can't be read")
	})
	t.Run("every global_skills skill must load too, named in the same deny", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		testutil.Write(t, filepath.Join(k.paths.Root, "skills", "slop-patterns", "SKILL.md"), "# Slop\n")
		k.overlay("global_skills: [slop-patterns]\n")
		r := call(k, "Bash", "", bash)
		r.Denied(t)
		r.Has(t, "the slop-patterns skill isn't loaded yet")
		call(k, "Read", "", map[string]any{"file_path": filepath.Join(k.paths.Root, "skills", "slop-patterns", "SKILL.md")}).Allowed(t)
		testutil.Write(t, k.paths.LogFile(kitlog.Skills), mainLoad+"\n"+`{"event":"PostToolUse","session_id":"s1","skill_file":"kit:slop-patterns","tool_name":"Skill"}`+"\n")
		call(k, "Bash", "", bash).Allowed(t)
	})
	t.Run("a user skill is found in the Claude config dir, wherever HOME is", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		// CLAUDE_CONFIG_DIR moves the config dir away from ~/.claude.
		k.paths.Root, k.home = t.TempDir(), t.TempDir()
		testutil.Write(t, filepath.Join(k.claude, "skills", "mine", "SKILL.md"), "# Mine\n")
		k.overlay("global_skills: [mine]\n")
		r := call(k, "Bash", "", bash)
		r.Denied(t)
		r.Has(t, "the mine skill isn't loaded yet")
	})
	t.Run("a global_skills skill with no SKILL.md is skipped, logged", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		k.overlay("global_skills: [slop-pattern]\n")
		call(k, "Bash", "", bash).Allowed(t)
		if log := testutil.Read(t, k.paths.LogFile(kitlog.Guards)); !strings.Contains(log, `"rules-gate-unknown-skill"`) {
			t.Errorf("guards log lacks the skip:\n%s", log)
		}
	})
	t.Run("a subagent's load of a mapped global skill stays its own once the main session reads a mapped file", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n"+`{"event":"PostToolUse","session_id":"s1","agent_id":"a1","skill_file":"kit:go-patterns","tool_name":"Skill"}`+"\n")
		testutil.Write(t, filepath.Join(k.paths.Root, "skills", "go-patterns", "SKILL.md"), "# Go\n")
		k.overlay("global_skills: [go-patterns]\nskill_file_map: [{on: basename, globs: [\"*.go\"], skills: [go-patterns]}]\n")
		call(k, "Bash", "", bash).Denied(t)
		k.run("guard-dispatch", map[string]any{"hook_event_name": "PreToolUse", "session_id": "s1", "tool_name": "Read",
			"tool_input": map[string]any{"file_path": filepath.Join(t.TempDir(), "main.go")}}).Allowed(t)
		call(k, "Bash", "", bash).Denied(t)
		call(k, "Bash", "a1", bash).Denied(t) // kit-rules is still missing
	})
	// start runs one SessionStart hook; Claude Code runs them all at once, so
	// a case that needs several gives them in either order.
	start := func(k *sandbox, source string, names ...string) {
		if len(names) == 0 {
			names = []string{"inject-context"}
		}
		for _, name := range names {
			k.run(name, map[string]any{"hook_event_name": "SessionStart", "session_id": "s1", "source": source, "cwd": k.home}).Want(k.t, 0)
		}
	}
	t.Run("a session starts with the rules loaded, and has them back after a compaction, in any hook order", func(t *testing.T) {
		t.Parallel()
		for _, source := range []string{"startup", "clear", "compact"} {
			for _, order := range [][]string{{"inject-context", "inject-rules", "inject-more-rules"}, {"inject-more-rules", "inject-rules", "inject-context"}} {
				k := setup(t, "")
				k.kitYML("global_skills: [second]\n")
				bodies(t, k, contextRoom/2, "kit-rules", "second")
				start(k, source, order...)
				call(k, "Bash", "", bash).Allowed(t)
				call(k, "Bash", "a1", bash).Denied(t)
			}
		}
	})
	t.Run("a start whose rules hooks printed nothing counts no rules as loaded", func(t *testing.T) {
		t.Parallel()
		// bin/kit downloads a missing binary for inject-context alone.
		for _, source := range []string{"startup", "clear"} {
			for _, ran := range [][]string{{"inject-context"}, {"inject-rules", "inject-context"}} {
				k := setup(t, "")
				k.kitYML("global_skills: [second]\n")
				bodies(t, k, contextRoom/2, "kit-rules", "second")
				start(k, source, ran...)
				r := call(k, "Bash", "", bash)
				r.Denied(t)
				r.Has(t, "second")
				if len(ran) > 1 {
					r.Lacks(t, "kit-rules skill")
				}
			}
		}
	})
	t.Run("a resume injects nothing, since the rules are still in context", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		bodies(t, k, 10, "kit-rules")
		start(k, "resume")
		call(k, "Bash", "", bash).Denied(t)
	})
	t.Run("a subagent start with no agent_id lifts no one's gate", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		bodies(t, k, 10, "kit-rules")
		startAgent(t, k, "")
		k.run("inject-more-rules", agentStart(t, ""))
		call(k, "Bash", "", bash).Denied(t)
	})
	reload := func(k *sandbox) {
		k.run("log-skills", map[string]any{"hook_event_name": "PostToolUse", "session_id": "s1", "tool_name": "Skill", "tool_input": map[string]any{"skill": "kit:kit-rules"}}).Want(k.t, 0)
	}
	agentLoad := `{"event":"PostToolUse","session_id":"s1","agent_id":"a1","skill_file":"kit:kit-rules","tool_name":"Skill"}`
	t.Run("a compaction denies the main session until it loads every required skill the start hooks have no room for", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n"+`{"event":"PostToolUse","session_id":"s1","skill_file":"kit:slop-patterns","tool_name":"Skill"}`+"\n")
		bodies(t, k, contextRoom, "kit-rules", "slop-patterns")
		k.overlay("global_skills: [slop-patterns]\n")
		call(k, "Bash", "", bash).Allowed(t)
		start(k, "compact")
		r := call(k, "Bash", "", bash)
		r.Denied(t)
		r.Has(t, "the kit-rules and slop-patterns skills aren't loaded yet")
		reload(k)
		call(k, "Bash", "", bash).Has(t, "the slop-patterns skill isn't loaded yet")
		k.run("log-skills", map[string]any{"hook_event_name": "PostToolUse", "session_id": "s1", "tool_name": "Skill", "tool_input": map[string]any{"skill": "kit:slop-patterns"}})
		call(k, "Bash", "", bash).Allowed(t)
	})
	t.Run("a compaction before any gated call still voids the load", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		start(k, "compact")
		call(k, "Bash", "", bash).Denied(t)
		reload(k)
		call(k, "Bash", "", bash).Allowed(t)
	})
	t.Run("a second compaction denies again", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		start(k, "compact")
		reload(k)
		call(k, "Bash", "", bash).Allowed(t)
		start(k, "compact")
		call(k, "Bash", "", bash).Denied(t)
	})
	t.Run("a startup, resume, or clear resets nothing", func(t *testing.T) {
		t.Parallel()
		for _, source := range []string{"startup", "resume", "clear"} {
			k := setup(t, mainLoad+"\n")
			start(k, source)
			call(k, "Bash", "", bash).Allowed(t)
		}
	})
	t.Run("another session's compaction resets nothing", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		call(k, "Bash", "", bash).Allowed(t)
		k.run("inject-context", map[string]any{"hook_event_name": "SessionStart", "session_id": "s2", "source": "compact", "cwd": k.home})
		call(k, "Bash", "", bash).Allowed(t)
	})
	t.Run("the session's compaction leaves a subagent's load alone, marker or log", func(t *testing.T) {
		t.Parallel()
		k := setup(t, agentLoad+"\n")
		call(k, "Bash", "a1", bash).Allowed(t)
		start(k, "compact")
		call(k, "Bash", "a1", bash).Allowed(t)

		k = setup(t, agentLoad+"\n")
		start(k, "compact")
		call(k, "Bash", "a1", bash).Allowed(t)
	})
	t.Run("a fork started before the compaction keeps its own marker; one first calling after it counts the parent's loads since", func(t *testing.T) {
		t.Parallel()
		fork := `{"type":"fork-context-ref","agentId":"a1"}`
		k := setup(t, mainLoad+"\n")
		main := started(t, fork, prompt)
		inAgent(k, main).Allowed(t)
		start(k, "compact")
		inAgent(k, main).Allowed(t)

		k = setup(t, mainLoad+"\n")
		start(k, "compact")
		inAgent(k, main).Denied(t)
		reload(k)
		inAgent(k, main).Allowed(t)
	})
	t.Run("a log trimmed past the compaction line holds only what came after it", func(t *testing.T) {
		t.Parallel()
		k := setup(t, mainLoad+"\n")
		start(k, "compact")
		testutil.Write(t, k.paths.LogFile(kitlog.Skills), "")
		call(k, "Bash", "", bash).Denied(t)
		reload(k)
		call(k, "Bash", "", bash).Allowed(t)
		testutil.Write(t, k.paths.LogFile(kitlog.Skills), "")
		call(k, "Bash", "", bash).Allowed(t) // by its marker
	})
	t.Run("rules-gate in disabled_rules lets it through", func(t *testing.T) {
		t.Parallel()
		k := setup(t, "")
		k.overlay("disabled_rules: [rules-gate]\n")
		call(k, "Bash", "", bash).Allowed(t)
	})
}
