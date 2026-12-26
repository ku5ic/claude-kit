package bashguard

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/transcript"
)

// plainPush is a whole command that pushes one branch to one named remote,
// all in literal words: the only form a yes covers, since any other can
// send something the user didn't have in mind.
var plainPush = regexp.MustCompile(`^\s*git(?:[ \t]+-C[ \t]+[\w./-]+)?[ \t]+push(?:[ \t]+(?:-u|--set-upstream|-q|--quiet))*[ \t]+([A-Za-z0-9][\w.-]*)[ \t]+([A-Za-z0-9][\w./-]*)\s*$`)

// approvedPush is whether the command is a plainPush of the session repo's
// current branch, to the remote it tracks or else origin, that the user
// approved. A subagent's transcript path is the main session's, whose yes
// wasn't for it.
func (st *state) approvedPush(dir string) bool {
	p := st.h.Payload
	m := plainPush.FindStringSubmatch(p.String(hook.KeyInputCommand))
	if m == nil || p.String(hook.KeyAgentID) != "" {
		return false
	}
	remote, branch := m[1], m[2]
	repo := git.Toplevel(st.gitFolder(dir))
	if repo == "" || repo != git.Toplevel(p.Cwd()) || branch != st.currentBranch(dir) {
		return false
	}
	// An error is a branch that tracks nothing yet.
	tracked, _ := git.Line(repo, "config", "--get", "branch."+branch+".remote")
	return remote == cmp.Or(tracked, "origin") && pushApproved(p.String(hook.KeyTranscriptPath), st.h.Shell, branch)
}

// pushApproved is whether the last thing the user said in the transcript at
// path, typed or picked in an AskUserQuestion, asks to push branch, and no
// push has run since. One said before the transcript's tail doesn't count.
func pushApproved(path, shell, branch string) bool {
	tail, err := transcript.Tail(path, math.MaxInt)
	if err != nil {
		return false
	}
	asks := func(text string) bool { return asksForPush(text, branch) }
	since, asked := tail, false
	for i, e := range slices.Backward(tail) {
		if text, ok := e.Typed(); ok {
			since = tail[i+1:]
			asked = asks(text) || yesToPush.MatchString(text) && asks(offeredAction(lastReply(tail[:i])))
			break
		}
	}
	return stands(since, asked, asks, func(cmd string) bool { return isPush(cmd, shell) })
}

// isPush is whether cmd runs git push, or may in a part that didn't parse.
func isPush(cmd, shell string) bool {
	if !strings.Contains(cmd, "push") {
		return false
	}
	segs, unparsed := parseAll(cmd, shell)
	return unparsed || slices.ContainsFunc(gitCalls(segs, "", "", unparsed, nil), func(c commit) bool { return c.sub == "push" })
}

// yesToPush is a yes with nothing that narrows it but the words of the
// question it answers: "yes, commit it", never "yes, but wait".
var yesToPush = regexp.MustCompile(`(?i)^\s*(?:yes|y|yep|yeah|yup|sure|ok|okay|go|do|please)\b(?:[\s,.!]+(?:ahead|please|do|commit|push|and|then|it|this|that|both|them|now|all)\b)*[\s.!]*$`)

// offer opens a question that offers to do what follows.
var offer = regexp.MustCompile(`(?i)^(?:(?:should|shall|can)\s+i|want\s+me\s+to)\s+`)

// offeredAction is what reply's last line offers to do when it's a
// question, as a request for it reads: "Should I push it?" is "push it".
func offeredAction(reply string) string {
	line := strings.Trim(reply[strings.LastIndexByte(reply, '\n')+1:], " \t*_")
	question, ok := strings.CutSuffix(strings.TrimSpace(lastQuestion(line)), "?")
	if !ok {
		return ""
	}
	return offer.ReplaceAllString(question, "")
}

// requestObjects are the words that may follow "commit" or "push" in a
// request: what it takes, when, and where to.
const requestObjects = `(?:\s+(?:it|them|this|that|these|those|both|all|everything|now|too|again|first|please|commits?|step\s+\d+` +
	`|to\s+(?:it|origin|github|the\s+(?:remote|branch|pr)|(?:draft\s+)?pr(?:\s+#?\d+)?)` +
	`|(?:the|my|your|all|these|those|both)\s+(?:\w+\s+){0,2}(?:commits?|changes?|branch|fix(?:es)?|work)))*`

var (
	// pushHeld is a word that puts a push off, or only talks about one.
	pushHeld = regexp.MustCompile(`(?i)\b(?:when|once|after|if|unless|until|before|later|tomorrow|wait|hold|instead|or|why|how|whether|did|said|i['\x{2019}]ll|let\s+me)\b`)
	// pushRequest is a clause that asks for a push and names nothing the
	// guard can't place: "yes, push it", "commit and push the branch".
	pushRequest = regexp.MustCompile(`(?i)^(?:(?:yes|yep|yeah|ok|okay|sure|please|now|then|also|and|go\s+ahead|(?:can|could|would|will)\s+you)\s+)*` +
		`(?:(?:commit` + requestObjects + `|fix\s+(?:it|this|that|them|both))\s+(?:and|then)\s+(?:then\s+)?)?push` + requestObjects +
		`(?:\s+(?:and|then)\s+(?:then\s+)?(?:continue|go|start|open|watch|check|move|tell|let)\b.*)?$`)
	clauseSplit = regexp.MustCompile(`[,;:!?\n]|\.(?:\s|$)`)
	markup      = strings.NewReplacer("`", "", "*", "")
)

// asksForPush is whether text asks to push branch now. It takes only the
// wording pushRequest knows, so what it can't read asks the user.
func asksForPush(text, branch string) bool {
	// Named, the branch reads as "it": its words aren't the user's.
	text = strings.ReplaceAll(markup.Replace(text), branch, "it")
	if negated.MatchString(text) || pushHeld.MatchString(text) || strings.Contains(text, "?") && !directAsk.MatchString(text) {
		return false
	}
	return slices.ContainsFunc(clauseSplit.Split(text, -1), func(clause string) bool { return pushRequest.MatchString(strings.TrimSpace(clause)) })
}
