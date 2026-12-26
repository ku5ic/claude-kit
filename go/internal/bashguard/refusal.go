package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/transcript"
)

// questions are the AskUserQuestions of a transcript, each by its call's id.
type questions map[string]map[string]question

// add keeps the questions e asks.
func (asks questions) add(e transcript.Entry) {
	for _, b := range e.ToolUses() {
		if b.Name == "AskUserQuestion" {
			asks[b.ID] = offered(b.RawInput)
		}
	}
}

// declinedIn is whether an answer in entries turns a commit down.
func declinedIn(entries []transcript.Entry) bool {
	asks := questions{}
	return slices.ContainsFunc(entries, func(e transcript.Entry) bool {
		asks.add(e)
		return asks.declinedBy(e)
	})
}

// declinedBy is whether e holds an answer to one of asks that turns a
// commit down, or the user's rejection of a question about one.
func (asks questions) declinedBy(e transcript.Entry) bool {
	return slices.ContainsFunc(e.Blocks, func(b transcript.Block) bool {
		if b.Type != "tool_result" {
			return false
		}
		for text, q := range asks[b.ToolUseID] {
			if b.IsError && asksAboutCommit(text) {
				return true
			}
			if slices.ContainsFunc(picks(q, e.ToolUseResult.Answers[text]), func(pick string) bool { return declines(pick, text) }) {
				return true
			}
		}
		return false
	})
}

// bareNo is a no, or a wait, that ends its clause: "No, fix it first" and
// "hold on", but not "no problem".
var bareNo = regexp.MustCompile(`(?i)^\s*(?:n|no|nope|nah|never|no\s+thanks|no\s+thank\s+you|not\s+(?:yet|now|right\s+now)|cancel|abort|wait|hold\s+on|stop|(?:please\s+)?(?:don['\x{2019}]?t|do\s+not)(?:\s+do\s+(?:it|that))?)(?:\s+[-\x{2013}\x{2014}]|\s*(?:[,.!;:\n]|$))`)

// declines is whether prompt turns a commit down: in its own words, or with
// a bareNo to reply, the text before it, when reply's last line asks about
// one.
func declines(prompt, reply string) bool {
	asked, declined := commitIntent(prompt)
	return !asked && (declined || bareNo.MatchString(prompt) && asksAboutCommit(reply))
}

// asksAboutCommit is whether text's last line ends with a question about a
// commit, its message included. One about pushing it isn't, unless it asks
// for the commit too: "Push the commit too?".
func asksAboutCommit(text string) bool {
	question, ok := strings.CutSuffix(lastQuestion(text[strings.LastIndexByte(text, '\n')+1:]), "?")
	return ok && commitWord.MatchString(question) && (!pushWord.MatchString(question) || asksForCommit(question))
}

var pushWord = regexp.MustCompile(`(?i)\bpush\b`)

// clauseEnd splits a sentence where a negation may stop: "don't push, just
// commit it".
var clauseEnd = regexp.MustCompile(`(?i)[,\n]|\bbut\b`)

// listEnd opens the last item of a list a negation before it covers.
var listEnd = regexp.MustCompile(`(?i)^\s*(?:or|nor)\b`)

// turnsDown is whether scope, a sentence up to its commit word, negates the
// commit itself: in the commit's own clause, with a clause that is only a
// no ("Don't, under any circumstances, commit this"), or in a list an "or"
// ends ("don't push, tag, or commit").
func turnsDown(scope string) bool {
	clauses := clauseEnd.Split(scope, -1)
	last := clauses[len(clauses)-1]
	return negated.MatchString(last) || listEnd.MatchString(last) || slices.ContainsFunc(clauses, bareNo.MatchString)
}
