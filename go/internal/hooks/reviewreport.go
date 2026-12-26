package hooks

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/transcript"
)

// ReviewReport holds the first AskUserQuestion or Stop after a finished
// /code-review, once, when no review scratch report was written after
// it. A forked review's report reaches only Claude
// (skills/kit-rules/reference/output.md section 3), so the user would
// otherwise decide on findings they never saw.
func ReviewReport(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	stop := h.Payload.String(hook.KeyHookEventName) == "Stop"
	path := h.Payload.String(hook.KeyTranscriptPath)
	if !stop && h.Payload.String(hook.KeyToolName) != "AskUserQuestion" || !fsx.IsFile(path) {
		return nil
	}
	walk := reviewWalk(h, path)
	if walk == nil {
		return nil
	}
	// One block per review: the marker holds the line of the review whose
	// block was shown, so a retried Stop or a later turn can't loop on it.
	marker := h.Paths.SessionFile(cache.ReviewReport, h.Payload.SessionID())
	arrived := strconv.Itoa(walk.ReviewArrived)
	// An AskUserQuestion sent beside the report's Write runs before that
	// Write's result is in, so a pending one counts there.
	pending := !stop && slices.ContainsFunc(slices.Collect(maps.Values(walk.ReportWrites)), func(w reportWrite) bool { return w.Line > walk.ReviewArrived })
	if seen, _ := os.ReadFile(marker); walk.ReviewArrived <= walk.ReviewReported || pending || string(seen) == arrived || reportedSince(h, walk.ArrivedAt) {
		return nil
	}
	if !markOnce(h, marker, []byte(arrived), "review-report") {
		return nil
	}
	reason := "a /code-review finished, and its findings reached only you\n" +
		layout.KV("do", "write them, in the report-format skill's shape, to the path `kit scratch-dir review <slug>` prints") + "\n" +
		layout.KV("then", "reply with its path, per skills/kit-rules/reference/output.md section 3, before asking about them")
	if stop {
		return h.Block(reason, "review-report")
	}
	h.Deny(reason, "review-report")
	return nil
}

// reportedSince is whether a review scratch report changed after at, when a
// review's notification landed: the walk sees only the edit tools, and Bash
// can write a report too.
func reportedSince(h *hook.Hook, at string) bool {
	arrived, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return false
	}
	dir, err := project.ScratchDir(h.Paths, h.Payload.Cwd(), false)
	if err != nil {
		return false
	}
	reports, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	return slices.ContainsFunc(reports, func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && info.ModTime().After(arrived) && scratchReport(h, path, "review")
	})
}

// ReviewNotice adds a line asking for proof of each finding when a finished
// /code-review's notification arrives as a prompt. A --fix review has
// already acted on its findings, so it gets none.
func ReviewNotice(h *hook.Hook) error {
	prompt, path := h.Payload.String(hook.KeyPrompt), h.Payload.String(hook.KeyTranscriptPath)
	if h.Payload.Err != nil || !isNotification(prompt) || !fsx.IsFile(path) {
		return nil
	}
	walk := reviewWalk(h, path)
	if walk == nil {
		return nil
	}
	if slices.ContainsFunc(endedReviews(prompt, walk.Started), func(r endedReview) bool { return r.completed && !walk.Fixes[r.id] }) {
		h.AddContext("UserPromptSubmit", "That /code-review finished. Prove each finding before writing its report, per skills/kit-rules/reference/verify.md section 1.")
	}
	return nil
}

// reviewWalk is the walk of the transcript at path, outside a repo too,
// where no edit is code; nil when it can't be read.
func reviewWalk(h *hook.Hook, path string) *planWalk {
	cwd := h.Payload.Cwd()
	if root := git.Toplevel(cwd); root != "" {
		// stop-checks' saved walk, read only past where it stopped.
		_, walk := readSession(h, path, root, project.PlanDir(h.Paths, cwd), codeIn(h, root), false)
		return walk
	}
	walk := newPlanWalk()
	noCode := func(string) bool { return false }
	if _, _, err := transcript.EachFrom(path, 0, 0, func(e transcript.Entry, _ int64) { walk.step(h, e, "", noCode) }); err != nil {
		return nil
	}
	return walk
}
