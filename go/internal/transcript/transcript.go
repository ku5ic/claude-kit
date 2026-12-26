// Package transcript reads Claude Code session transcripts: one JSON entry
// per line, user and assistant messages with their content blocks.
package transcript

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
)

// ForkSidecar is the .forked-skill.json Claude Code writes beside a forked
// skill's transcript at path, naming the skill.
func ForkSidecar(path string) string {
	return strings.TrimSuffix(path, ".jsonl") + ".forked-skill.json"
}

// EditTools are the tools that write a file.
var EditTools = []string{"Edit", "Write", "MultiEdit", "NotebookEdit"}

// readOnlyTools write no file. Any tool not here or in EditTools (Bash, a
// subagent, an MCP tool) may write one the transcript never names.
var readOnlyTools = []string{"Read", "Grep", "Glob", "WebFetch", "WebSearch", "ToolSearch", "Skill", "AskUserQuestion", "TodoWrite", "EnterPlanMode", "ExitPlanMode"}

// NamesEveryWrite is true when every tool entries called is an edit tool,
// whose paths Edits returns, or a read-only one.
func NamesEveryWrite(entries []Entry) bool {
	for _, e := range entries {
		if e.Type != "assistant" {
			continue
		}
		for _, b := range e.ToolUses() {
			if !slices.Contains(EditTools, b.Name) && !slices.Contains(readOnlyTools, b.Name) {
				return false
			}
		}
	}
	return true
}

// Entry is one transcript line.
type Entry struct {
	Line        int    `json:"-"` // 1-based
	Type        string `json:"type"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	// Origin is who sent a user entry: "human", a "task-notification", a
	// "peer" session; empty in transcripts that predate it.
	Origin struct {
		Kind string `json:"kind"`
	} `json:"origin"`
	// CompactSummary marks the user entry a compaction writes: Claude
	// Code's summary of the session so far, which no person typed.
	CompactSummary bool   `json:"isCompactSummary"`
	Timestamp      string `json:"timestamp"`
	// Cwd is the session's directory when the entry was written.
	Cwd string `json:"cwd"`
	// Content is a system entry's content: raw, since its shape isn't fixed.
	Content json.RawMessage `json:"content"`
	Message struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	Attachment struct {
		Type   string          `json:"type"`
		Model  string          `json:"model"`
		Prompt json.RawMessage `json:"prompt"`
		Origin struct {
			Kind string `json:"kind"`
		} `json:"origin"`
	} `json:"attachment"`
	// Text is the content when it's a plain string; Blocks when it's an array.
	Text   string  `json:"-"`
	Blocks []Block `json:"-"`
	// Notice is a system entry's content or a queued command's prompt, when
	// it's a plain string: where forked-skill launches and task
	// notifications land besides the user's own messages.
	Notice string `json:"-"`
	// ToolUseResult is a tool result's structured record, of which only an
	// AskUserQuestion's answers are kept.
	ToolUseResult ToolUseResult `json:"toolUseResult"`
}

// ToolUseResult is the part of a toolUseResult record the kit reads.
type ToolUseResult struct {
	// Answers is an AskUserQuestion's, each question to the label the user
	// picked or the text they typed.
	Answers map[string]string
}

// UnmarshalJSON keeps the answers of an AskUserQuestion's record, and
// nothing of another tool's: a string, or an object of another shape.
func (r *ToolUseResult) UnmarshalJSON(data []byte) error {
	// A Read or Bash record holds whole outputs: a byte scan skips a second
	// parse of them.
	if !bytes.Contains(data, []byte(`"answers"`)) {
		return nil
	}
	var aux struct {
		Answers map[string]string `json:"answers"`
	}
	if json.Unmarshal(data, &aux) == nil {
		r.Answers = aux.Answers
	}
	return nil
}

// Block is one content block.
type Block struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	ToolUseID string `json:"tool_use_id"` // a tool_result's tool_use
	IsError   bool   `json:"is_error"`    // a tool_result's: the call failed
	Name      string `json:"name"`
	Text      string `json:"text"`
	// Content is a tool_result's output: a string or an array of blocks.
	Content json.RawMessage `json:"content"`
	Input   struct {
		FilePath     string `json:"file_path"`
		NotebookPath string `json:"notebook_path"`
		Skill        string `json:"skill"`
		Args         string `json:"args"`          // a Skill call's
		Command      string `json:"command"`       // a Bash call's
		SubagentType string `json:"subagent_type"` // an Agent call's
		Prompt       string `json:"prompt"`        // an Agent call's
		Model        string `json:"model"`         // an Agent call's override
	} `json:"input"`
	// RawInput is a tool_use's whole input, as sent.
	RawInput json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a block, keeping a tool_use's input raw as well.
func (b *Block) UnmarshalJSON(data []byte) error {
	type plain Block
	var aux struct {
		plain
		RawInput json.RawMessage `json:"input"` // shallower, so it takes "input" from plain.Input
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*b = Block(aux.plain)
	b.RawInput = aux.RawInput
	if len(b.RawInput) > 0 {
		_ = json.Unmarshal(b.RawInput, &b.Input) // an input of another shape keeps only RawInput
	}
	return nil
}

// Path is the file a write tool targets: file_path, else notebook_path, else "".
func (b Block) Path() string {
	return cmp.Or(b.Input.FilePath, b.Input.NotebookPath)
}

// ResultText is a tool_result's output text: its string content, or its
// text blocks joined.
func (b Block) ResultText() string {
	var text string
	if json.Unmarshal(b.Content, &text) == nil {
		return text
	}
	var blocks []Block
	_ = json.Unmarshal(b.Content, &blocks)
	return joinText(blocks)
}

// StartsTurn reports whether e is a real user prompt: a user entry that is
// neither meta nor a tool result.
func (e Entry) StartsTurn() bool {
	return e.Type == "user" && !e.IsMeta && !slices.ContainsFunc(e.Blocks, func(b Block) bool { return b.Type == "tool_result" })
}

// FromUser is true when a person typed the entry: no task notification
// or other session sent it.
func (e Entry) FromUser() bool {
	return e.Origin.Kind == "" || e.Origin.Kind == "human"
}

// UserTurn is true for a prompt the user wrote: a turn start that no task
// notification, other session, or compaction summary sent.
func (e Entry) UserTurn() bool { return e.StartsTurn() && e.FromUser() && !e.CompactSummary }

// Typed is the text the user typed in e, a prompt or a message sent while
// Claude worked, and whether e is either.
func (e Entry) Typed() (string, bool) {
	if e.UserTurn() {
		return e.PromptText(), true
	}
	if a := e.Attachment; a.Type != "queued_command" || a.Origin.Kind != "human" {
		return "", false
	}
	return Block{Content: e.Attachment.Prompt}.ResultText(), true
}

// PromptText is the entry's text: its string content, or its text blocks joined.
func (e Entry) PromptText() string {
	if e.Text != "" {
		return e.Text
	}
	return joinText(e.Blocks)
}

// joinText is blocks' text blocks, joined by newlines.
func joinText(blocks []Block) string {
	var texts []string
	for _, b := range blocks {
		if b.Type == "text" {
			texts = append(texts, b.Text)
		}
	}
	return strings.Join(texts, "\n")
}

// ToolUses is the entry's tool_use blocks.
func (e Entry) ToolUses() []Block {
	var uses []Block
	for _, b := range e.Blocks {
		if b.Type == "tool_use" {
			uses = append(uses, b)
		}
	}
	return uses
}

// Each calls fn for every entry in the transcript at path, in order;
// unparseable lines are skipped.
func Each(path string, fn func(Entry)) error {
	return EachMatching(path, func([]byte) bool { return true }, fn)
}

// EachMatching is Each over only the lines keep accepts: a byte test that
// spares parsing the rest, which in a long session is most of it.
func EachMatching(path string, keep func(line []byte) bool, fn func(Entry)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return eachLine(f, keep, fn)
}

// EachIn is Each over data, a transcript already read.
func EachIn(data []byte, fn func(Entry)) error {
	return eachLine(bytes.NewReader(data), func([]byte) bool { return true }, fn)
}

// eachLine is EachMatching over r.
func eachLine(r io.Reader, keep func(line []byte) bool, fn func(Entry)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for n := 1; scanner.Scan(); n++ {
		if !keep(scanner.Bytes()) {
			continue
		}
		if e, ok := parse(scanner.Bytes()); ok {
			e.Line = n
			fn(e)
		}
	}
	return scanner.Err()
}

// AgentStart is what a subagent's own transcript says it started with.
type AgentStart struct {
	// Tools are the tools Claude Code offered the agent, from the
	// api-request-shape record written before its first request; nil when
	// the record is missing.
	Tools []string
	// Fork is true for a fork, which starts from its parent's context and
	// tools (a fork-context-ref record) and writes no shape record.
	Fork bool
}

// ReadAgentStart reads the records Claude Code writes before a subagent's
// first tool call. Neither record is documented; a transcript without
// them gives a zero AgentStart.
func ReadAgentStart(path string) (AgentStart, error) {
	var start AgentStart
	f, err := os.Open(path)
	if err != nil {
		return start, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for scanner.Scan() {
		var line struct {
			Type  string          `json:"type"`
			Shape json.RawMessage `json:"shape"`
		}
		if json.Unmarshal(scanner.Bytes(), &line) != nil {
			continue
		}
		switch line.Type {
		case "fork-context-ref":
			start.Fork = true
			return start, nil
		case "api-request-shape":
			// The shape is an object, or an object encoded as a string.
			var encoded string
			if json.Unmarshal(line.Shape, &encoded) == nil {
				line.Shape = json.RawMessage(encoded)
			}
			var shape struct {
				Tools []struct {
					Name string `json:"name"`
				} `json:"tools"`
			}
			if json.Unmarshal(line.Shape, &shape) != nil {
				continue
			}
			start.Tools = []string{}
			for _, t := range shape.Tools {
				start.Tools = append(start.Tools, t.Name)
			}
			return start, nil
		}
	}
	return start, scanner.Err()
}

// EachFrom is Each from byte offset off, the lines numbered on from line,
// with fn given each entry and the offset just past its line. It returns
// where it stopped, past the last complete line: a line still being
// written is left for the next read.
func EachFrom(path string, off int64, line int, fn func(Entry, int64)) (int64, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return off, line, err
	}
	defer f.Close()
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		return off, line, err
	}
	r := bufio.NewReaderSize(f, 1024*1024)
	for {
		raw, err := r.ReadBytes('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				return off, line, nil
			}
			return off, line, err
		}
		off, line = off+int64(len(raw)), line+1
		if e, ok := parse(raw); ok {
			e.Line = line
			fn(e, off)
		}
	}
}

// Load is every parseable entry of the transcript at path, in order: one
// read for a hook that asks it several questions.
func Load(path string) ([]Entry, error) {
	var entries []Entry
	err := Each(path, func(e Entry) { entries = append(entries, e) })
	return entries, err
}

// Edits is the file each write tool call in entries targets, in order.
func Edits(entries []Entry) []string {
	var paths []string
	for _, e := range entries {
		if e.Type != "assistant" {
			continue
		}
		for _, b := range e.ToolUses() {
			if slices.Contains(EditTools, b.Name) {
				paths = append(paths, b.Path())
			}
		}
	}
	return paths
}

// tailWindow is how much of a transcript's end Tail reads at most.
const tailWindow = 4 << 20

// Tail is the parsed entries among the last n lines of the transcript,
// reading back from its end, never past tailWindow. Line stays 0: the start
// isn't read.
func Tail(path string, n int) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	lines, err := lastLines(f, info.Size(), n)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, line := range lines {
		if e, ok := parse(line); ok {
			entries = append(entries, e)
		}
	}
	return entries, nil
}

// lastLines is the last n lines of r's size bytes, from its last tailWindow
// at most, whose first line may be cut. Each read back is as long as all
// those before it, so a long tail is copied few times.
func lastLines(r io.ReaderAt, size int64, n int) ([][]byte, error) {
	start := max(0, size-tailWindow)
	var data []byte
	// One newline more than n, since the bytes before the first may be a part line.
	for at := size; at > start && bytes.Count(data, []byte("\n")) <= n; {
		from := max(start, at-max(64<<10, int64(len(data))))
		chunk := make([]byte, at-from, size-from)
		if _, err := r.ReadAt(chunk, from); err != nil {
			return nil, err
		}
		data, at = append(chunk, data...), from
	}
	if len(data) == 0 {
		return nil, nil
	}
	lines := bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
	return lines[max(0, len(lines)-n):], nil
}

func parse(line []byte) (Entry, bool) {
	var e Entry
	if json.Unmarshal(line, &e) != nil {
		return e, false
	}
	// Only the conversation's own turns carry its blocks: an
	// api-request-blob echoes earlier ones, which would count twice.
	if e.Type != "user" && e.Type != "assistant" {
		e.Message.Content = nil
	}
	// The first byte says string or not, so a non-string isn't decoded twice.
	if isString(e.Message.Content) {
		_ = json.Unmarshal(e.Message.Content, &e.Text)
	} else {
		_ = json.Unmarshal(e.Message.Content, &e.Blocks)
	}
	if isString(e.Content) {
		_ = json.Unmarshal(e.Content, &e.Notice)
	} else {
		_ = json.Unmarshal(e.Attachment.Prompt, &e.Notice)
	}
	return e, true
}

func isString(raw json.RawMessage) bool {
	raw = bytes.TrimLeft(raw, " \t\r\n")
	return len(raw) > 0 && raw[0] == '"'
}
