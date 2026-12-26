package hooks

import (
	"strconv"
	"strings"
	"testing"
)

// reply-length on the real kit.yml, which ships no target, with terse set back:
// chat 40 and explain 150. capped takes the 50% slack away, so a reply one word
// over is flagged.
func TestReplyLength(t *testing.T) {
	t.Parallel()
	prompt := func(k *sandbox, text string) result {
		return k.run("reply-length", map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s1", "prompt": text})
	}
	// stop never blocks and never prints: the reply is already on screen.
	stop := func(t *testing.T, k *sandbox, reply string, active bool) {
		t.Helper()
		r := k.run("reply-length", map[string]any{"hook_event_name": "Stop", "session_id": "s1",
			"last_assistant_message": reply, "stop_hook_active": active})
		r.Want(t, 0)
		r.Empty(t)
	}
	over := func(n, limit int) string {
		return "The last reply ran " + strconv.Itoa(n) + " words against a " + strconv.Itoa(limit) + "-word target"
	}
	words := func(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }
	const terse = "reply_length: terse\n"
	capped := func(t *testing.T) *sandbox {
		k := newSandbox(t)
		k.overlay(terse + "reply_slack: none\n")
		return k
	}

	t.Run("as shipped, a reply has no target, a question or a brainstorm included, and a write-* skill keeps its own", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		for _, p := range []string{"go", "Why does this fail?", "/brainstorm the export format", "The second one."} {
			prompt(k, p).Lacks(t, "Reply target", "No reply target")
			stop(t, k, words(500), false)
		}
		r := prompt(k, "/write-commit")
		r.Has(t, "40 words, code included")
		r.Lacks(t, "The last reply")
	})

	t.Run("a reply within the slack isn't flagged, and one past it is", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.overlay(terse)
		prompt(k, "go").Has(t, "Reply target this turn: 40 words (terse)", "clearer or a fact correct, up to 60")
		stop(t, k, words(60), false)
		prompt(k, "go").Lacks(t, "The last reply")
		stop(t, k, words(61), false)
		// The note names the allowance Stop judged by, not one set since.
		k.overlay(terse + "reply_slack: 100%\n")
		prompt(k, "go").Has(t, over(61, 40)+", past its 60-word allowance")
	})

	t.Run("an explain trigger raises the target; a detail trigger lifts it", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "Why does this fail?").Has(t, "150 words")
		stop(t, k, words(151), false)
		prompt(k, "walk me through it").Has(t, over(151, 150))
		stop(t, k, words(500), false)
		prompt(k, "go").Lacks(t, "The last reply")
	})
	t.Run("asking to understand is an explain trigger", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		for _, p := range []string{"Can you elaborate on those?", "What's your honest take?"} {
			prompt(k, p).Has(t, "150 words")
		}
		r := prompt(k, "I understand, ship it.")
		r.Has(t, "Reply target this turn: 40 words")
		r.Lacks(t, "150 words")
	})
	t.Run("asking an opinion raises the target, asking for depth or !long lifts it, a longer word holding a trigger does neither", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		for p, want := range map[string]string{
			"What's your opinion on this?":    "150 words",
			"Give me a deep dive on the gate": "No reply target this turn",
			"!long what changed":              "No reply target this turn",
			"thoroughness matters here":       "Reply target this turn: 40 words",
			"improve this function":           "Reply target this turn: 40 words",
		} {
			prompt(k, p).Has(t, want)
		}
	})
	t.Run("fenced code and table pipes don't count", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "go")
		stop(t, k, words(38)+"\n| a | b |\n|---|---|\n```go\n"+words(200)+"\n```\n", false)
		prompt(k, "go").Lacks(t, "The last reply")
	})
	t.Run("a write-* skill sets its target, code included", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "/write-commit").Has(t, "40 words, code included")
		stop(t, k, "```text\n"+words(41)+"\n```", false)
		prompt(k, "go").Has(t, over(41, 40))
	})
	t.Run("an overrun before another hook's block still counts after a short continuation", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "go")
		stop(t, k, words(60), false)
		stop(t, k, words(10), true)
		prompt(k, "go").Has(t, over(60, 40))
	})
	t.Run("a long continuation after another Stop hook's block counts", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "go")
		stop(t, k, words(10), false)
		stop(t, k, words(41), true)
		prompt(k, "go").Has(t, over(41, 40))
	})
	// handBack is a subagent's report: with the line above it, it starts a
	// turn; without, it lands while Claude works.
	handBack := func(report string) string {
		return "<agent-message from=\"a1\">\n" + report + "\n</agent-message>"
	}
	const startsTurn = "Another Claude session sent a message:\n"
	t.Run("a turn with no prompt of its own keeps the last typed target", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "/write-commit")
		stop(t, k, words(30), false)
		stop(t, k, words(30)+"\n```\n"+words(11)+"\n```", false)
		prompt(k, "go").Has(t, over(41, 40))
	})
	t.Run("a prompt nobody typed sets no target in a fresh session", func(t *testing.T) {
		t.Parallel()
		for name, text := range map[string]string{
			"a hand-back that starts a turn":  startsTurn + handBack("Hooks: covered in detail."),
			"a hand-back that lands mid-turn": handBack("Hooks: covered in detail."),
			"a message that lands mid-turn":   "Another Claude session sent a message while you were working:\n" + handBack("Hooks: covered in detail."),
			"another session's message":       "<cross-session-message from=\"s1\">\ncovered in detail\n</cross-session-message>",
			"a teammate's message":            "<teammate-message teammate_id=\"lead\">\ncovered in detail\n</teammate-message>",
			"a task notification":             "<task-notification>\n<result>covered in detail</result>\n</task-notification>",
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				prompt(capped(t), text).Has(t, "Reply target this turn: 40 words (terse)")
			})
		}
	})
	t.Run("a hand-back keeps the typed prompt's target, before the reply and after it", func(t *testing.T) {
		t.Parallel()
		// Typed, each report would set a target other than want.
		for typed, c := range map[string]struct{ report, want string }{
			"/write-commit":       {"Done.", "40 words, code included"},
			"Why does this fail?": {"Covered in detail.", "150 words"},
			"/verify this branch": {"Done.", "No reply target this turn"},
		} {
			t.Run(typed, func(t *testing.T) {
				t.Parallel()
				k := capped(t)
				prompt(k, typed)
				prompt(k, handBack(c.report)).Has(t, c.want)
				stop(t, k, words(10), false)
				prompt(k, startsTurn+handBack(c.report)).Has(t, c.want)
			})
		}
	})
	t.Run("a brainstorm keeps the explain target until another command or plan mode", func(t *testing.T) {
		t.Parallel()
		const brainstorm, plain, none = "Reply target this turn: 150 words", "Reply target this turn: 40 words (terse)", "No reply target this turn"
		type typed struct{ text, mode string }
		start := typed{text: "/brainstorm the export format"}
		for name, c := range map[string]struct {
			prompts []typed
			want    string
		}{
			"the command":                       {[]typed{start}, brainstorm},
			"the command with its prefix":       {[]typed{{text: "/kit:brainstorm the export format"}}, brainstorm},
			"let's brainstorm":                  {[]typed{{text: "Let's brainstorm the export format."}}, brainstorm},
			"let's, with a curly quote":         {[]typed{{text: "Okay. Let\u2019s brainstorm it"}}, brainstorm},
			"I want to brainstorm":              {[]typed{{text: "Another test. I want to brainstorm about names."}}, brainstorm},
			"I would like to brainstorm":        {[]typed{{text: "I would like to brainstorm about the settings"}}, brainstorm},
			"brainstorm with me":                {[]typed{{text: "brainstorm with me about names"}}, brainstorm},
			"an answer":                         {[]typed{start, {text: "The second one."}}, brainstorm},
			"an answer that opens with a path":  {[]typed{start, {text: "/Users/me/notes.md has it"}}, brainstorm},
			"a relayed prompt":                  {[]typed{start, {text: handBack("Done.")}}, brainstorm},
			"an answer after a relayed prompt":  {[]typed{start, {text: handBack("Done.")}, {text: "The second one."}}, brainstorm},
			"in detail":                         {[]typed{start, {text: "Tell me in detail."}}, none},
			"the answer after in detail":        {[]typed{start, {text: "Tell me in detail."}, {text: "Good."}}, brainstorm},
			"another command":                   {[]typed{start, {text: "/rd"}}, plain},
			"the prompt after another command":  {[]typed{start, {text: "/rd"}, {text: "Commit it."}}, plain},
			"entering plan mode":                {[]typed{start, {text: "Plan it.", mode: "plan"}}, plain},
			"back out of plan mode":             {[]typed{start, {text: "Plan it.", mode: "plan"}, {text: "Go."}}, plain},
			"started in plan mode":              {[]typed{{text: start.text, mode: "plan"}, {text: "The second one.", mode: "plan"}}, brainstorm},
			"started in plan mode, then out":    {[]typed{{text: start.text, mode: "plan"}, {text: "The second one."}}, brainstorm},
			"a relayed prompt before plan mode": {[]typed{start, {text: handBack("Done."), mode: "plan"}, {text: "Plan it.", mode: "plan"}}, plain},
			"work on the skill":                 {[]typed{{text: "fix the brainstorm skill"}}, plain},
			"a rule about it":                   {[]typed{{text: "add a rule to brainstorm"}}, plain},
			"a file named for it":               {[]typed{{text: "brainstorm.md needs a heading"}}, plain},
			"no need to":                        {[]typed{{text: "No need to brainstorm, just fix it"}}, plain},
			"don't really want to":              {[]typed{{text: "I don't really want to brainstorm"}}, plain},
			"no time to":                        {[]typed{{text: "There's no time to brainstorm"}}, plain},
			"never need to":                     {[]typed{{text: "We never need to brainstorm this"}}, plain},
			"what other people like":            {[]typed{{text: "add a rule that says users like to brainstorm"}}, plain},
			"a no, then a yes":                  {[]typed{{text: "I don't want a plan yet, let's brainstorm"}}, brainstorm},
			"I'd really like to":                {[]typed{{text: "I'd really like to brainstorm the names"}}, brainstorm},
			"time to, on its own":               {[]typed{{text: "Okay, time to brainstorm the names"}}, brainstorm},
			"why don't we":                      {[]typed{{text: "why don't we brainstorm the names"}}, brainstorm},
			"do you want to":                    {[]typed{{text: "Do you want to brainstorm this with me?"}}, brainstorm},
			"a turned down one":                 {[]typed{{text: "I don't want to brainstorm, go on."}}, plain},
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				k := capped(t)
				var r result
				for _, p := range c.prompts {
					r = k.run("reply-length", map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s1", "prompt": p.text, "permission_mode": p.mode})
				}
				r.Has(t, c.want)
			})
		}
	})
	t.Run("a reply after a hand-back is measured against the typed target", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "/write-commit")
		prompt(k, handBack("Done."))
		stop(t, k, "```text\n"+words(41)+"\n```", false)
		prompt(k, startsTurn+handBack("Done.")).Has(t, over(41, 40))
		prompt(k, "go").Lacks(t, "The last reply")
	})
	t.Run("a typed prompt that quotes a hand-back still sets its target", func(t *testing.T) {
		t.Parallel()
		prompt(capped(t), "Explain in detail what <agent-message from= means").Has(t, "No reply target this turn")
	})
	t.Run("a prompt queued before the last turn's Stop keeps its own target", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "go")
		prompt(k, "why did it stall?").Has(t, "150 words")
		// The previous turn's continuation Stop arrives after the new prompt.
		stop(t, k, words(300), true)
		stop(t, k, words(151), false)
		prompt(k, "go").Has(t, over(151, 150))
	})
	t.Run("a detail trigger lifts a write-* target too", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "/write-explainer the cache in detail").Has(t, "No reply target this turn")
		stop(t, k, words(500), false)
		prompt(k, "go").Lacks(t, "The last reply")
	})
	t.Run("with no session id it does nothing", func(t *testing.T) {
		t.Parallel()
		r := capped(t).run("reply-length", map[string]any{"hook_event_name": "Stop", "last_assistant_message": words(500)})
		r.Want(t, 0)
		r.Empty(t)
	})
	t.Run("an uncapped command's turn has no target", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		for _, p := range []string{"/verify this branch", "/code-review high", "/audit-perf", "/kit:audit-perf src", "/kit:deps"} {
			prompt(k, p).Has(t, "No reply target this turn")
			stop(t, k, words(500), false)
		}
	})
	t.Run("every prompt asks for checked claims", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		for _, p := range []string{"go", "/verify this branch", "explain the cache in detail"} {
			prompt(k, p).Has(t, "Before you show the user a fact, read what proves it this session", "A command that ran proves nothing", "Put the source beside each claim about code, a version, or a result", "skills/kit-rules/reference/evidence.md section 1")
		}
	})
	t.Run("every prompt asks for sentences with one reading", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		for _, p := range []string{"go", "/verify this branch", "explain the cache in detail"} {
			prompt(k, p).Has(t, "Put one idea in each sentence", "skills/kit-rules/reference/output.md section 5")
		}
	})
	t.Run("every prompt asks for a security change to be attacked before it's done", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		for _, p := range []string{"go", "/verify this branch", "explain the cache in detail"} {
			prompt(k, p).Has(t, "list every other form that reaches the same result and run them as one table", "must ask or block, never pass", "skills/kit-rules/reference/verify.md")
		}
	})
	t.Run("claims in disabled_rules drops the claims line", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		k.overlay(terse + "disabled_rules: [claims]\n")
		prompt(k, "/verify this branch").Lacks(t, "Before you show")
		r := prompt(k, "go")
		r.Has(t, "Reply target this turn: 40 words")
		r.Lacks(t, "Before you show")
	})
	t.Run("every prompt asks for a slop check while slop-patterns is required", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		prompt(k, "go").Lacks(t, "slop-patterns")
		k.overlay("global_skills: [slop-patterns]\n")
		for _, p := range []string{"go", "/verify this branch", "explain the cache in detail"} {
			prompt(k, p).Has(t, "Before you send a reply, check every sentence of it against the slop-patterns skill")
		}
		k.overlay("global_skills: [slop-patterns]\ndisabled_rules: [slop]\n")
		prompt(k, "go").Has(t, "Before you send a reply")
		k.overlay("global_skills: [slop-patterns]\ndisabled_rules: [chat-slop]\n")
		r := prompt(k, "go")
		r.Lacks(t, "Before you send a reply")
		r.Has(t, "Before you show the user a fact")
	})
	t.Run("an unclosed fence doesn't hide the prose after it; a tilde fence is code", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		prompt(k, "go")
		stop(t, k, words(30)+"\n~~~\n"+words(200)+"\n~~~\n", false)
		prompt(k, "go").Lacks(t, "The last reply")
		stop(t, k, words(30)+"\n```\n"+words(20), false)
		prompt(k, "go").Has(t, over(50, 40))
	})
	t.Run("every prompt states the chat target, an overrun's prompt too", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		r := prompt(k, "go")
		r.Has(t, "Reply target this turn: 40 words (terse), fenced code excluded")
		r.Lacks(t, "No reply target")
		stop(t, k, words(41), false)
		prompt(k, "go").Has(t, over(41, 40), "Reply target this turn: 40 words")
	})
	t.Run("explanatory mode states no target, a why question included", func(t *testing.T) {
		t.Parallel()
		k := capped(t)
		k.overlay("reply_length: explanatory\n")
		prompt(k, "go").Lacks(t, "Reply target", "No reply target")
		prompt(k, "Why does this fail?").Lacks(t, "Reply target", "No reply target")
	})
	// The chat target holds when what looks like a trigger isn't one.
	for name, text := range map[string]string{
		"a slash command's name isn't a trigger": "/security-review high",
		"a hyphenated compound isn't a trigger":  "is it a why-not case",
		"a trigger matches whole words only":     "the reviewer said so",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := prompt(capped(t), text)
			r.Has(t, "Reply target this turn: 40 words")
			r.Lacks(t, "150 words")
		})
	}
}
