package sessions

import (
	"bufio"
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ku5ic/claude-kit/go/internal/transcript"
)

// recordKinds are what the line of a record worth searching holds. The rest,
// such as an api-request-blob, repeat these or describe the session.
var recordKinds = [][]byte{[]byte(`"type":"user"`), []byte(`"type":"assistant"`), []byte(`"type":"queued_command"`)}

// match is one block of a record that matched.
type match struct {
	path  string
	line  int
	block int
	at    time.Time
	kind  string // prompt, note, queued, reply, call <tool>, or result <tool>
	call  string // the id of the call a result answers
	text  string // cut to what's around the match
}

// searchFile is each match in the transcript at path.
func searchFile(path string, q query) ([]match, error) {
	var out []match
	err := transcript.EachMatching(path, q.holds, func(e transcript.Entry) {
		at, _ := time.Parse(time.RFC3339, e.Timestamp)
		if at.Before(q.since) {
			return
		}
		for i, m := range partsOf(e) {
			if q.tool != "" && m.call == "" && m.kind != "call "+q.tool {
				continue
			}
			if loc := q.pattern.FindStringIndex(m.text); loc != nil {
				m.path, m.line, m.block, m.at, m.text = path, e.Line, i, at, cut(m.text, loc[0])
				out = append(out, m)
			}
		}
	})
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return nameCalls(path, out, q.tool)
}

// ownSearch is a command that ran kit sessions, whose text and output hold the
// pattern whatever the past sessions held. typedSearch is a prompt holding one
// the user typed after a !, or its output, told by report's last line.
var (
	ownSearch   = regexp.MustCompile(`\bkit sessions\b`)
	typedSearch = regexp.MustCompile(`(?s)^<bash-input>.*\bkit sessions\b|^<bash-stdout>.*\n\d+ match(es)? in \d+ sessions?\s*</bash-stdout>`)
)

// partsOf is each block of e as a match of everything, its text whole.
func partsOf(e transcript.Entry) []match {
	switch {
	case e.Attachment.Type == "queued_command":
		return []match{{kind: "queued", text: e.Notice}}
	case e.Type == "assistant":
		var parts []match
		for _, b := range e.Blocks {
			switch {
			case b.Type == "text":
				parts = append(parts, match{kind: "reply", text: b.Text})
			case b.Type == "tool_use" && !ownSearch.MatchString(b.Input.Command):
				parts = append(parts, match{kind: "call " + b.Name, text: inputText(b.RawInput)})
			}
		}
		return parts
	case e.Type != "user":
		return nil
	}
	var parts []match
	for _, b := range e.Blocks {
		if b.Type == "tool_result" {
			parts = append(parts, match{kind: "result", call: b.ToolUseID, text: b.ResultText()})
		}
	}
	if text := e.PromptText(); text != "" && !typedSearch.MatchString(text) {
		kind := "note"
		if e.UserTurn() {
			kind = "prompt"
		}
		parts = append(parts, match{kind: kind, text: text})
	}
	return parts
}

// inputText is each string in a tool call's input, by key.
func inputText(raw json.RawMessage) string {
	var input any
	_ = json.Unmarshal(raw, &input)
	var texts []string
	var walk func(any)
	walk = func(value any) {
		switch v := value.(type) {
		case string:
			texts = append(texts, v)
		case []any:
			for _, item := range v {
				walk(item)
			}
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				walk(v[key])
			}
		}
	}
	walk(input)
	return strings.Join(texts, "\n")
}

// nameCalls adds to each result in matches the tool whose call it answers, from
// that call's own record, and drops an earlier search's result, or one of
// another tool than tool.
func nameCalls(path string, matches []match, tool string) ([]match, error) {
	asked := map[string]bool{}
	for _, m := range matches {
		asked[m.call] = m.call != ""
	}
	if !slices.ContainsFunc(matches, func(m match) bool { return m.call != "" }) {
		return matches, nil
	}
	tools, searches := map[string]string{}, map[string]bool{} // by the call's id
	err := transcript.EachMatching(path, func(line []byte) bool { return bytes.Contains(line, []byte(`"tool_use"`)) }, func(e transcript.Entry) {
		for _, b := range e.ToolUses() {
			if asked[b.ID] {
				tools[b.ID], searches[b.ID] = b.Name, ownSearch.MatchString(b.Input.Command)
			}
		}
	})
	var kept []match
	for _, m := range matches {
		if m.call != "" {
			if searches[m.call] || tool != "" && tools[m.call] != tool {
				continue
			}
			m.kind = strings.TrimSpace("result " + tools[m.call])
		}
		kept = append(kept, m)
	}
	return kept, err
}

// agentName is the type of the subagent whose transcript path is, "agent" when
// nothing says it, and "" for a session's own.
func agentName(path string) string {
	if !strings.Contains(filepath.ToSlash(path), "/subagents/") {
		return ""
	}
	var meta struct{ AgentType string }
	data, _ := os.ReadFile(strings.TrimSuffix(path, ".jsonl") + ".meta.json")
	if json.Unmarshal(data, &meta) != nil || meta.AgentType == "" {
		return "agent"
	}
	return meta.AgentType
}

// startedIn is the directory the first record of path to name one names, ""
// when none does.
func startedIn(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 64<<10)
	for {
		line, err := r.ReadBytes('\n')
		var record struct{ Cwd string }
		if bytes.Contains(line, []byte(`"cwd"`)) && json.Unmarshal(line, &record) == nil && record.Cwd != "" {
			return record.Cwd
		}
		if err != nil {
			return ""
		}
	}
}

// The characters a row shows before a match, and in all.
const (
	before = 40
	width  = 160
)

// cut is the line of text a row shows: the characters around the match at
// byte at, each run of space made one.
func cut(text string, at int) string {
	from := at
	for n := 0; n < before && from > 0; n++ {
		_, size := utf8.DecodeLastRuneInString(text[:from])
		from -= size
	}
	to := from
	for n := 0; n < width && to < len(text); n++ {
		_, size := utf8.DecodeRuneInString(text[to:])
		to += size
	}
	short := strings.Join(strings.Fields(text[from:to]), " ")
	if from > 0 {
		short = "..." + short
	}
	if to < len(text) {
		short += "..."
	}
	return short
}

// literalOf is the longest text each match of pattern holds that JSON writes
// as it is, "" when there's none to be sure of. A line without it needs no
// parsing, which is most of a search's time.
func literalOf(pattern string) string {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return ""
	}
	return literalIn(re)
}

func literalIn(re *syntax.Regexp) string {
	switch re.Op {
	case syntax.OpLiteral:
		if re.Flags&syntax.FoldCase != 0 {
			return ""
		}
		plain := func(r rune) bool { return r >= ' ' && r < 0x7f && !strings.ContainsRune(`"\<>&`, r) }
		return longest(strings.FieldsFunc(string(re.Rune), func(r rune) bool { return !plain(r) }))
	case syntax.OpCapture, syntax.OpPlus:
		return literalIn(re.Sub[0])
	case syntax.OpRepeat:
		if re.Min > 0 {
			return literalIn(re.Sub[0])
		}
	case syntax.OpConcat:
		parts := make([]string, len(re.Sub))
		for i, sub := range re.Sub {
			parts[i] = literalIn(sub)
		}
		return longest(parts)
	}
	return ""
}

// longest is the first longest of texts.
func longest(texts []string) string {
	best := ""
	for _, t := range texts {
		if len(t) > len(best) {
			best = t
		}
	}
	return best
}
