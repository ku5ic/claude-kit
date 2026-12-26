package hooks

import "github.com/ku5ic/claude-kit/go/internal/hook"

// checkClaims stands in for verify-claims on chat replies: said before the
// reply, since a check at Stop would show the reply twice. askToCheckClaims
// says it. The source lets the user see that a claim was checked.
const checkClaims = "Before you write anything a person will read, check every claim in it against what proves it: the code, a command's output, a connected tool, or a web page you read this session. That covers a reply, a plan, a report, a post, and a commit. A command that ran proves nothing until you read what it printed. Leave out what you can't prove, and say so if the user asked for it. Put the source of each claim about code, a version, or a result at the end of its sentence or table row, as its `file:line`, command, or URL (skills/kit-rules/reference/evidence.md section 1)."

// askToCheckClaims says checkClaims on event, each time Claude is about to write
// for a reader, since one said early in a long turn is far behind by then. Off
// with claims in disabled_rules.
func askToCheckClaims(h *hook.Hook, event string) {
	if !h.RuleDisabled("claims") {
		h.AddContext(event, checkClaims)
	}
}

// writeToSkim is the short form of output.md sections 1 and 5, said on every
// prompt since a rule read at session start ends up far from the reply.
const writeToSkim = "Write for a reader who skims, because they're busy, tired, or have ADHD. That means the user, and anyone the text is for. Open with the main point and what they have to do. Past a few sentences, use short sections with headings that say what's inside. A shorter text, a commit, or a PR comment stays plain. Bold only what they must not miss. Give each sentence one idea, use one word for one thing, and leave no \"it\" or \"this\" that could mean two things. Never cut a fact they need (skills/kit-rules/reference/output.md sections 1 and 5)."

// attackFirst is the short form of verify.md's rule on security changes, said on
// every prompt since the rule alone didn't hold deep in a session.
const attackFirst = "Before you call a change to a guard, a parser, auth, secrets, or outside input done, list every other form that reaches the same result and run them as one table. What the code can't tell must ask or block, never pass (skills/kit-rules/reference/verify.md)."

// checkTells is checkClaims for AI tells: ChatSlop reads a reply only once
// it's on screen. It names the habits behind most hits in the guard's log, so
// it needs no skill loaded. Left out with chat-slop in disabled_rules.
const checkTells = "Before you send a reply, look for the habits behind most AI tells: a colon joining two clauses, AI vocabulary such as robust, crucial, or leverage, and bold inside a sentence. Rewrite the sentence around its fact, since a synonym keeps the tell."

// PromptReminders repeats, on each UserPromptSubmit, the rules a long session
// drifts from, in context the user never sees. Each is a context of its own, so
// each gets the label.
func PromptReminders(h *hook.Hook) error {
	const event = "UserPromptSubmit"
	if h.Payload.Err != nil || h.Config() == nil {
		return nil
	}
	askToCheckClaims(h, event)
	h.AddContext(event, writeToSkim)
	h.AddContext(event, attackFirst)
	if !h.RuleDisabled(chatSlop) {
		h.AddContext(event, checkTells)
	}
	return nil
}
