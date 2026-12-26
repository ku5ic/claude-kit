// Package draft is kit draft: what the hooks would say of a text before it's
// sent. It runs them, on the call that would send the text, and holds no check
// or message of its own.
package draft

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/hooks"
	"github.com/ku5ic/claude-kit/go/internal/md"
	"github.com/ku5ic/claude-kit/go/internal/project"
)

var usage = "usage: kit draft <" + strings.Join(config.Kinds, "|") + "> <file|->"

// Run is `kit draft`. It exits 1 when a hook would send the text back, and 2
// when there's no text to check.
func Run(paths config.Paths, cfg *config.Config, cwd, home string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	kind, file := args[0], args[1]
	if !slices.Contains(config.Kinds, kind) {
		fmt.Fprintf(stderr, "kit draft: no kind %q\n%s\n", kind, usage)
		return 2
	}
	text, err := fsx.ReadArg(cwd, file, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "kit draft:", err)
		return 2
	}
	d := drafted{paths, cfg, cwd, home, kind, nameOf(kind, file), text}
	blocks, notes := d.check()
	for _, b := range blocks {
		fmt.Fprintf(stdout, "%s\n\n", b)
	}
	for _, n := range notes {
		fmt.Fprintf(stdout, "note: %s\n\n", n)
	}
	length := fmt.Sprintf("%d words, no budget", md.Words(text, false))
	if budget := cfg.SizeBudgets.Of(kind); budget > 0 {
		length = fmt.Sprintf("%d words of %d", md.Words(text, false), cfg.ReplyLimits.Allowance(budget))
	}
	if len(blocks) > 0 {
		fmt.Fprintf(stdout, "%s: would be sent back, %s\n", kind, length)
		return 1
	}
	fmt.Fprintf(stdout, "%s: passes, %s\n", kind, length)
	return 0
}

// nameOf is the name a draft from file is written under. The hooks read a
// deliverable as Markdown, and pick a scratch report by its name. One that
// names no kind is read as a report.
func nameOf(kind, file string) string {
	name := filepath.Base(file)
	if !strings.EqualFold(filepath.Ext(name), ".md") {
		name = "draft.md"
	}
	if kind == config.KindScratch && !hooks.KnownReport(name) {
		name = "explore-" + name
	}
	return name
}

// drafted is a text to check as a kind.
type drafted struct {
	paths                       config.Paths
	cfg                         *config.Config
	cwd, home, kind, name, text string
}

// check is each reason a hook would send the draft back, and what the hooks
// would only note.
func (d drafted) check() (blocks, notes []string) {
	for _, c := range d.calls() {
		for _, step := range c.checks {
			h := hook.Dry(d.paths, d.cfg, d.home, step.Name, map[string]any{
				"session_id": "draft", "agent_id": "draft", "cwd": d.cwd,
				"hook_event_name": "PreToolUse", "tool_name": c.tool, "tool_input": c.input,
			})
			err := step.Check(h)
			b, blocked := errors.AsType[*hook.Blocked](err)
			if c.rule != "" {
				if blocked && b.Rule == c.rule {
					blocks = append(blocks, b.Reason)
				}
				continue
			}
			if blocked {
				blocks = append(blocks, b.Reason)
			} else if err != nil {
				notes = append(notes, step.Name+": "+err.Error())
			}
			if decision, reason := h.Decision(); decision == "deny" {
				blocks = append(blocks, reason)
			}
			notes = append(notes, h.Contexts()...)
		}
	}
	// The hooks check only a plan's citations, and a gatherer's.
	if root, anchored := project.Root(d.cwd); anchored && d.kind != config.KindPlan {
		if bad := hooks.BadCitations(root, d.text, "the draft"); bad != "" {
			notes = append(notes, bad)
		}
	}
	return blocks, notes
}

// call is a tool call that sends a draft, and the checks its hooks run on it.
// With a rule, only a block by that rule counts.
type call struct {
	tool   string
	input  map[string]any
	checks []hook.NamedCheck
	rule   string
}

var (
	slopCheck     = hook.NamedCheck{Name: "guard-slop", Check: hooks.GuardSlop}
	handbackCheck = hook.NamedCheck{Name: "guard-handback", Check: hooks.GuardHandback}
	postCheck     = hook.NamedCheck{Name: "guard-connector", Check: hooks.GuardConnector}
	sizeCheck     = hook.NamedCheck{Name: "check-size", Check: hooks.CheckSize}
	compressCheck = hook.NamedCheck{Name: "check-compress", Check: hooks.CheckCompress}
	citeCheck     = hook.NamedCheck{Name: "check-citations", Check: hooks.CheckCitations}
)

// calls are the tool calls that send a draft of d's kind, in order.
func (d drafted) calls() []call {
	switch d.kind {
	case config.KindPlan:
		return []call{
			d.write(filepath.Join(project.PlanDir(d.paths, d.cwd), draftDir), slopCheck),
			{tool: "ExitPlanMode", input: map[string]any{"plan": d.text, "planFilePath": d.name}, checks: []hook.NamedCheck{sizeCheck, citeCheck, compressCheck}},
		}
	case config.KindReport:
		return []call{{tool: "SubagentHandback", input: map[string]any{"message": d.text}, checks: []hook.NamedCheck{handbackCheck, sizeCheck}}}
	case config.KindScratch:
		// The hooks read a report only at the root of a scratch folder.
		return []call{d.write(filepath.Join(d.paths.ClaudeDir, draftDir, ".claude", "scratch"), slopCheck, sizeCheck, compressCheck)}
	}
	input := map[string]any{"text": d.text}
	return []call{
		// A post may go to GitHub, the one place the hook looks for attribution.
		{tool: postTool(d.cfg, "github"), input: input, checks: []hook.NamedCheck{postCheck}, rule: "ai-attribution"},
		{tool: postTool(d.cfg, "draft"), input: input, checks: []hook.NamedCheck{postCheck, sizeCheck, compressCheck}},
	}
}

// draftDir names a folder that isn't there.
const draftDir = ".kit-draft"

// write is a Write of the draft in dir, where no file is, so each of its lines
// counts as new.
func (d drafted) write(dir string, checks ...hook.NamedCheck) call {
	return call{tool: "Write", input: map[string]any{"file_path": filepath.Join(dir, d.name), "content": d.text}, checks: checks}
}

// postTool is the name of server's connector tool that cfg reads as one that
// writes.
func postTool(cfg *config.Config, server string) string {
	verb := ""
	if verbs := cfg.Connectors.WriteVerbs; len(verbs) > 0 {
		verb = verbs[0]
	}
	return "mcp__" + server + "__" + verb
}
