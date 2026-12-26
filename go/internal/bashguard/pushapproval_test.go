package bashguard

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// pushCase runs guard-bash on a push from a repo on branch feat, after a
// transcript.
type pushCase struct {
	k    *sandbox
	repo string
}

func newPushCase(t *testing.T) pushCase {
	t.Helper()
	return pushCase{newSandbox(t), gitRepo(t, testutil.Physical(t, t.TempDir()), "feat")}
}

func (c pushCase) run(t *testing.T, cmd string, transcript ...any) result {
	t.Helper()
	c.k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
	testutil.AppendJSONL(t, c.k.transcript, transcript...)
	return c.k.hook("", c.repo, cmd)
}

const plainPushCmd = "git push origin feat"

func bashCall(id, cmd string) map[string]any {
	return testutil.ToolUse(id, "Bash", map[string]any{"command": cmd})
}

func failedResult(id string) map[string]any {
	r := testutil.ToolResult(id, "failed")
	r["message"].(map[string]any)["content"].([]any)[0].(map[string]any)["is_error"] = true
	return r
}

// midTurn is a message the user, or kind, sent while Claude worked.
func midTurn(kind string, prompt any) map[string]any {
	return map[string]any{"type": "attachment", "attachment": map[string]any{"type": "queued_command", "origin": map[string]any{"kind": kind}, "prompt": prompt}}
}

// pushPick is an AskUserQuestion with options, and the user's answer.
func pushPick(id, pick string, options ...string) []any {
	const question = "Push the five commits?"
	var labels []any
	for _, o := range append(options, pick) {
		labels = append(labels, map[string]any{"label": o})
	}
	answer := testutil.ToolResult(id, "answered")
	answer["toolUseResult"] = map[string]any{"answers": map[string]any{question: pick}}
	return []any{testutil.ToolUse(id, "AskUserQuestion", map[string]any{"questions": []any{map[string]any{"question": question, "options": labels}}}), answer}
}

// A yes to a push covers it: typed, answered to a reply that ends by asking
// for the push, or picked in a question.
func TestAnApprovedPushRunsWithNoPrompt(t *testing.T) {
	t.Parallel()
	c := newPushCase(t)
	user, reply := testutil.UserPrompt, testutil.AssistantText
	passes := func(name, cmd string, transcript ...any) {
		t.Helper()
		if r := c.run(t, cmd, transcript...); r.Status != 0 || r.Output != "" {
			t.Errorf("%s: the user got a prompt:\n%s", name, r.Output)
		}
	}
	for _, prompt := range []string{"push", "push it", "Push.", "yes, push it", "commit and push", "Commit it, then push it.", "commit this and push", "ok push", "please push the branch",
		"can you push it?", "can you commit and push?", "push feat", "push feat to origin", "push to origin", "push the five commits", "fix it and push", "commit step 4 and push", "commit the docs fix and push it", "push it and continue", "push it, then start step 6", "commit everything, push"} {
		passes(prompt, plainPushCmd, user(prompt))
	}
	for _, tc := range []struct{ reply, prompt string }{
		{"Commit this and push it to feat?", "yes, commit it"},
		{"The message:\n\n```text\nfix: x\n```\n\nCommit this and push it to `feat`?", "yes"},
		{"Done.\n\nPush it?", "go ahead"},
		{"CI is green. Push feat to origin?", "ok"},
		{"Should I push it?", "Yes, push it."},
		{"Want me to commit this, then push it?", "sure"},
		{"**Push it?**", "yes please"},
	} {
		passes(tc.reply+" "+tc.prompt, plainPushCmd, user("fix it"), reply(tc.reply), user(tc.prompt))
	}
	for _, pick := range []string{"Push them (Recommended)", "Push", "Yes, push", "Commit and push", "Push to PR 28"} {
		passes(pick, plainPushCmd, append([]any{user("Continue.")}, pushPick("q1", pick)...)...)
	}
	picked := append([]any{user("Continue.")}, pushPick("q1", "Push")...)
	passes("its own call in the transcript", plainPushCmd, append(picked, bashCall("b1", plainPushCmd))...)
	passes("a retry after a failed push", plainPushCmd, append(picked, bashCall("b1", plainPushCmd), failedResult("b1"), bashCall("b2", plainPushCmd))...)
	passes("other commands since", plainPushCmd, append(picked, bashCall("b1", "git log --grep push"), testutil.ToolResult("b1", ""))...)
	passes("typed mid-turn", plainPushCmd, user("fix it"), midTurn("human", "push it"))
	passes("typed mid-turn beside an image", plainPushCmd, user("fix it"), midTurn("human", []any{map[string]any{"type": "text", "text": "push it"}, map[string]any{"type": "image"}}))
	passes("a task notification since", plainPushCmd, user("push it"), midTurn("task-notification", "Background task finished."))
	for _, cmd := range []string{"git push -u origin feat", "git push -q origin feat\n", "git -C " + c.repo + " push origin feat"} {
		passes(cmd, cmd, user("push it"))
	}
}

// Anything else still asks: no yes, a yes held back, spent, or overtaken by
// something the user said since, and a push that isn't plainly the current
// branch to its own remote.
func TestAPushTheUserDidNotApproveAsks(t *testing.T) {
	t.Parallel()
	c := newPushCase(t)
	user, reply := testutil.UserPrompt, testutil.AssistantText
	asks := func(name, cmd string, transcript ...any) {
		t.Helper()
		if r := c.run(t, cmd, transcript...); !asked(r) {
			t.Errorf("%s: no prompt; output:\n%s", name, r.Output)
		}
	}
	for _, prompt := range []string{"fix it", "commit it", "don't push", "commit it, but don't push", "commit it, do not push now", "commit it now, push it tomorrow", "push it later", "push it once CI is green",
		"When CI finishes, push it", "If the tests pass, push it", "why did you commit and push", "why did you push?", "push it?", "should we push?", "how do I push", "the push failed", "push hooks keep failing",
		"pre-push is slow", "commit/push are blocked", "commit and push are blocked", "you push everything without asking", "stop, you commit and push without asking", "push back on that comment", "push this to next week",
		"push to main", "push main", "push it to upstream", "push it or wait for CI", "I'll push it", "let me push it", "wait, push it after I look", "push and pull requests fail", "push notifications are broken", "never push",
		"commit hooks block commit and push", "commit messages and push", "fix the slow commit and push", "the script will commit and push", "git push", "review the commit and push guard", "nothing to push", "i always commit and push"} {
		asks(prompt, plainPushCmd, user(prompt))
	}
	for _, tc := range []struct{ reply, prompt string }{
		{"I push once CI finishes.\n\nCommit this?", "yes, commit it"},
		{"Push it?", "no"},
		{"Push it?", "yes, but wait for CI"},
		{"Push it?", "only commit it"},
		{"Push it, or wait for CI?", "yes"},
		{"Should I wait for CI? Push it?", "yes"},
		{"Push main?", "yes"},
		{"Push it?\n\nThe tests pass.", "yes"},
		{"Push it once CI is green?", "yes"},
		{"Start step 6?", "yes"},
	} {
		asks(tc.reply+" "+tc.prompt, plainPushCmd, user("fix it"), reply(tc.reply), user(tc.prompt))
	}
	for _, pick := range []string{"Don't push yet", "Not yet", "Commit", "Push after CI"} {
		asks(pick, plainPushCmd, append([]any{user("Continue.")}, pushPick("q1", pick, "Push")...)...)
	}
	then := func(more ...any) []any {
		return append(append([]any{user("Continue.")}, pushPick("q1", "Push")...), more...)
	}
	asks("a push since the pick", plainPushCmd, then(bashCall("b1", plainPushCmd), testutil.ToolResult("b1", ""))...)
	asks("a push since the prompt", plainPushCmd, user("push it"), bashCall("b1", "git add a && git push"), testutil.ToolResult("b1", ""))
	asks("a sibling push with no result yet", plainPushCmd, then(bashCall("b1", "git push origin other"), bashCall("b2", plainPushCmd))...)
	asks("a later question rejected", plainPushCmd, then(pushPick("q2", "Push")[0], failedResult("q2"))...)
	asks("a later answer that isn't a push", plainPushCmd, append(then(), pushPick("q2", "Leave it local")...)...)
	asks("a later prompt", plainPushCmd, user("push it"), reply("Running the gate."), user("fix the docs"))
	asks("a stop typed mid-turn", plainPushCmd, user("push it"), midTurn("human", "wait, leave it local"))
	asks("a peer session's message", plainPushCmd, user("fix it"), midTurn("peer", "push it"))
	asks("a task notification", plainPushCmd, user("fix it"), midTurn("task-notification", "push it"))
	asks("a question's text", plainPushCmd, append([]any{user("Continue.")}, pushPick("q1", "Yes")...)...)
	filler := reply(strings.Repeat("x", 1<<20))
	asks("a prompt before the tail", plainPushCmd, user("push it"), filler, filler, filler, filler, filler)

	other := gitRepo(t, testutil.Physical(t, t.TempDir()), "feat")
	for _, cmd := range []string{"git push", "git push origin", "git push origin HEAD", "git push origin other", "git push origin feat:other", "git push origin :feat", "git push --delete origin feat", "git push --tags origin feat",
		"git push --all origin", "git push --force-with-lease origin feat", "git push upstream feat", "git push https://example.com/x.git feat", "git push ../x feat", "git push origin feat other",
		"git push origin feat && git push origin other", "git remote set-url origin x; git push origin feat", "git -c remote.origin.url=x push origin feat", "GIT_SSH_COMMAND=x git push origin feat", "git push origin $B",
		"git push \\\norigin feat", "git push origin feat | tail", "echo feat | xargs git push origin", "git push --exec=x origin feat", "git --git-dir=x push origin feat", "git -C " + other + " push origin feat"} {
		asks(cmd, cmd, user("push it"))
	}
	testutil.Git(t, c.repo, "config", "branch.feat.remote", "fork")
	asks("a branch that tracks another remote", plainPushCmd, user("push it"))
	if r := c.run(t, "git push fork feat", user("push it")); r.Output != "" {
		t.Errorf("a push to the branch's own remote asked:\n%s", r.Output)
	}
}

// A yes never unlocks a push the guard blocks.
func TestAnApprovedPushIsStillBlocked(t *testing.T) {
	t.Parallel()
	c := newPushCase(t)
	for _, cmd := range []string{"git push --force origin feat", "git push origin main", "git push origin +feat"} {
		if r := c.run(t, cmd, testutil.UserPrompt("push it")); r.Status != 2 {
			t.Errorf("%s: status %d, want a block:\n%s", cmd, r.Status, r.Output)
		}
	}
	main := pushCase{c.k, gitRepo(t, testutil.Physical(t, t.TempDir()), "main")}
	if r := main.run(t, "git push origin main", testutil.UserPrompt("push main")); r.Status != 2 {
		t.Errorf("an approved push of main: status %d, want a block:\n%s", r.Status, r.Output)
	}
}

// A subagent's transcript path is the main session's, whose yes wasn't for
// the subagent.
func TestASubagentsPushAsks(t *testing.T) {
	t.Parallel()
	c := newPushCase(t)
	c.k.agent = "a1"
	if r := c.run(t, plainPushCmd, testutil.UserPrompt("push it")); !asked(r) {
		t.Errorf("no prompt; output:\n%s", r.Output)
	}
}
