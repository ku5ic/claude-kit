package sessions

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

var now = time.Date(2026, 12, 24, 12, 0, 0, 0, time.Local)

// at is the timestamp of a record n hours before now.
func at(n int) string { return now.Add(-time.Duration(n) * time.Hour).UTC().Format(time.RFC3339) }

// shown is how a row prints that time.
func shown(n int) string { return now.Add(-time.Duration(n) * time.Hour).Format("2006-01-02 15:04") }

func record(kind string, hours int, cwd, content string) string {
	return fmt.Sprintf(`{"type":%q,"timestamp":%q,"cwd":%q,"message":{"content":%s}}`, kind, at(hours), cwd, content)
}

// search runs kit sessions for the project root, with the config dir claude.
func search(claude, root string, args ...string) (code int, stdout, stderr string) {
	var out, errs strings.Builder
	code = Run(claude, root, now, args, &out, &errs)
	return code, out.String(), errs.String()
}

const root = "/w/my.app"

// home is a config dir whose folder for root holds the session s, with lines.
func home(t *testing.T, lines ...string) (claude, session string) {
	t.Helper()
	claude = t.TempDir()
	testutil.Put(t, claude, "projects/-w-my-app/s.jsonl", strings.Join(lines, "\n")+"\n")
	return claude, filepath.Join(claude, "projects/-w-my-app/s.jsonl")
}

func TestRunFindsAMatchInEachKindOfRecord(t *testing.T) {
	t.Parallel()
	claude, session := home(t,
		record("user", 9, root, `"find the needle"`),
		record("assistant", 8, root, `[{"type":"thinking","thinking":"needle"},{"type":"text","text":"a needle\n  here"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"rg \"needle\" x","description":"d"}}]`),
		record("user", 7, root, `[{"type":"tool_result","tool_use_id":"t1","content":"x:1:needle"}]`),
		record("assistant", 6, root, `[{"type":"tool_use","id":"t2","name":"Read","input":{"file_path":"/w/needle.go"}}]`),
		record("user", 5, root, `[{"type":"tool_result","tool_use_id":"t2","content":[{"type":"text","text":"needle text"}]}]`),
		`{"type":"user","isMeta":true,"timestamp":"`+at(4)+`","cwd":"/w/my.app","message":{"content":"needle hook"}}`,
		`{"type":"attachment","timestamp":"`+at(3)+`","cwd":"/w/my.app","attachment":{"type":"queued_command","prompt":"queued needle"}}`,
		`{"type":"api-request-blob","timestamp":"`+at(2)+`","cwd":"/w/my.app","message":{"content":"needle echo"}}`,
		record("user", 1, root, `"nothing"`),
	)
	row := func(line, hours int, rest string) string {
		return fmt.Sprintf("  %d  %s  %s\n", line, shown(hours), rest)
	}
	calls := row(4, 6, "call Read: /w/needle.go") + row(3, 7, "result Bash: x:1:needle") + row(2, 8, `call Bash: rg "needle" x d`)
	for name, tt := range map[string]struct {
		args []string
		want string
	}{
		"every kind, newest first": {[]string{"needle"}, session + "\n" + row(7, 3, "queued: queued needle") + row(6, 4, "note: needle hook") + row(5, 5, "result Read: needle text") +
			calls + row(2, 8, "reply: a needle here") + row(1, 9, "prompt: find the needle") + "8 matches in 1 session\n"},
		"a quote in the text":   {[]string{`rg "needle`}, session + "\n" + row(2, 8, `call Bash: rg "needle" x d`) + "1 match in 1 session\n"},
		"a regexp in any case":  {[]string{`(?i)THE\s+Needle$`}, session + "\n" + row(1, 9, "prompt: find the needle") + "1 match in 1 session\n"},
		"one tool's":            {[]string{"--tool", "Bash", "needle"}, session + "\n" + row(3, 7, "result Bash: x:1:needle") + row(2, 8, `call Bash: rg "needle" x d`) + "2 matches in 1 session\n"},
		"a tool nothing called": {[]string{"needle", "--tool", "Edit"}, "no match in 1 session\n"},
		"no match":              {[]string{"haystack"}, "no match in 1 session\n"},
		"a pattern like a flag": {[]string{"--", "--needle"}, "no match in 1 session\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if code, stdout, stderr := search(claude, root, tt.args...); code != 0 || stdout != tt.want || stderr != "" {
				t.Errorf("exit %d, stderr %q, got\n%s\nwant\n%s", code, stderr, stdout, tt.want)
			}
		})
	}
}

func TestRunLeavesOutWhatIsOlderThanSince(t *testing.T) {
	t.Parallel()
	claude, session := home(t, record("user", 49, root, `"needle old"`), record("user", 2, root, `"needle new"`))
	want := fmt.Sprintf("%s\n  2  %s  prompt: needle new\n1 match in 1 session\n", session, shown(2))
	if _, stdout, _ := search(claude, root, "needle", "--since", "2"); stdout != want {
		t.Errorf("got\n%s\nwant\n%s", stdout, want)
	}
}

// Another project's transcript can hold anything, so it never prints unasked,
// not even where Claude Code gives both projects one folder.
func TestRunKeepsToTheProject(t *testing.T) {
	t.Parallel()
	claude, _ := home(t, record("user", 1, root, `"needle mine"`))
	for file, cwd := range map[string]string{
		"-w-my-app/same-folder.jsonl": "/w/my/app", "-w-my-app-two/s.jsonl": "/w/my.app-two", "-w-other/s.jsonl": "/w/other",
		"-w-my-app-web/s.jsonl": "/w/my.app/web", "-w-my-app--claude-scratch-x/s.jsonl": "/w/my.app/.claude/scratch/x",
	} {
		testutil.Put(t, claude, "projects/"+file, record("user", 2, cwd, `"needle in `+cwd+`"`)+"\n")
	}
	testutil.Put(t, claude, "projects/-w-my-app/nowhere.jsonl", `{"type":"user","timestamp":"`+at(1)+`","message":{"content":"needle nowhere"}}`+"\n")

	_, stdout, _ := search(claude, root, "needle")
	if !strings.Contains(stdout, "needle mine") || !strings.Contains(stdout, "needle in /w/my.app/web") || !strings.Contains(stdout, "2 matches in 2 sessions") {
		t.Errorf("without --all:\n%s", stdout)
	}
	if _, stdout, _ := search(claude, root, "--all", "needle"); !strings.Contains(stdout, "7 matches in 7 sessions") {
		t.Errorf("with --all:\n%s", stdout)
	}
}

func TestRunNamesTheAgentWhoseTranscriptMatched(t *testing.T) {
	t.Parallel()
	claude, session := home(t, record("user", 3, root, `"start"`))
	dir := strings.TrimSuffix(session, ".jsonl") + "/subagents/"
	put := func(name, text string) {
		t.Helper()
		testutil.Write(t, dir+name, text)
	}
	put("agent-1.jsonl", record("assistant", 2, "/elsewhere", `[{"type":"text","text":"needle"}]`)+"\n")
	put("agent-1.meta.json", `{"agentType":"kit:auditor"}`)
	put("workflows/wf_1/agent-2.jsonl", record("assistant", 1, root, `[{"type":"text","text":"needle"}]`)+"\n")
	want := fmt.Sprintf("%sworkflows/wf_1/agent-2.jsonl (agent)\n  1  %s  reply: needle\n%sagent-1.jsonl (kit:auditor)\n  1  %s  reply: needle\n2 matches in 1 session\n", dir, shown(1), dir, shown(2))
	if _, stdout, _ := search(claude, root, "needle"); stdout != want {
		t.Errorf("got\n%s\nwant\n%s", stdout, want)
	}
}

// The newest match puts its file first, with the file's older ones below it.
func TestRunGroupsTheRowsByFile(t *testing.T) {
	t.Parallel()
	claude, session := home(t, record("user", 5, root, `"needle 1"`), record("user", 1, root, `"needle 2"`))
	other := filepath.Join(filepath.Dir(session), "other.jsonl")
	testutil.Write(t, other, record("user", 3, root, `"needle 3"`)+"\n")
	want := fmt.Sprintf("%s\n  2  %s  prompt: needle 2\n  1  %s  prompt: needle 1\n%s\n  1  %s  prompt: needle 3\n3 matches in 2 sessions\n", session, shown(1), shown(5), other, shown(3))
	if _, stdout, _ := search(claude, root, "needle"); stdout != want {
		t.Errorf("got\n%s\nwant\n%s", stdout, want)
	}
}

// A search is a Bash call too, whose text and output hold the pattern.
func TestRunLeavesOutEarlierSearches(t *testing.T) {
	t.Parallel()
	claude, _ := home(t,
		record("assistant", 2, root, `[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"bin/kit sessions needle | head"}}]`),
		record("user", 1, root, `[{"type":"tool_result","tool_use_id":"t1","content":"needle"}]`),
		// Typed after a !, a command and its output are prompts.
		record("user", 1, root, `"<bash-input>./bin/kit sessions needle</bash-input>"`),
		record("user", 1, root, `"<bash-stdout>s.jsonl\n  1  2026-12-24 10:00  prompt: needle\n1 match in 1 session</bash-stdout><bash-stderr></bash-stderr>"`),
		record("user", 1, root, `"<bash-stdout>another command's needle</bash-stdout><bash-stderr></bash-stderr>"`))
	if _, stdout, _ := search(claude, root, "needle"); !strings.Contains(stdout, "another command's needle") || !strings.HasSuffix(stdout, "\n1 match in 1 session\n") {
		t.Errorf("got %q", stdout)
	}
}

func TestRunReadsLongAndBrokenLines(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("x ", 1<<20)
	claude, session := home(t,
		record("user", 3, root, `"`+long+"needle "+long+`"`),
		`{"type":"user","timestamp":"`+at(2)+`","message":{"content":"needle, half wri`)
	testutil.LinkToPipe(t, filepath.Join(filepath.Dir(session), "pipe.jsonl"))
	_, stdout, _ := search(claude, root, "needle")
	if !strings.HasPrefix(stdout, session+"\n  1  ") || !strings.Contains(stdout, "...x x") || !strings.Contains(stdout, "needle x x") || len(stdout) > 400 || !strings.HasSuffix(stdout, "\n1 match in 1 session\n") {
		t.Errorf("%d bytes: %.500s", len(stdout), stdout)
	}
}

// A command's colors, a title it set, or text turned right to left would act
// on the terminal the rows print to.
func TestRunPrintsNoControlCharacter(t *testing.T) {
	t.Parallel()
	claude, session := home(t,
		record("assistant", 2, root, `[{"type":"tool_use","id":"t1","name":"Ba\u001b[2Jsh","input":{"command":"a needle\u0007"}}]`),
		record("user", 1, root, `"\u001b]0;title\u0007\u001b[31mneedle\u009b0m \u202eback\u200b\u007f"`))
	dir := strings.TrimSuffix(session, ".jsonl") + "/subagents/"
	testutil.Write(t, dir+"agent-1.jsonl", record("user", 3, root, `"needle"`)+"\n")
	testutil.Write(t, dir+"agent-1.meta.json", `{"agentType":"kit:\u001b[31mred"}`)
	want := fmt.Sprintf("%s\n  2  %s  prompt: ]0;title[31mneedle0m back\n  1  %s  call Ba[2Jsh: a needle\n%sagent-1.jsonl (kit:[31mred)\n  1  %s  prompt: needle\n3 matches in 1 session\n", session, shown(1), shown(2), dir, shown(3))
	if _, stdout, _ := search(claude, root, "needle"); stdout != want {
		t.Errorf("got\n%q\nwant\n%q", stdout, want)
	}
}

func TestRunCapsTheRows(t *testing.T) {
	t.Parallel()
	lines := make([]string, 30)
	for i := range lines {
		lines[i] = record("user", 30-i, root, fmt.Sprintf(`"needle %d"`, i+1))
	}
	claude, _ := home(t, lines...)
	_, stdout, _ := search(claude, root, "needle")
	if n := strings.Count(stdout, "prompt: "); n != maxRows || !strings.Contains(stdout, "prompt: needle 30\n") || !strings.HasSuffix(stdout, "... 10 more\n30 matches in 1 session\n") {
		t.Errorf("%d rows:\n%s", n, stdout)
	}
}

func TestRunRefusesWhatItCannotSearch(t *testing.T) {
	t.Parallel()
	claude, _ := home(t, record("user", 1, root, `"needle"`))
	for name, tt := range map[string]struct {
		root string
		args []string
		code int
		want string
	}{
		"an invalid regexp": {root, []string{"needle("}, 2, "missing closing )"},
		"no pattern":        {root, nil, 2, "usage: kit sessions"},
		"an empty pattern":  {root, []string{""}, 2, "usage: kit sessions"},
		"two patterns":      {root, []string{"a", "b"}, 2, "usage: kit sessions"},
		"an unknown flag":   {root, []string{"needle", "--al"}, 2, "usage: kit sessions"},
		"days not a number": {root, []string{"needle", "--since", "soon"}, 2, "--since"},
		"no days":           {root, []string{"needle", "--since"}, 2, "usage: kit sessions"},
		"no sessions":       {"/w/none", []string{"needle"}, 1, "no sessions for /w/none"},
	} {
		if code, stdout, stderr := search(claude, tt.root, tt.args...); code != tt.code || stdout != "" || !strings.Contains(stderr, tt.want) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, stdout, stderr)
		}
	}
	if code, _, stderr := search(filepath.Join(claude, "gone"), root, "needle", "--all"); code != 1 || !strings.Contains(stderr, "no sessions") {
		t.Errorf("no config dir: exit %d, stderr %q", code, stderr)
	}
}

// Claude Code cuts a long folder name and ends it in a hash.
func TestRunFindsAProjectWithALongPath(t *testing.T) {
	t.Parallel()
	long := "/w/" + strings.Repeat("deep/", 60) + "app"
	claude := t.TempDir()
	testutil.Put(t, claude, "projects/"+folderName(long)[:200]+"-1a2b3c/s.jsonl", record("user", 1, long, `"needle"`)+"\n")
	if _, stdout, stderr := search(claude, long, "needle"); !strings.Contains(stdout, "1 match in 1 session") {
		t.Errorf("stdout %q, stderr %q", stdout, stderr)
	}
}

func TestLiteralIsInEveryMatch(t *testing.T) {
	t.Parallel()
	for pattern, want := range map[string]string{
		"needle": "needle", `a|b`: "", `(?i)needle`: "", `foo.*barbaz`: "barbaz", `(needle)+x?`: "needle", `say "needles"`: "needles",
		`a\\bcd`: "bcd", `n{2,3}`: "n", `n*`: "", `x\.go:\d+`: "x.go:", "caf\u00e9 au lait": " au lait", `(?m)^ab$`: "ab",
	} {
		if got := literalOf(pattern); got != want {
			t.Errorf("%s: %q, want %q", pattern, got, want)
		}
	}
}

func TestMain(m *testing.M) {
	time.Local = time.FixedZone("test", 3600)
	now = now.In(time.Local)
	os.Exit(m.Run())
}
