package draft

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// place is a project with a plans folder, and the kit's paths beside it.
type place struct {
	paths config.Paths
	root  string
	cfg   *config.Config
}

func newPlace(t *testing.T) place {
	t.Helper()
	home := testutil.Physical(t, t.TempDir())
	root := filepath.Join(home, "repo")
	testutil.Put(t, root, "src/a.go", "package a\n")
	testutil.Put(t, root, ".claude/settings.json", `{"plansDirectory": ".claude/plans"}`)
	testutil.Git(t, root, "init", "-q")
	cfg := testutil.KitConfig(t)
	cfg.SizeBudgets = config.SizeBudgets{Plan: 3000, Report: 1200, Scratch: 2000, Post: 300} // the kit ships none
	return place{config.Paths{ClaudeDir: filepath.Join(home, ".claude")}, root, cfg}
}

func (p place) run(stdin string, args ...string) (code int, stdout, stderr string) {
	var out, errs strings.Builder
	code = Run(p.paths, p.cfg, p.root, filepath.Dir(p.root), args, strings.NewReader(stdin), &out, &errs)
	return code, out.String(), errs.String()
}

// sent is why a real call of tool is sent back by checks, "" when it goes
// through.
func (p place) sent(t *testing.T, tool string, input map[string]any, checks ...hook.NamedCheck) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"session_id": "real", "agent_id": "a1", "agent_type": "kit:auditor", "cwd": p.root,
		"hook_event_name": "PreToolUse", "tool_name": tool, "tool_input": input})
	if err != nil {
		t.Fatal(err)
	}
	var reasons []string
	for _, step := range checks {
		h := &hook.Hook{Name: step.Name, Payload: hook.ParsePayload(raw), Paths: p.paths, Stdout: io.Discard, Stderr: io.Discard, Home: filepath.Dir(p.root)}
		h.SetConfig(p.cfg)
		err := step.Check(h)
		if b, ok := errors.AsType[*hook.Blocked](err); ok {
			reasons = append(reasons, b.Reason)
		} else if err != nil {
			t.Fatal(err)
		}
		if decision, reason := h.Decision(); decision == "deny" {
			reasons = append(reasons, reason)
		}
	}
	return strings.Join(reasons, "\n\n")
}

// realCall sends text as each kind, the way Claude Code does.
var realCall = map[string]struct {
	file string // the draft's name, which a reason can hold
	send func(t *testing.T, p place, text string) string
}{
	config.KindPlan: {"plan-x.md", func(t *testing.T, p place, text string) string {
		t.Helper()
		path := filepath.Join(p.root, ".claude/plans/plan-x.md")
		write := p.sent(t, "Write", map[string]any{"file_path": path, "content": text}, slopCheck)
		exit := p.sent(t, "ExitPlanMode", map[string]any{"plan": text, "planFilePath": path}, sizeCheck, citeCheck, compressCheck)
		return strings.Trim(write+"\n\n"+exit, "\n")
	}},
	config.KindReport: {"report.md", func(t *testing.T, p place, text string) string {
		t.Helper()
		return p.sent(t, "SubagentHandback", map[string]any{"message": text}, handbackCheck, sizeCheck, citeCheck)
	}},
	config.KindScratch: {"debug-x.md", func(t *testing.T, p place, text string) string {
		t.Helper()
		return p.sent(t, "Write", map[string]any{"file_path": filepath.Join(p.root, ".claude/scratch/debug-x.md"), "content": text}, slopCheck, sizeCheck, compressCheck)
	}},
	config.KindPost: {"post.md", func(t *testing.T, p place, text string) string {
		t.Helper()
		return p.sent(t, postTool(p.cfg, "draft"), map[string]any{"text": text}, postCheck, sizeCheck, compressCheck)
	}},
}

// top is a short top, which a plan and a scratch report need: 11 words.
const top = "# Counts\n\n- **Result:** It works.\n- **Decide:** none\n- **Risks:** none\n- **Numbers:** 4 steps\n\n"

func TestDraftSaysWhatTheHooksWould(t *testing.T) {
	t.Parallel()
	const tell, cited = "The cache plays a crucial role in the gate's speed.\n", top + "The loader is at src/gone.go:9.\n"
	long := strings.Repeat("The gate reads one file for each step it runs.\n", 500)
	blocked := map[string]string{"a tell": top + tell, "too long": long, "all three": cited + tell + long}
	passed := map[string]string{
		"clean": top + "The gate reads src/a.go:1 once.\n", "empty": "", "blank": "\n\n",
		"an allowed tell": top + "<!-- unslop: allow a quoted line -->\n" + tell, "a tell in a fence": top + "```text\n" + tell + "```\n",
	}
	for _, kind := range config.Kinds {
		call := realCall[kind]
		check := func(name, text string, sentBack bool) {
			t.Run(kind+", "+name, func(t *testing.T) {
				t.Parallel()
				p := newPlace(t)
				want := call.send(t, p, text)
				if (want != "") != sentBack {
					t.Fatalf("the hooks said %q, want a send-back %v", want, sentBack)
				}
				testutil.Put(t, p.root, "drafts/"+call.file, text)
				code, stdout, stderr := p.run("", kind, "drafts/"+call.file)
				if stderr != "" || code > 1 || (code == 1) != sentBack {
					t.Errorf("exit %d, stderr %q", code, stderr)
				}
				if !strings.HasPrefix(stdout, want) {
					t.Errorf("got\n%s\nwant it to open with\n%s", stdout, want)
				}
			})
		}
		for name, text := range blocked {
			check(name, text, true)
		}
		for name, text := range passed {
			check(name, text, false)
		}
		check("a bad citation", cited, kind == config.KindPlan)
		// An agent's hand-back is never held to the reading check.
		check("a long list", top+strings.Repeat("- one\n", 8), kind != config.KindReport)
		check("no short top", "One thing changed.\n", kind == config.KindPlan || kind == config.KindScratch)
	}
}

// The hook looks for attribution only in what goes to GitHub, and a draft
// doesn't say where it goes.
func TestDraftSendsBackAttributionGitHubWouldBlock(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	text := "The parser drops the last comment.\n\nGenerated with [Claude Code](https://claude.com/claude-code)\n"
	want := p.sent(t, postTool(p.cfg, "github"), map[string]any{"text": text}, postCheck)
	if want == "" {
		t.Fatal("the hook let the attribution through")
	}
	if code, stdout, _ := p.run(text, "post", "-"); code != 1 || !strings.HasPrefix(stdout, want) || strings.Count(stdout, "Generated with") != 1 {
		t.Errorf("exit %d, got\n%s\nwant it to open with\n%s", code, stdout, want)
	}
}

func TestDraftNotesABadCitationTheHooksPass(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	for _, kind := range []string{config.KindReport, config.KindScratch, config.KindPost} {
		code, stdout, _ := p.run(top+"The loader is at src/gone.go:9.\n", kind, "-")
		if code != 0 || !strings.HasPrefix(stdout, "note: 1 citation(s) in the draft that don't resolve\n") ||
			!strings.Contains(stdout, "src/gone.go:9") || !strings.Contains(stdout, "\n"+kind+": passes, 16 words of") {
			t.Errorf("%s: exit %d,\n%s", kind, code, stdout)
		}
	}
}

func TestDraftCountsTheWords(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	limit := p.cfg.ReplyLimits.Allowance(p.cfg.SizeBudgets.Post)
	if code, stdout, _ := p.run("Three more words.\n", "post", "-"); code != 0 || stdout != fmt.Sprintf("post: passes, 3 words of %d\n", limit) {
		t.Errorf("exit %d, %q", code, stdout)
	}
	p.cfg.SizeBudgets = config.SizeBudgets{}
	long := top + strings.Repeat("## Part\n\nOne two three four five six seven eight nine.\n\n", 900)
	for _, kind := range config.Kinds {
		if code, stdout, _ := p.run(long, kind, "-"); code != 0 || stdout != kind+": passes, 9011 words, no budget\n" {
			t.Errorf("%s with no budget: exit %d, %q", kind, code, stdout)
		}
	}
}

// The hooks hold a scratch file to a report's checks by its name. A name that
// says nothing is read as a report.
func TestDraftReadsAScratchFileAsTheHooksDo(t *testing.T) {
	t.Parallel()
	const hard = "- a\n- b\n- c\n- d\n- e\n- f\n- g\n- h\n"
	for name, sentBack := range map[string]bool{
		"explore-x.md": true, "impact-x.md": true, "notes.md": true,
		"runbook-x.md": false, "pr-description-x.md": false, "tickets-x.md": false, "brainstorm-x.md": false, "prompt-x.md": false, "unslop-x.md": false,
	} {
		p := newPlace(t)
		testutil.Put(t, p.root, "drafts/"+name, hard)
		if name != "notes.md" {
			reason := p.sent(t, "Write", map[string]any{"file_path": filepath.Join(p.root, ".claude/scratch", name), "content": hard}, compressCheck)
			if (reason != "") != sentBack {
				t.Fatalf("%s: the hook said %q", name, reason)
			}
		}
		if code, stdout, _ := p.run("", "scratch", "drafts/"+name); (code == 1) != sentBack {
			t.Errorf("%s: exit %d, want a send-back %v:\n%s", name, code, sentBack, stdout)
		}
	}
}

// A run must leave the hooks' once-only markers alone, or the real call after
// it would go through unchecked.
func TestDraftLeavesNoTrace(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	bad := "The cache plays a crucial role. See src/gone.go:9.\n" + strings.Repeat("One more word here.\n", 3000)
	for _, kind := range config.Kinds {
		for range 3 {
			if code, _, _ := p.run(bad, kind, "-"); code != 1 {
				t.Errorf("%s: exit %d", kind, code)
			}
		}
	}
	for _, dir := range []string{p.paths.ClaudeDir, filepath.Join(p.root, ".claude", "plans")} {
		if entries, err := os.ReadDir(dir); err == nil {
			t.Errorf("wrote %v in %s", entries, dir)
		}
	}
}

func TestDraftRefusesWhatItCannotRead(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	for name, tt := range map[string]struct {
		args []string
		want string
	}{
		"no arguments":    {nil, "usage: kit draft"},
		"no file":         {[]string{"plan"}, "usage: kit draft"},
		"an unknown kind": {[]string{"letter", "-"}, `no kind "letter"`},
		"a missing file":  {[]string{"plan", "gone.md"}, "gone.md"},
		"a folder":        {[]string{"plan", "src"}, "not a regular file"},
	} {
		if code, stdout, stderr := p.run("", tt.args...); code != 2 || stdout != "" || !strings.Contains(stderr, tt.want) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, stdout, stderr)
		}
	}
}
