// Package explain is `kit explain`: it shows why a guard or the Stop hook
// would decide what it decides, without logging, blocking, or running
// anything.
package explain

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashguard"
	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/enforce"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/hooks"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
)

const usage = `usage: kit explain <what> ...

  bash '<command>'          how guard-bash parses the command, and each guard's
                            decision on it and on the files it writes
  edit <path> [tool [glob]] guard-edit's (and the skills gate's) decision on a
                            Read/Grep/Edit/Write of path; tool defaults to
                            Write, and a Grep may filter by glob
  stop [file...]            which checks claim each file, where they run, the
                            exact command, and what blocks; defaults to the
                            files the working tree has changed
`

// Run dispatches kit explain.
func Run(paths config.Paths, cfg *config.Config, cwd, home, shell string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "bash":
		if len(args) != 2 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		return bash(paths, cfg, cwd, home, shell, args[1], stdout)
	case "edit":
		if len(args) < 2 || len(args) > 4 || len(args) == 4 && args[2] != "Grep" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		tool, glob := "Write", ""
		if len(args) >= 3 {
			tool = args[2]
		}
		if len(args) == 4 {
			glob = args[3]
		}
		return edit(paths, cfg, cwd, home, args[1], tool, glob, stdout)
	case "stop":
		return stop(paths, cfg, cwd, home, args[1:], stdout, stderr)
	}
	fmt.Fprint(stderr, usage)
	return 2
}

// dryHook is a hook invocation that logs nothing and prints nothing.
func dryHook(paths config.Paths, cfg *config.Config, home, name string, payload map[string]any) *hook.Hook {
	raw, _ := json.Marshal(payload)
	h := &hook.Hook{Name: name, Payload: hook.ParsePayload(raw), Paths: paths, Stdout: io.Discard, Stderr: io.Discard, Home: home, DryRun: true}
	h.SetConfig(cfg)
	return h
}

// verdict prints a check's outcome: block with its rule, ask or allow with
// the reason, or pass.
func verdict(w io.Writer, name string, err error, h *hook.Hook) {
	if b, ok := errors.AsType[*hook.Blocked](err); ok {
		rule := b.Rule
		if rule == "" {
			rule = "(no slug)"
		}
		fmt.Fprintf(w, "%s: block  %s\n", name, rule)
		for line := range strings.SplitSeq(b.Reason, "\n") {
			fmt.Fprintf(w, "  %s\n", line)
		}
		return
	}
	if err != nil {
		fmt.Fprintf(w, "%s: fails open (%v)\n", name, err)
		return
	}
	if decision, reason := h.Decision(); decision != "" {
		fmt.Fprintf(w, "%s: %s\n  %s\n", name, decision, reason)
		return
	}
	fmt.Fprintf(w, "%s: pass\n", name)
}

func bash(paths config.Paths, cfg *config.Config, cwd, home, shell, command string, w io.Writer) int {
	fmt.Fprintln(w, "parsed (inner substitutions first, as they run):")
	for i, seg := range bashguard.Segments(command, shell) {
		calls := make([]string, 0, len(seg.Calls))
		for _, c := range seg.Calls {
			words := make([]string, 0, len(c.Words)+len(c.Redirs))
			for _, word := range c.Words {
				words = append(words, fmt.Sprintf("%q", word.Value))
			}
			for _, r := range c.Redirs {
				words = append(words, r.Op+fmt.Sprintf("%q", r.Target.Value))
			}
			calls = append(calls, strings.Join(words, " "))
		}
		fmt.Fprintf(w, "  %d  %s\n", i+1, strings.Join(calls, "  |  "))
	}
	writes := bashguard.Step{Name: "guard-bash-writes", Check: func(h *hook.Hook) error {
		return hooks.GuardWrites(h, bashguard.WriteTargets(command, home, cwd, shell))
	}}
	for _, s := range append(slices.Clip(bashguard.Steps), writes) {
		h := dryHook(paths, cfg, home, s.Name, map[string]any{
			"tool_name": "Bash", "cwd": cwd, "tool_input": map[string]any{"command": command},
		})
		h.Shell = shell
		verdict(w, s.Name, s.Check(h), h)
	}
	return 0
}

func edit(paths config.Paths, cfg *config.Config, cwd, home, path, tool, glob string, w io.Writer) int {
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	input := map[string]any{"file_path": path}
	if tool == "Grep" {
		input = map[string]any{"path": path, "glob": glob}
	}
	payload := map[string]any{"tool_name": tool, "session_id": "explain", "cwd": cwd, "tool_input": input}
	h := dryHook(paths, cfg, home, "guard-edit", payload)
	verdict(w, "guard-edit", hooks.GuardEdit(h), h)
	if tool != "Read" && tool != "Grep" {
		// Rewriting the file as it is adds no line; kit slop <path> lists
		// what a new copy would hit. This shows a skip or a pass.
		h = dryHook(paths, cfg, home, "guard-slop", payload)
		verdict(w, "guard-slop (rule slop; per tell: slop-<id>)", hooks.GuardSlop(h), h)
	}
	h = dryHook(paths, cfg, home, "guard-skills", payload)
	name := "skills gate"
	if !stackctx.SkillsEnforced(cfg) {
		name += " (off: guard_skills is off and CLAUDE_GUARD_SKILLS isn't 1)"
	}
	verdict(w, name, hooks.GuardSkills(h), h)
	return 0
}

func stop(paths config.Paths, cfg *config.Config, cwd, home string, files []string, w, stderr io.Writer) int {
	root := git.Toplevel(cwd)
	if root == "" {
		fmt.Fprintln(stderr, "kit explain stop: not inside a git repository")
		return 1
	}
	if len(files) == 0 {
		lastReports(w, paths.CacheDir(), root)
		files = changedFiles(root)
		if len(files) == 0 {
			fmt.Fprintln(w, "no changed files; name some: kit explain stop <file>...")
			return 0
		}
	}
	abs := make([]string, len(files))
	for i, f := range files {
		abs[i] = fsx.Abs(cwd, f)
	}
	p := enforce.Stop(cfg, enforce.Options{Root: root, CacheDir: paths.CacheDir(), Home: home}, abs)
	claimed := map[string]bool{}
	for _, g := range p.Gates {
		printGate(w, root, g, claimed)
	}
	for i, f := range files {
		switch {
		case claimed[fsx.PhysicalPath(abs[i])]:
		case paths.IsScratch(abs[i]):
			fmt.Fprintf(w, "unclaimed  %s (in scratch: no check or formatter runs there)\n", f)
		default:
			fmt.Fprintf(w, "unclaimed  %s (no check applies, or the file is ignored, deleted, or outside the repo)\n", f)
		}
	}
	return 0
}

// lastReports writes the Stop hook's and the per-edit check's last
// reports: the hook is silent on a pass, so they say what ran and what was
// skipped.
func lastReports(w io.Writer, cacheDir, root string) {
	for _, last := range []struct{ name, path string }{
		{"stop-checks", cache.StopReport(cacheDir, root)},
		{"per-edit", cache.EditReport(cacheDir, root)},
	} {
		if report, err := os.ReadFile(last.path); err == nil {
			fmt.Fprintf(w, "last %s run:\n%s\n\n", last.name, strings.TrimRight(string(report), "\n"))
		}
	}
}

// printGate writes how g runs, and marks its files in claimed.
func printGate(w io.Writer, root string, g enforce.Gate, claimed map[string]bool) {
	fmt.Fprintln(w, g.Label)
	if g.Skip != "" {
		fmt.Fprintf(w, "  skip     %s\n", g.Skip)
		return
	}
	fmt.Fprintf(w, "  runs in  %s\n", fsx.Rel(root, g.Dir))
	for _, f := range g.Files {
		claimed[f] = true
		fmt.Fprintf(w, "  file     %s\n", fsx.Rel(root, f))
	}
	fmt.Fprintf(w, "  command  %s\n", g.Command())
	for _, bin := range g.Bins {
		fmt.Fprintf(w, "  source   %s (%s)\n", bin.Path, bin.Source)
	}
	blocks := "any failure"
	if g.LintLike() {
		blocks = "findings on changed lines"
	}
	fmt.Fprintf(w, "  blocks   %s\n", blocks)
	fmt.Fprintf(w, "  verdict  %s\n", g.Verdict)
}

// changedFiles is every modified or untracked file in the working tree.
func changedFiles(root string) []string {
	changes, err := git.Status(root, true)
	if err != nil {
		return nil
	}
	var files []string
	for _, c := range changes {
		if !strings.Contains(c.XY, "D") {
			files = append(files, filepath.Join(root, c.Path))
		}
	}
	return files
}
