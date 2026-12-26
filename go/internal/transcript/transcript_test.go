package transcript

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStartsTurn(t *testing.T) {
	path := write(t,
		`{"type":"user","message":{"content":"a prompt"}}`,
		`{"type":"user","isMeta":true,"message":{"content":"meta"}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"ok"}]}}`,
		`{"type":"user","message":{"content":[{"type":"image"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"hi"}]}}`,
		`not json`,
	)
	var got []bool
	if err := Each(path, func(e Entry) { got = append(got, e.StartsTurn()) }); err != nil {
		t.Fatal(err)
	}
	// The image-only prompt starts a turn; the unparseable line is skipped.
	if want := []bool{true, false, false, true, false}; !slices.Equal(got, want) {
		t.Errorf("StartsTurn = %v, want %v", got, want)
	}
}

func TestEachReadsAnOversizedLineAndNumbersLines(t *testing.T) {
	big := strings.Repeat("x", 100*1024)
	path := write(t,
		`{"type":"user","message":{"content":"`+big+`"}}`,
		`bad`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Write","input":{"file_path":"/a.go"}},{"type":"tool_use","name":"NotebookEdit","input":{"notebook_path":"/b.ipynb"}}]}}`,
	)
	var lines []int
	var paths []string
	err := Each(path, func(e Entry) {
		lines = append(lines, e.Line)
		for _, b := range e.ToolUses() {
			paths = append(paths, b.Path())
		}
	})
	if err != nil || !slices.Equal(lines, []int{1, 3}) || !slices.Equal(paths, []string{"/a.go", "/b.ipynb"}) {
		t.Errorf("err=%v lines=%v paths=%v", err, lines, paths)
	}
}

func TestEachMatchingParsesOnlyKeptLinesAndNumbersEveryLine(t *testing.T) {
	path := write(t,
		`{"type":"user","message":{"content":"first"}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Edit","input":{"file_path":"/a.go"}}]}}`,
		`{"type":"user","message":{"content":"last"}}`,
	)
	var lines []int
	err := EachMatching(path, func(line []byte) bool { return strings.Contains(string(line), `"tool_use"`) }, func(e Entry) {
		lines = append(lines, e.Line)
	})
	if err != nil || !slices.Equal(lines, []int{2}) {
		t.Errorf("err=%v lines=%v, want only line 2", err, lines)
	}
}

// counted counts the bytes read through it.
type counted struct {
	io.ReaderAt
	n int
}

func (c *counted) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.ReaderAt.ReadAt(p, off)
	c.n += n
	return n, err
}

// The status line reads the last few lines of a long transcript each time it
// draws.
func TestTailReadsOnlyWhatItsLinesNeed(t *testing.T) {
	var b strings.Builder
	for i := range 40000 {
		fmt.Fprintf(&b, `{"type":"user","uuid":"%d","message":{"content":"%s"}}`+"\n", i, strings.Repeat("x", 80))
	}
	text := b.String()
	r := &counted{ReaderAt: strings.NewReader(text)}
	lines, err := lastLines(r, int64(len(text)), 60)
	if err != nil || len(lines) != 60 {
		t.Fatalf("%d lines, %v", len(lines), err)
	}
	if want := strings.Split(strings.TrimSuffix(text, "\n"), "\n")[40000-60:]; string(bytes.Join(lines, []byte("\n"))) != strings.Join(want, "\n") {
		t.Errorf("first line %.40q, want %.40q", lines[0], want[0])
	}
	if r.n > 128<<10 {
		t.Errorf("read %d bytes of %d", r.n, len(text))
	}
}

func TestLastLines(t *testing.T) {
	long := strings.Repeat("y", 100<<10) // longer than the first read
	for name, c := range map[string]struct {
		text string
		n    int
		want []string
	}{
		"an empty file":                  {"", 5, nil},
		"fewer lines than asked for":     {"a\nb\n", 5, []string{"a", "b"}},
		"a last line with no newline":    {"a\nb\nc", 2, []string{"b", "c"}},
		"a blank line counts":            {"a\n\nb\n", 2, []string{"", "b"}},
		"a line longer than one read":    {"a\n" + long + "\nb\n", 2, []string{long, "b"}},
		"every line":                     {"a\n" + long + "\nb\n", math.MaxInt, []string{"a", long, "b"}},
		"a line cut off by the window":   {strings.Repeat("z", tailWindow) + "\nb\n", math.MaxInt, []string{strings.Repeat("z", tailWindow-3), "b"}},
		"a window that starts at a line": {"a\n" + strings.Repeat("z", tailWindow-1) + "\n", 5, []string{strings.Repeat("z", tailWindow-1)}},
	} {
		lines, err := lastLines(strings.NewReader(c.text), int64(len(c.text)), c.n)
		got := make([]string, len(lines))
		for i, l := range lines {
			got[i] = string(l)
		}
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %d lines, %v", name, len(got), err)
		}
	}
}

func TestPromptTextAndTail(t *testing.T) {
	path := write(t,
		`{"type":"user","message":{"content":"first"}}`,
		`{"type":"user","message":{"content":[{"type":"text","text":"a"},{"type":"image"},{"type":"text","text":"b"}]}}`,
	)
	entries, err := Tail(path, 1)
	if err != nil || len(entries) != 1 || entries[0].PromptText() != "a\nb" {
		t.Errorf("err=%v entries=%+v", err, entries)
	}
	if _, err := Tail(filepath.Join(t.TempDir(), "missing"), 1); err == nil {
		t.Error("missing file: no error")
	}
}

func TestEdits(t *testing.T) {
	path := write(t,
		`{"type":"user","message":{"content":"first"}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Edit","input":{"file_path":"/old.go"}}]}}`,
		`{"type":"user","message":{"content":"second"}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Write","input":{"file_path":"/a.go"}},{"type":"tool_use","name":"Read","input":{"file_path":"/r.go"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"ok"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"NotebookEdit","input":{"notebook_path":"/b.ipynb"}}]}}`,
	)
	entries, err := Load(path)
	if err != nil || len(entries) != 6 {
		t.Fatalf("Load: %d entries, %v", len(entries), err)
	}
	if got := Edits(entries); !slices.Equal(got, []string{"/old.go", "/a.go", "/b.ipynb"}) {
		t.Errorf("all edits = %q", got)
	}
}

func TestReadAgentStart(t *testing.T) {
	t.Parallel()
	const prompt = `{"type":"user","message":{"role":"user","content":"Go."}}`
	for name, tc := range map[string]struct {
		lines []string
		want  AgentStart
	}{
		"a shape object":          {[]string{prompt, `{"type":"api-request-shape","shape":{"tools":[{"name":"WebFetch"},{"name":"Read"}]}}`}, AgentStart{Tools: []string{"WebFetch", "Read"}}},
		"a shape encoded as text": {[]string{`{"type":"api-request-shape","shape":"{\"tools\":[{\"name\":\"WebFetch\"}]}"}`}, AgentStart{Tools: []string{"WebFetch"}}},
		"a shape with no tools":   {[]string{`{"type":"api-request-shape","shape":{"system":[]}}`}, AgentStart{Tools: []string{}}},
		"a fork":                  {[]string{`{"type":"fork-context-ref"}`, prompt}, AgentStart{Fork: true}},
		"neither record":          {[]string{prompt}, AgentStart{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := ReadAgentStart(write(t, tc.lines...))
			if err != nil || got.Fork != tc.want.Fork || !slices.Equal(got.Tools, tc.want.Tools) || (got.Tools == nil) != (tc.want.Tools == nil) {
				t.Errorf("ReadAgentStart = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

// EachFrom reads on from an offset, numbering lines on, and leaves a line
// still being written for the next read.
func TestEachFromResumesAndLeavesAPartialLine(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "t.jsonl")
	one := `{"type":"user","message":{"content":"one"}}` + "\n"
	two := `{"type":"user","message":{"content":"two"}}`
	if err := os.WriteFile(path, []byte(one+two), 0o600); err != nil {
		t.Fatal(err)
	}
	var got []string
	collect := func(e Entry, _ int64) { got = append(got, fmt.Sprintf("%d:%s", e.Line, e.Text)) }
	off, line, err := EachFrom(path, 0, 0, collect)
	if err != nil || off != int64(len(one)) || line != 1 {
		t.Fatalf("first read: offset %d, line %d, err %v", off, line, err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("\n")
	_ = f.Close()
	if _, line, _ = EachFrom(path, off, line, collect); line != 2 || strings.Join(got, ",") != "1:one,2:two" {
		t.Errorf("entries %q, last line %d", got, line)
	}
}
