package hooks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/doctor"
	"github.com/ku5ic/claude-kit/go/internal/enforce"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/gapfill"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/rotate"
	"github.com/ku5ic/claude-kit/go/internal/run"
	"github.com/ku5ic/claude-kit/go/internal/scratchdir"
	"github.com/ku5ic/claude-kit/go/internal/sources"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
)

// projectOf resolves the project for cwd; ok is false for a non-project
// context (home, /, or a name that sanitizes to nothing).
func projectOf(cwd, home string) (name, root string, ok bool) {
	root, _ = project.Root(cwd)
	name = project.Name(root, home)
	switch name {
	case "home", "root", "unknown":
		return name, root, false
	}
	return name, root, true
}

// InjectContext is the SessionStart hook: <repo-context>,
// <suggested-skills>, and <tooling>, and on a resume <required-skills>, which
// InjectRules gives on any other start.
// Plain stdout on SessionStart becomes context. Install problems switch it to
// one JSON object, since a hook's stdout is either JSON or text, never both:
// systemMessage shows them to the user, additionalContext carries them and
// the context to Claude. After a compaction it also rearms the rules gate
// and repeats the compaction note. After a compaction or a resume, each rule
// note is due again.
//
// After a compaction, the rules InjectRules and InjectMoreRules print are
// logged as loaded here: the three run at once, so a line of theirs could land
// before the rearm's and be voided by it. On any other start they log their
// own, since bin/kit downloads a missing binary for this hook alone and they
// may have printed nothing.
func InjectContext(h *hook.Hook) error {
	if missing := prerequisites(h.Paths); missing != "" {
		h.Notify("claude-kit guards fail open until this is fixed. Missing: " + missing)
		return nil
	}
	cfg := h.Config()
	if !h.DryRun {
		saveSessionStart(h)
		housekeeping(h, cfg, time.Now())
	}
	var out strings.Builder
	if cfg != nil && compacted(h) {
		rearmRulesGate(h, cfg)
		if h.RuleEnforced("rules-gate") {
			rooms, _ := splitRules(h, requiredSkills(cfg))
			for _, room := range rooms {
				logInjected(h, room.skills)
			}
		}
	}
	if cfg != nil {
		if compacted(h) || resumed(h) {
			forgetNotes(h, cfg)
		}
		writeContext(h, cfg, &out)
		if rulesArrive(h) {
			out.WriteString(commandMoments(h))
		}
		out.WriteString(chatCeiling(cfg.ReplyLimits))
	}
	notice, text := installNotice(h), out.String()
	if notice != "" {
		text = notice + "\n" + text
	}
	if compacted(h) {
		text += compactNote(h, "From before the compaction.", contextRoom-len(text))
	}
	if notice == "" {
		h.Print(text)
		return nil
	}
	h.Notify(notice)
	h.AddContext("SessionStart", text)
	return nil
}

// compacted is whether h runs at the session start after a compaction.
func compacted(h *hook.Hook) bool { return h.Payload.String(hook.KeySource) == "compact" }

// resumed is whether h runs at the start of a resumed session.
func resumed(h *hook.Hook) bool { return h.Payload.String(hook.KeySource) == "resume" }

// rulesArrive is whether the rules hooks run on this SessionStart too.
func rulesArrive(h *hook.Hook) bool {
	return slices.Contains(ruleSources, h.Payload.String(hook.KeySource))
}

// commandMoments is hooks/commands.md, which tells the main session which
// command fits which moment; "" when it can't be read. A subagent isn't
// given it, since its brief already names its work.
func commandMoments(h *hook.Hook) string {
	text, err := os.ReadFile(filepath.Join(h.Paths.Root, "hooks", "commands.md"))
	if err != nil {
		return ""
	}
	return "\n" + string(text)
}

// housekeeping prunes the cache, rotates scratch once a day, and drops old
// restore points in the cwd's repo. Scratch stays while kit.yml, the overlay,
// or a /config choice can't be read, since one of them may say to keep it.
func housekeeping(h *hook.Hook, cfg *config.Config, now time.Time) {
	cache.Prune(h.Paths.CacheDir(), now)
	if cfg != nil && !cfg.OverlayIgnored && !cfg.OptionsIgnored && !h.RuleDisabled("scratch-rotate") {
		rotate.Daily(h.Paths, h.Home, cfg.ScratchDays, now)
	}
	if top := git.Toplevel(h.Payload.Cwd()); top != "" {
		run.PruneRestorePoints(top, now)
	}
}

// installNotice is what the user sees about the install: config warnings,
// a leftover rules link, and Claude Code's attribution being on while the
// guards block it; "" for none.
func installNotice(h *hook.Hook) string {
	var lines []string
	for _, w := range h.Warnings() {
		lines = append(lines, w.String())
	}
	if dir := leftoverRulesLink(h.Paths); dir != "" {
		lines = append(lines, dir+" holds the claude-kit rules, which now ship with the plugin: remove it, or they load twice")
	}
	var notices []string
	if len(lines) > 0 {
		notices = append(notices, "claude-kit install problems:\n"+strings.Join(lines, "\n"))
	}
	if file := doctor.AttributionOn(h.Paths, h.Payload.Cwd()); file != "" && h.RuleEnforced("ai-attribution") {
		notices = append(notices, "Claude Code's attribution is on ("+file+"): it adds a co-author trailer, a PR footer, and a session link, which the kit's guards then block. "+
			`Set "attribution": false in your settings, or commit and pr to "" and sessionUrl to false.`)
	}
	return strings.Join(notices, "\n\n")
}

func writeContext(h *hook.Hook, cfg *config.Config, out *strings.Builder) {
	cwd := h.Payload.Cwd()
	name, root, ok := projectOf(cwd, h.Home)
	if !ok {
		return
	}
	if !h.DryRun {
		classifyInBackground(root)
	}
	ctx := stackctx.Build(h.Paths, cfg, name, root, h.Payload.SessionID())
	if ctx.Report != "" {
		fmt.Fprintf(out, "\n<repo-context>\n%s%sbranch (at session start): %s\ndirty-files (at session start): %s\nscratch: %s\n</repo-context>\n",
			ctx.Report, skipDirsLine(cfg), branch(root), dirtyCount(root), project.ScratchDir(h.Paths, root))
	}
	if !rulesArrive(h) {
		out.WriteString(ctx.RequiredBlock(h.RuleEnforced("rules-gate"), stackctx.ReadReferences))
	}
	for _, skill := range ctx.Required {
		h.Log(kitlog.Skills, kitlog.EventRequiredSkill, "cwd", h.Payload.String(hook.KeyCwd), "skill_file", skill)
	}
	// Logged as surfaced, not loaded: the log shows whether a suggestion was
	// ever acted on, and guard-skills never counts one as a load.
	out.WriteString(stackctx.SuggestedBlock(cfg, ctx.Suggested))
	for _, skill := range ctx.Suggested {
		h.Log(kitlog.Skills, kitlog.EventSuggestedSkill, "cwd", h.Payload.String(hook.KeyCwd), "skill_file", skill)
	}
	out.WriteString(tooling(cfg, enforce.Options{Root: root, CacheDir: h.Paths.CacheDir(), Home: h.Home}))
}

// agentContext is the subagent counterpart: the resolved scratch path, and what
// goes there and in the harness's scratchpad, then the same repo context
// and suggested skills, unlogged. rule is what bashguard lets pass in
// scratch. InjectRules gives the required skills.
func agentContext(h *hook.Hook, cfg *config.Config, rule string) string {
	paths, cwd := h.Paths, h.Payload.Cwd()
	var b strings.Builder
	if scratch, err := scratchdir.Make(paths, cwd); err == nil {
		fmt.Fprintf(&b, "<scratch>\npath: %s\n", scratch)
		b.WriteString("Write your report, its raw folder, and any draft here, and nothing else.\n" +
			`Previews, logs, downloads, test artifacts, probes, builds, and worktrees go to the "Scratchpad directory" your system prompt names, else to $(mktemp -d).` + "\n" +
			"Name a report with `kit scratch-dir <kind> <scope-slug>`, which prints the full path, numbered when one is taken.\n")
		if cfg != nil && cfg.SizeBudgets.Report > 0 {
			budget := cfg.SizeBudgets.Report
			if limit := cfg.ReplyLimits.Allowance(budget); limit > budget {
				fmt.Fprintf(&b, "Your report budget is %d words, and it's sent back once past %d, fenced code excluded.\n", budget, limit)
			} else {
				fmt.Fprintf(&b, "Your report is sent back once past %d words, fenced code excluded.\n", budget)
			}
		}
		b.WriteString(rule + "\n</scratch>\n")
	}
	if name, root, ok := projectOf(cwd, h.Home); ok {
		ctx := stackctx.Build(paths, cfg, name, root, h.Payload.SessionID())
		if ctx.Report != "" {
			fmt.Fprintf(&b, "<repo-context>\n%s%sbranch: %s\ndirty-files: %s\n</repo-context>\n", ctx.Report, skipDirsLine(cfg), branch(root), dirtyCount(root))
		}
		b.WriteString(stackctx.SuggestedBlock(cfg, ctx.Suggested))
	}
	return b.String()
}

// skipDirsLine names kit.yml's skip_dirs, the dirs tooling.md says a search
// or read never enters; "" when there are none.
func skipDirsLine(cfg *config.Config) string {
	if len(cfg.SkipDirs) == 0 {
		return ""
	}
	return "skip-dirs: " + strings.Join(cfg.SkipDirs, ", ") + "\n"
}

// InjectSubagentContext is the SubagentStart hook. SubagentStart ignores
// plain stdout and a top-level additionalContext: it reads only
// hookSpecificOutput.additionalContext. cmd/kit passes bashguard's
// ScratchRule as rule.
func InjectSubagentContext(h *hook.Hook, rule string) error {
	cfg := h.Config()
	if cfg == nil {
		return nil
	}
	context := strings.TrimRight(agentContext(h, cfg, rule), "\n")
	if context == "" {
		return nil
	}
	h.AddContext("SubagentStart", context)
	return nil
}

func branch(root string) string {
	b, err := git.Branch(root)
	if err != nil {
		return "unknown"
	}
	return b
}

func dirtyCount(root string) string {
	changes, err := git.Status(root, false)
	if err != nil {
		return "unknown"
	}
	return strconv.Itoa(len(changes))
}

// classifyInBackground starts `kit enforce classify` at root, detached, so
// gap-fill answers what its cache lacks before the next checkpoint reads
// it; the run ends at once when the cache already has it all.
func classifyInBackground(root string) {
	self, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(self, "enforce", "classify")
	cmd.Dir = root
	// Its own session: the hook's timeout kills the hook's group, not this.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}

// reclassify starts the classifier in the background when path is the
// file of an entry the cache has no answer for, so a check changed
// mid-session has its verdict by Stop.
func reclassify(h *hook.Hook, cfg *config.Config, path string) {
	if root, ok := unanswered(cfg, h.Paths.CacheDir(), path); ok && !h.DryRun {
		classifyInBackground(root)
	}
}

// unanswered is path's project root, and whether an entry path
// feeds lacks a verdict the policy would allow. It reads the cache, never
// asks, and skips the scan for a file no source reads.
func unanswered(cfg *config.Config, cacheDir, path string) (string, bool) {
	root, _ := project.Root(filepath.Dir(path))
	file := sources.Owner(root, fsx.Rel(root, path))
	if file == "" {
		return root, false
	}
	mine := slices.DeleteFunc(sources.Entries(cfg, root, project.Subprojects(root)), func(e sources.Entry) bool { return e.File != file })
	if len(mine) == 0 {
		return root, false
	}
	return root, gapfill.Run(cfg, gapfill.Options{Root: root, CacheDir: cacheDir, Entries: mine}).Unclassified() > 0
}

// prerequisites names what the install is missing, "" when nothing is: a
// readable kit.yml. The kit itself needs no tools beyond git and a POSIX
// shell.
func prerequisites(paths config.Paths) string {
	f, err := os.Open(paths.Base)
	if err != nil {
		return "a readable kit.yml at the kit root (reinstall the plugin)"
	}
	f.Close()
	return ""
}
