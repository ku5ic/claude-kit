package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/cite"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/transcript"
)

var (
	// fixReview is a typed /code-review that asks for its fixes.
	fixReview = regexp.MustCompile(`(?s)code-review\b.*--fix\b`)
	// fixesReply is a reply calling the edits since a review its fixes.
	fixesReply = regexp.MustCompile(`(?i)\bfix(es|ed)?\b.*\breview|\breview.*\bfix(es|ed)?\b`)
)

// stopReadVersion is stopRead's shape. Bump it when stopRead or sessionWalk
// gains or changes a field: a saved read of another version is dropped and
// the transcript read whole, so no field needs a zero value that suits an
// old walk.
const stopReadVersion = 6

// stopRead is where the last readSession left the session's transcript: the
// offset and line past what it read, where the current turn starts, and
// the walk so far.
type stopRead struct {
	Version    int          `json:"version"`
	Path       string       `json:"path"`
	Offset     int64        `json:"offset"`
	Line       int          `json:"line"`
	TurnOffset int64        `json:"turn_offset"`
	TurnLine   int          `json:"turn_line"`
	Walk       *sessionWalk `json:"walk"`
}

// sessionWalk is what a session's transcript shows about its reviews, code
// edits, ticked plans, and the user's answers, kept between hook runs so each
// one reads only the lines since the last. Lines are transcript line numbers;
// -1 is never.
type sessionWalk struct {
	LastEdit   int             `json:"last_edit"`
	LastReview int             `json:"last_review"`
	Started    map[string]int  `json:"started"` // review tool_use or task id -> its start line
	Running    map[string]bool `json:"running"` // the started reviews with no notification yet
	Ticked     []string        `json:"ticked"`  // plans this turn edited, or changed through Bash
	// ReviewArrived is where a finished review's notification landed, and
	// ReviewReported where a review scratch report was last written.
	// ArrivedAt is the notification's own time.
	ReviewArrived  int    `json:"review_arrived"`
	ArrivedAt      string `json:"arrived_at"`
	ReviewReported int    `json:"review_reported"`
	// ReportWrites is a report write's tool_use id -> its line and path,
	// until its result, since a write another guard denied wrote no report.
	ReportWrites map[string]reportWrite `json:"report_writes"`
	// Cited is the files the last review report written cites: an edit to
	// one of them is a fix for its findings, and needs no second review.
	Cited []string `json:"cited"`
	// CodeEdits is the code edits, by an edit tool or a recorded Bash call,
	// whose result hasn't come: an edit counts from its call, then again
	// from its result, so a review launched beside it in one message
	// doesn't cover it.
	CodeEdits map[string]bool `json:"code_edits"`
	// EditPrev is LastEdit before each pending edit tool's call, put back
	// when a guard denies it.
	EditPrev map[string]int `json:"edit_prev"`
	// HoldFrom is where a finished review that didn't ask for its fixes
	// landed, and Answered where the user last answered: a typed prompt,
	// or an AskUserQuestion's result. Asks is the questions with no result
	// yet, Fixes the --fix reviews by id, and FixTurn whether this turn's
	// prompt typed one.
	HoldFrom int             `json:"hold_from"`
	Answered int             `json:"answered"`
	Asks     map[string]bool `json:"asks"`
	Fixes    map[string]bool `json:"fixes"`
	FixTurn  bool            `json:"fix_turn"`
	// Held is a plan-done block waiting for Claude's reply: one line
	// calling the edits review fixes counts as a review up to that line.
	Held bool `json:"held"`
	// bashed is bashEdits, read fresh by each run: a Bash call's record is
	// written before its result, so it's there by the time the walk reads it.
	bashed map[string][]string
	root   string // the repo the walk reads cites under, set like bashed
	// listed is a dir's *.md files, read at the walk's first Bash call that
	// needs them.
	listed map[string][]listedFile
}

func newSessionWalk() *sessionWalk {
	return &sessionWalk{LastEdit: -1, LastReview: -1, Started: map[string]int{}, Running: map[string]bool{}, ReviewArrived: -1, ReviewReported: -1, ReportWrites: map[string]reportWrite{}, CodeEdits: map[string]bool{}, EditPrev: map[string]int{},
		HoldFrom: -1, Answered: -1, Asks: map[string]bool{}, Fixes: map[string]bool{}}
}

// start records review id starting at line, as a --fix one when fix.
func (w *sessionWalk) start(id string, line int, fix bool) {
	w.Started[id], w.Running[id] = line, true
	if fix {
		w.Fixes[id] = true
	}
}

// step takes in entry e. isCode is false for paths whose edits aren't code
// (scratch, outside the repo).
func (w *sessionWalk) step(h *hook.Hook, e transcript.Entry, plansDir string, isCode func(string) bool) {
	w.notices(e)
	if e.StartsTurn() {
		if e.FromUser() && !isNotification(e.Text) {
			w.Answered, w.FixTurn = e.Line, fixReview.MatchString(e.Text)
		}
		w.Ticked = nil
		return
	}
	for _, b := range e.Blocks {
		if b.Type == "tool_result" {
			w.result(e.Line, b)
		}
	}
	if e.Type == "user" && e.IsMeta && strings.Contains(e.Text, planDoneHeld) {
		w.Held = true
	}
	if e.Type != "assistant" {
		return
	}
	w.heldReply(e)
	for _, b := range e.ToolUses() {
		w.toolUse(h, e, b, plansDir, isCode)
	}
}

// notices takes in a review e launches, and each review a notification in
// e ends, which arrives as a user message or a queued command.
func (w *sessionWalk) notices(e transcript.Entry) {
	if id := launchedReview(e.Notice); id != "" {
		w.start(id, e.Line, w.FixTurn)
	}
	for _, text := range []string{e.Text, e.Notice} {
		for _, r := range endedReviews(text, w.Started) {
			w.ended(r, e)
		}
	}
}

// ended takes in review r, whose notice is in e.
func (w *sessionWalk) ended(r endedReview, e transcript.Entry) {
	delete(w.Running, r.id)
	if !r.completed {
		return
	}
	w.LastReview, w.ReviewArrived, w.ArrivedAt = max(w.LastReview, r.started), e.Line, e.Timestamp
	if !w.Fixes[r.id] {
		w.HoldFrom = e.Line
	}
}

// result takes in tool result b at line: an AskUserQuestion's answer, a
// review report's write, or a code edit's outcome.
func (w *sessionWalk) result(line int, b transcript.Block) {
	if w.Asks[b.ToolUseID] {
		if !b.IsError {
			w.Answered = line
		}
		delete(w.Asks, b.ToolUseID)
	}
	if write, ok := w.ReportWrites[b.ToolUseID]; ok {
		if !b.IsError {
			w.reported(write)
		}
		delete(w.ReportWrites, b.ToolUseID)
	}
	if w.CodeEdits[b.ToolUseID] {
		w.edited(line, b)
	}
}

// reported takes in a review report written, and the files it cites.
func (w *sessionWalk) reported(write reportWrite) {
	w.ReviewReported = max(w.ReviewReported, write.Line)
	if data, err := os.ReadFile(write.Path); err == nil {
		w.Cited = cite.Files(w.root, string(data))
	}
}

// edited takes in a code edit's result at line. A denied edit tool wrote
// nothing: its call's bump comes back off. A failed Bash command may still
// have written.
func (w *sessionWalk) edited(line int, b transcript.Block) {
	if prev, ok := w.EditPrev[b.ToolUseID]; ok && b.IsError {
		w.LastEdit = prev
	} else {
		w.LastEdit = max(w.LastEdit, line)
	}
	delete(w.CodeEdits, b.ToolUseID)
	delete(w.EditPrev, b.ToolUseID)
}

// heldReply is Claude's reply to a plan-done block: one line calling the
// edits review fixes counts as a review up to that line.
func (w *sessionWalk) heldReply(e transcript.Entry) {
	text := strings.TrimSpace(e.PromptText())
	if !w.Held || text == "" {
		return
	}
	if !strings.Contains(text, "\n") && fixesReply.MatchString(text) && w.LastReview >= 0 {
		w.LastReview = e.Line
	}
	w.Held = false
}

// toolUse takes in one tool call of e: a review launched, a question
// asked, a review report written, a plan ticked, or a code edit.
func (w *sessionWalk) toolUse(h *hook.Hook, e transcript.Entry, b transcript.Block, plansDir string, isCode func(string) bool) {
	switch {
	case b.Name == "Skill" && b.Input.Skill == reviewSkill:
		w.start(b.ID, e.Line, w.FixTurn || strings.Contains(b.Input.Args, "--fix"))
	case b.Name == "AskUserQuestion":
		w.Asks[b.ID] = true
	case slices.Contains(transcript.EditTools, b.Name) && scratchReport(h, b.Path(), "review"):
		w.ReportWrites[b.ID] = reportWrite{e.Line, b.Path()}
	case slices.Contains(transcript.EditTools, b.Name):
		w.editCall(e.Line, b, plansDir, isCode)
	case b.Name == "Bash":
		w.bashReported(h, e, b.Input.Command)
		if code := slices.DeleteFunc(slices.Clone(w.bashed[b.ID]), func(p string) bool { return !isCode(p) }); len(code) > 0 && !w.fixes(code...) {
			w.LastEdit, w.CodeEdits[b.ID] = e.Line, true
		}
		w.Ticked = append(w.Ticked, w.bashTicked(b.Input.Command, e.Timestamp, plansDir)...)
	}
}

// editCall takes in an edit tool's call at line: a plan it ticks, or a
// code edit that isn't a review's fix.
func (w *sessionWalk) editCall(line int, b transcript.Block, plansDir string, isCode func(string) bool) {
	switch p := b.Path(); {
	case fsx.Within(plansDir, p):
		w.Ticked = append(w.Ticked, p)
	case isCode(p) && !w.fixes(p):
		w.EditPrev[b.ID] = w.LastEdit
		w.LastEdit, w.CodeEdits[b.ID] = line, true
	}
}

// reportWrite is where a review report write was called, and the report.
type reportWrite struct {
	Line int    `json:"line"`
	Path string `json:"path"`
}

// fixes is whether an edit to paths fixes the last review report's
// findings: a review has finished, and the report cites every one.
func (w *sessionWalk) fixes(paths ...string) bool {
	return w.LastReview >= 0 && !slices.ContainsFunc(paths, func(p string) bool {
		return !slices.Contains(w.Cited, fsx.Abs(w.root, p)) && !slices.Contains(w.Cited, fsx.PhysicalPath(p))
	})
}

// bashReported takes in each review report a Bash call wrote after a
// review: one command names, or any when it asks kit scratch-dir for the path.
func (w *sessionWalk) bashReported(h *hook.Hook, e transcript.Entry, command string) {
	if w.LastReview < 0 {
		return
	}
	asked := strings.Contains(command, "scratch-dir review")
	for _, p := range w.changed(project.ScratchDir(h.Paths, h.Payload.Cwd()), e.Timestamp, func(f listedFile) bool {
		return (asked || f.named.MatchString(command)) && scratchReport(h, f.path, "review")
	}) {
		w.reported(reportWrite{e.Line, p})
	}
}

// bashTicked is each plan in plansDir that command names and that changed
// after at: the bash-edits record holds only code files, so it can't show a
// plan a Bash call ticked.
func (w *sessionWalk) bashTicked(command, at, plansDir string) []string {
	return w.changed(plansDir, at, func(f listedFile) bool { return f.named.MatchString(command) })
}

// changed is each *.md file in dir that wanted accepts and that changed
// after at, a Bash call's timestamp.
func (w *sessionWalk) changed(dir, at string, wanted func(listedFile) bool) []string {
	start, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil
	}
	files, ok := w.listed[dir]
	if !ok {
		paths, _ := filepath.Glob(filepath.Join(dir, "*.md"))
		for _, p := range paths {
			files = append(files, listedFile{p, namesFile(filepath.Base(p))})
		}
		if w.listed == nil {
			w.listed = map[string][]listedFile{}
		}
		w.listed[dir] = files
	}
	var out []string
	for _, f := range files {
		if wanted(f) && changedAfter(f.path, start) {
			out = append(out, f.path)
		}
	}
	return out
}

// changedAfter is whether the file at path was modified after t.
func changedAfter(path string, t time.Time) bool {
	info, err := os.Stat(path)
	return err == nil && info.ModTime().After(t)
}

// listedFile is a file's path, and named, which matches a command naming it.
type listedFile struct {
	path  string
	named *regexp.Regexp
}

// namesFile matches name with no file-name character on either side:
// "plan.md" is in "plans/plan.md", not in "myplan.md".
func namesFile(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^\w.-])` + regexp.QuoteMeta(name) + `(?:$|[^\w.-])`)
}

// readSession is the transcript's sessionWalk, and with wantTurn its current
// turn, reading only what the last run hadn't: the walk from where it
// stopped, and the turn, when wanted, from its start. A caller that drops
// the turn reads from the walk's offset, so an edit mid-turn doesn't decode
// the whole turn again. A different, shorter, or unrecorded transcript is
// read whole. A read error returns what was read and saves nothing: the
// hook fails open.
func readSession(h *hook.Hook, path, root, plansDir string, isCode func(string) bool, wantTurn bool) ([]transcript.Entry, *sessionWalk) {
	file := h.Paths.SessionFile(cache.StopRead, h.Payload.SessionID(), cache.RootKey(root))
	var st stopRead
	info, statErr := os.Stat(path)
	if data, err := os.ReadFile(file); err != nil || statErr != nil || json.Unmarshal(data, &st) != nil || st.Version != stopReadVersion || st.Path != path || st.Walk == nil || info.Size() < st.Offset {
		st = stopRead{Version: stopReadVersion, Path: path, Walk: newSessionWalk()}
	}
	st.Walk.bashed, st.Walk.root = bashEdits(h), root
	var turn []transcript.Entry
	seen := st.Offset
	from, fromLine := st.Offset, st.Line
	if wantTurn {
		from, fromLine = st.TurnOffset, st.TurnLine
	}
	var err error
	st.Offset, st.Line, err = transcript.EachFrom(path, from, fromLine, func(e transcript.Entry, end int64) {
		if end > seen {
			st.Walk.step(h, e, plansDir, isCode)
		}
		if e.StartsTurn() {
			turn, st.TurnOffset, st.TurnLine = nil, end, e.Line
			return
		}
		turn = append(turn, e)
	})
	// A failed read keeps the saved state: its offset fell back to the
	// turn's start, and the walk didn't see what lies past it.
	if file != "" && !h.DryRun && err == nil {
		if data, err := json.Marshal(st); err == nil {
			_ = fsx.WriteAtomic(file, data, 0o600)
		}
	}
	return turn, st.Walk
}
