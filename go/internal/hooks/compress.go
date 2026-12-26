package hooks

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/compress"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
	"github.com/ku5ic/claude-kit/go/internal/stats"
)

// easyRead is the rule CheckCompress sends a text back by.
const easyRead = "easy-read"

// CheckCompress sends back a plan, a scratch report, or a post that's hard to
// read (go/internal/compress), then its rewrite when that lost a fact, once
// each per destination. A plan or report also needs a short top. An agent's
// hand-back is never read, since only Claude reads it. It needs no model run,
// so it goes before verify-claims in each dispatcher. PreToolUse.
func CheckCompress(h *hook.Hook) error {
	p := h.Payload
	if p.Err != nil {
		return p.Err
	}
	if h.Config() == nil || earlierDeny(h) || criticPending(h) {
		return nil
	}
	s, ok := sendingOf(h)
	if !ok || s.kind == config.KindScratch && (!ToppedReport(s.where) || !atScratchRoot(h.Paths, p.FilePath())) {
		return nil
	}
	returnHard(h, s)
	return nil
}

// returned is the record of a text sent back: the stage it's at, the text,
// which its rewrite is compared with, and a post's fields that read well, which
// its rewrite has no reason to change.
type returned struct {
	Stage stage    `json:"stage"`
	Text  string   `json:"text"`
	Kept  []string `json:"kept,omitempty"`
}

type stage string

const (
	stageHard stage = "hard" // sent back for how it reads
	stageLost stage = "lost" // its rewrite sent back for a lost fact
	// stageDone is a document whose rewrite went through: a section cut from it
	// later is no lost fact. It holds no text. A post's record is removed.
	stageDone stage = "done"
)

// keptReturned is how many posts sent back a destination's record holds.
const keptReturned = 8

// readReturned is the records at path: a document's one, or the posts a
// destination sent back, the newest last. A file that can't be read is done,
// so its text goes through.
func readReturned(path string) []returned {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	var records []returned
	if err != nil || json.Unmarshal(data, &records) != nil {
		return []returned{{Stage: stageDone}}
	}
	return records
}

// saveReturned keeps the newest records at marker, and no file with none. False
// when they can't be saved.
func saveReturned(h *hook.Hook, marker string, records []returned) bool {
	if len(records) == 0 {
		if !h.DryRun {
			_ = os.Remove(marker)
		}
		return true
	}
	data, _ := json.Marshal(records[max(len(records)-keptReturned, 0):])
	return markOnce(h, marker, data, easyRead)
}

// returnHard denies the call sending s when s is hard to read, or when it's the
// rewrite of such a text and lost a fact. After that s goes through, whatever
// it says, so a wrong flag costs two rounds at most.
func returnHard(h *hook.Hook, s sending) {
	if !h.Config().ReadsTexts() {
		return
	}
	marker := s.marker(h, cache.Compress)
	prose := slices.DeleteFunc(slices.Clone(s.prose), func(text string) bool { return strings.TrimSpace(text) == "" || isMarkup(text) })
	if marker == "" || len(prose) == 0 {
		return
	}
	records := readReturned(marker)
	at := slices.IndexFunc(records, func(was returned) bool { return s.revised() || was.isRewrittenAs(prose) })
	switch {
	case at < 0:
		returnFirst(h, s, records, prose)
	// An edit may be one of several that make up the rewrite.
	case records[at].Stage != stageDone && !s.partial:
		returnRewrite(h, s, records, at, strings.Join(prose, "\n\n"))
	}
}

// returnFirst denies the call sending s, whose texts to read are prose, when
// one of them is hard to read.
func returnFirst(h *hook.Hook, s sending, records []returned, prose []string) {
	form := compress.Post
	if s.revised() {
		form = compress.Topped
	}
	r := returned{Stage: stageHard, Text: strings.Join(prose, "\n\n")}
	var causes []compress.Finding
	for _, text := range prose {
		found := compress.Causes(h.Config(), text, form)
		if len(found) == 0 {
			r.Kept = append(r.Kept, text)
		}
		causes = append(causes, found...)
	}
	if len(causes) == 0 {
		return
	}
	if decision, _ := h.Decision(); decision == "deny" {
		r = returned{Stage: stageDone} // as skipLost
	}
	returnText(h, s, append(records, r), len(records), hardMessage(s, causes))
}

// returnRewrite denies the call sending text, the rewrite of the record at,
// when it lost a fact for the first time, and else ends the wait for one.
func returnRewrite(h *hook.Hook, s sending, records []returned, at int, text string) {
	was := records[at]
	if lost := compress.Lost(was.Text, text); was.Stage == stageHard && len(lost) > 0 {
		records[at].Stage = stageLost
		returnText(h, s, records, at, lostMessage(s, lost, compress.Limits(was.Text, text)))
		return
	}
	if text == was.Text {
		h.Log(kitlog.Guards, kitlog.EventResent, "rule", easyRead)
	}
	closeReturned(h, s, records, at)
}

// isRewrittenAs is whether a post of the fields prose is the rewrite of r. It
// keeps each field that read well, such as a ticket's title, and shares half
// its words with r. A rewrite may lose a fact or add one, and a post that does
// both is about something else.
func (r returned) isRewrittenAs(prose []string) bool {
	if slices.ContainsFunc(r.Kept, func(field string) bool { return !slices.Contains(prose, field) }) {
		return false
	}
	text := strings.Join(prose, "\n\n")
	if text == r.Text {
		return true
	}
	if n, all := stats.Shared(text, r.Text); all == 0 || n*2 < all {
		return false
	}
	return len(compress.Lost(r.Text, text)) == 0 || len(compress.Lost(text, r.Text)) == 0
}

// returnText denies the call sending s with msg, and keeps records for the next
// text there. A rule that lets s through closes the one at.
func returnText(h *hook.Hook, s sending, records []returned, at int, msg string) {
	if !saveReturned(h, s.marker(h, cache.Compress), records) {
		return
	}
	if !h.Deny(msg, easyRead) {
		closeReturned(h, s, records, at)
		return
	}
	// check-size lets a rewrite through whatever its length, this one too.
	if marker := s.marker(h, cache.Size); !s.revised() && h.Config().SizeBudgets.Of(s.kind) > 0 {
		markOnce(h, marker, []byte(sentBackMark), "size")
	}
}

// skipLost keeps s's rewrite from being compared with s, for a check that sent
// s back too and may have asked Claude to cut a fact.
func skipLost(h *hook.Hook, s sending) {
	marker := s.marker(h, cache.Compress)
	if records := readReturned(marker); len(records) > 0 {
		closeReturned(h, s, records[:1], 0)
	}
}

// closeReturned ends the wait for the rewrite of the record at.
func closeReturned(h *hook.Hook, s sending, records []returned, at int) {
	left := slices.Delete(slices.Clone(records), at, at+1)
	if s.revised() {
		left = []returned{{Stage: stageDone}}
	}
	saveReturned(h, s.marker(h, cache.Compress), left)
}

// page is a text that opens as HTML or XML does. Slack's <@U1> and <https://..>
// don't, and neither does a PR template's comment.
var page = lazyre.New(`(?i)^\s*<(?:!doctype\b|\?xml\b|[a-z][\w-]*[\s/>])`)

// isMarkup is whether a post's field is a page's markup or JSON, which nobody
// reads as it's written.
func isMarkup(text string) bool {
	return page().MatchString(text) || strings.ContainsAny(strings.TrimSpace(text)[:1], "{[") && json.Valid([]byte(text))
}

// How many causes, and how many lost facts, a message names.
const (
	shownCauses = 8
	shownLost   = 20
)

// lostMessage names each fact s lost, and each limiting word whose count
// changed, then what to do.
func lostMessage(s sending, lost []compress.Fact, changed []compress.Change) string {
	lines := []string{fmt.Sprintf("%s lost %d fact(s) its first version had", s.where, len(lost))}
	for _, f := range lost[:min(len(lost), shownLost)] {
		lines = append(lines, layout.KV(f.Kind, f.Text))
	}
	if more := len(lost) - shownLost; more > 0 {
		lines = append(lines, layout.KV("more", fmt.Sprintf("%d more", more)))
	}
	for _, c := range changed {
		lines = append(lines, layout.KV("note", c.String()))
	}
	do := "put each back"
	if s.revised() {
		do += `, or name it under a "Left out" heading with the reason`
	}
	return strings.Join(append(lines, layout.KV("do", do), layout.KV("then", s.retry)), "\n")
}

// hardMessage names what makes s hard to read, by line, then what to do.
func hardMessage(s sending, causes []compress.Finding) string {
	lines := []string{s.where + " is hard to read"}
	for _, c := range causes[:min(len(causes), shownCauses)] {
		lines = append(lines, layout.KV(fmt.Sprintf("line %d", c.Line), c.String()))
	}
	if more := len(causes) - shownCauses; more > 0 {
		lines = append(lines, layout.KV("more", fmt.Sprintf("%d more", more)))
	}
	untopped := func(f compress.Finding) bool { return f.Kind == compress.Top }
	if slices.ContainsFunc(causes, untopped) {
		lines = append(lines, layout.KV("do", "open with a ## TL;DR of "+strings.Join(compress.TopLabels, ", ")+`, in that order, "none" where there's nothing to say`))
	}
	// Causes puts what's wrong with the top first.
	if !untopped(causes[len(causes)-1]) {
		lines = append(lines, layout.KV("do", "split or cut each part named above, per skills/kit-rules/reference/output.md sections 1 and 5"))
	}
	return strings.Join(append(lines,
		layout.KV("keep", "every number, path, link, and code span"),
		layout.KV("then", s.retry)), "\n")
}
