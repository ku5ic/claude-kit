package bashguard

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// A reply that showed the message approves it, until the user turns the
// commit down: in a prompt, right away or turns later, or in an answer to
// an AskUserQuestion. Showing the message again starts over.
func TestGuardCommitIsSentBackAfterARefusal(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	user, reply := testutil.UserPrompt, testutil.AssistantText
	const question = "Step 26 is ready. Commit it?"
	answer := func(pick string) []any {
		result := testutil.ToolResult("q1", "answered")
		result["toolUseResult"] = map[string]any{"answers": map[string]any{question: pick}}
		return []any{testutil.ToolUse("q1", "AskUserQuestion", map[string]any{"questions": []any{map[string]any{
			"question": question, "options": []any{map[string]any{"label": "Commit"}, map[string]any{"label": pick}}}}}), result}
	}
	asks := func(transcript ...any) bool {
		t.Helper()
		k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
		testutil.AppendJSONL(t, k.transcript, transcript...)
		r := k.commit("", `git commit -m "fix: add sums"`)
		if asked(r) {
			t.Fatalf("the user got a prompt:\n%s", r.Output)
		}
		return sentBack(r)
	}
	shown := []any{user("fix it"), reply("The message is `fix: add sums`.\n\nCommit this?")}
	after := func(more ...any) []any { return append(slices.Clip(shown), more...) }

	for _, prompt := range []string{"no, don't commit that", "No.", "nope", "No, fix the typo first.", "Not yet", "wait, the name is wrong", "Don\u2019t", "don't do that",
		"Hold on - the sum is off", "commit it, but not yet", "Don't, under any circumstances, commit this.", "I'm not ready to commit.", "no commit yet", "Don't\ncommit this", "Stop. Look at the test.", "no thanks", "cancel", "No \u2014 fix the typo", "don't push, tag, or commit"} {
		if !asks(after(user(prompt))...) {
			t.Errorf("%q turned the commit down, yet the guard didn't ask", prompt)
		}
		if !asks(after(user(prompt), reply("OK."), user("fix the docs"))...) {
			t.Errorf("%q turned the commit down a turn ago, yet the guard didn't ask", prompt)
		}
		if asks(after(user(prompt), reply("Commit as `fix: add sums`?"), user("go"))...) {
			t.Errorf("the message was shown again after %q, yet the guard asked", prompt)
		}
	}
	for _, pick := range []string{"Don't commit yet", "No", "Not yet"} {
		if !asks(after(user("run the tests"), answer(pick)[0], answer(pick)[1])...) {
			t.Errorf("the answer %q turned the commit down, yet the guard didn't ask", pick)
		}
		if !asks(user("fix it"), reply("The message is `fix: add sums`."), answer(pick)[0], answer(pick)[1], user("fix the docs")) {
			t.Errorf("the answer %q turned the commit down a turn ago, yet the guard didn't ask", pick)
		}
	}
	for _, request := range []string{"fix it and commit", "Commit and continue."} {
		for _, pick := range []string{"Don't commit yet", "No"} {
			turn := append([]any{user(request), reply("The message is `fix: add sums`.")}, answer(pick)...)
			if !asks(turn...) {
				t.Errorf("%q, then the answer %q, yet the guard didn't ask", request, pick)
			}
			if asks(append(turn, answer("Yes, commit it")...)...) {
				t.Errorf("%q, the answer %q, then a yes, yet the guard asked", request, pick)
			}
		}
		if asks(append([]any{user(request)}, answer("Run the tests first, then commit")...)...) {
			t.Errorf("%q and an answer that keeps it, yet the guard asked", request)
		}
	}
	rejected := testutil.ToolResult("q1", "The user doesn't want to proceed with this tool use.")
	rejected["message"].(map[string]any)["content"].([]any)[0].(map[string]any)["is_error"] = true
	if !asks(after(user("run the tests"), answer("No")[0], rejected)...) {
		t.Error("the user rejected the commit question, yet the guard didn't ask")
	}
	for _, prompt := range []string{"go", "looks good", "No problem, go ahead", "don't push, just commit it", "I'm not sure about the name\ncommit it", "don't push but commit it",
		"don't change the commit message", "why didn't you commit it?", "no changes needed", "the no-op is fine", "review the last commit, not the first"} {
		if asks(after(user(prompt))...) {
			t.Errorf("%q didn't turn the commit down, yet the guard asked", prompt)
		}
	}
	for _, q := range []string{"Commit as `fix: add sums`?", "Ready to commit?"} {
		ask := testutil.ToolUse("q1", "AskUserQuestion", map[string]any{"questions": []any{map[string]any{"question": q}}})
		if !asks(after(user("run the tests"), ask, rejected)...) {
			t.Errorf("the user rejected %q, yet the guard didn't ask", q)
		}
	}
	for _, q := range []string{"Does this commit message look good?", "Is this commit OK?", "Should I go ahead with the commit?", "Should I push, then commit?"} {
		if !asks(user("fix it"), reply("The message is `fix: add sums`.\n\n"+q), user("No.")) {
			t.Errorf("a no to %q, yet the guard didn't ask", q)
		}
	}
	if asks(after(user("commit it"), reply("Push the commit too?"), user("No."))...) {
		t.Error("a no to pushing the commit turned the commit down")
	}
	if asks(user("fix it"), reply("The message is `fix: add sums`.\n\nAnything else to change?"), user("No.")) {
		t.Error("a no to another question turned the commit down")
	}
}
