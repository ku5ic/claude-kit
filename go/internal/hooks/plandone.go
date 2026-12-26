package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/planfile"
	"github.com/ku5ic/claude-kit/go/internal/transcript"
)

var (
	// A typed /code-review forks with this launch record; a Skill call is
	// known by its tool_use id. Either one's task-notification names it.
	launchTag = regexp.MustCompile(`<forked-skill-launch>(.*?)</forked-skill-launch>`)
)

// planDoneHeld follows the plan's path in the plan-done block, and finds
// that block's feedback in the transcript.
const planDoneHeld = "is done, but /code-review hasn't finished since the last code edit"

// launchedReview is the task id of a /code-review that text records forking, or "".
func launchedReview(text string) string {
	m := launchTag.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	var launch struct {
		AgentID   string `json:"agentId"`
		SkillName string `json:"skillName"`
	}
	if json.Unmarshal([]byte(m[1]), &launch) != nil || launch.SkillName != reviewSkill {
		return ""
	}
	return launch.AgentID
}

// isNotification is whether text is a task-notification, which arrives
// as a user message or a queued command.
func isNotification(text string) bool {
	return strings.HasPrefix(strings.TrimSpace(text), "<task-notification>")
}

// agentMessage opens a message from another session, a teammate, or a
// subagent, with or without Claude Code's line above it.
var agentMessage = regexp.MustCompile(`^\s*(?:Another Claude session sent a message(?: while you were working)?:\s*)?<(?:agent|cross-session|teammate)-message\s`)

// relayed is whether nobody typed text: a task-notification or an
// agentMessage.
func relayed(text string) bool { return isNotification(text) || agentMessage.MatchString(text) }

// endedReview is a review a task-notification reports: the transcript line
// it was started on, its id, and whether it completed. A killed review, or
// one cut off at its turn limit, ended but never counts.
type endedReview struct {
	started   int
	id        string
	completed bool
}

// endedReviews are the reviews text's task-notifications report. Each
// notice is read on its own, since one entry can carry several.
func endedReviews(text string, started map[string]int) []endedReview {
	if !isNotification(text) {
		return nil
	}
	var out []endedReview
	for _, notice := range strings.Split(text, "<task-notification>")[1:] {
		n := transcript.ParseNotice(notice)
		for _, id := range []string{n.ToolUseID, n.TaskID} {
			if line, ok := started[id]; ok && id != "" {
				out = append(out, endedReview{line, id, n.Status == "completed"})
				break
			}
		}
	}
	return out
}

// done is the Stop hook's end-of-plan moment (skills/kit-rules/reference/verify.md): plan
// is the plan whose last open step this turn ticked, else ""; reviewed is
// whether a /code-review started after the last code edit, anywhere in the
// transcript, has finished or is still running.
func (w *sessionWalk) done() (plan string, reviewed bool) {
	for _, path := range w.Ticked {
		if data, err := os.ReadFile(path); err == nil {
			if s := planfile.Steps(data); !planfile.Open().Match(s) && planfile.Done().Match(s) {
				plan = path
			}
		}
	}
	running := false
	for id := range w.Running {
		running = running || w.Started[id] > w.LastEdit
	}
	return plan, w.LastReview > w.LastEdit || running
}

// launched is true when the transcript shows a /code-review started.
func (w *sessionWalk) launched() bool { return len(w.Started) > 0 }

// planDone holds a stop while a finished plan waits for /code-review since
// the last code edit (skills/kit-rules/reference/verify.md). On a retry it
// holds only until a review has launched: the edits since one may be its
// fixes, which need no second review. A session that can't launch one
// stops on the second retry, told so. held is whether planDone decided the
// stop, which a disabled or shadowed rule never does.
func planDone(h *hook.Hook, walk *sessionWalk, root string, retry bool) (held bool, err error) {
	marker := h.Paths.SessionFile(cache.ReviewReport, h.Payload.SessionID(), "plan-done")
	plan, reviewed := walk.done()
	if plan == "" || reviewed || retry && (walk.launched() || !h.RuleEnforced("plan-done")) {
		return false, nil
	}
	if retry && marker != "" && fsx.IsFile(marker) {
		_ = os.Remove(marker)
		h.Notify(fmt.Sprintf("kit plan-done: let through, plan %s is done with no /code-review since the last code edit", fsx.Rel(root, plan)))
		return true, nil
	}
	if marker != "" && !h.DryRun {
		if retry {
			_ = fsx.WriteAtomic(marker, nil, 0o600)
		} else {
			_ = os.Remove(marker)
		}
	}
	const review = "run it now, or wait for the one running"
	const fixes = "the edits since are only fixes for that review's findings: say so in one line, no second review (skills/kit-rules/reference/verify.md section 5)"
	verify := layout.KV("then", "the runtime pass (/verify) when the change has observable behavior")
	todo := []string{layout.KV("do", review), verify, layout.KV("or", fixes)}
	if walk.LastReview >= 0 {
		todo = []string{layout.KV("if", fixes), layout.KV("else", review), verify}
	}
	err = h.Block(fmt.Sprintf("plan %s %s\n", fsx.Rel(root, plan), planDoneHeld)+strings.Join(todo, "\n"), "plan-done")
	return err != nil, err
}
