package hooks

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/enforce"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/proc"
	"github.com/ku5ic/claude-kit/go/internal/resolve/kittool"
	"github.com/ku5ic/claude-kit/go/internal/run"
)

// FormatDispatch formats an edited file (PostToolUse for Edit, Write,
// MultiEdit): with the project's fixers (enforce.Edit), else with the
// first on_edit formatter on PATH for it. Then each on_edit note for it
// runs, its output on stderr. It never installs anything and prints
// nothing else: what ran is kept for kit explain stop. A file outside the
// session's repo is left alone, as formatting it runs that repo's own code.
func FormatDispatch(h *hook.Hook) error { return newFormatter(h.Payload.FilePath()).format(h) }

// formatter formats files that one tool call changed, reading each root's
// fixers once for all of them.
type formatter struct {
	paths  []string
	fixers map[string]*enforce.Fixers // by root
}

func newFormatter(paths ...string) formatter {
	return formatter{paths, map[string]*enforce.Fixers{}}
}

// format is FormatDispatch for the payload's file, one of f's.
func (f formatter) format(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	path := h.Payload.FilePath()
	if path == "" || !fsx.IsFile(path) || h.Paths.IsScratch(path) {
		return nil
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	cfg := h.Config()
	if err != nil || cfg == nil {
		return nil
	}
	if !inSessionRepo(h, dir) {
		return nil
	}
	path = filepath.Join(dir, filepath.Base(path))
	root := cmp.Or(git.Toplevel(dir), dir)
	if f.fixers[root] == nil {
		f.fixers[root] = enforce.NewFixers(cfg, enforce.Options{Root: root, CacheDir: h.Paths.CacheDir(), Home: h.Home}, f.paths...)
	}
	p := f.fixers[root].Plan(path)
	deadline := time.Now().Add(formatBudget)
	report := run.Fix(p, deadline)
	chain, notes := enforce.OnEdit(cfg, root, path)
	if !p.Claims() && len(chain) > 0 {
		report += onEdit(chain, path, dir, deadline)
	}
	for _, note := range notes {
		showNote(h, note, path, dir, deadline)
	}
	if report != "" && !h.DryRun {
		_ = fsx.WriteAtomic(cache.EditReport(h.Paths.CacheDir(), root), []byte(report), 0o600)
	}
	// After the fixers: an entry's verdict is keyed by the body they left.
	reclassify(h, cfg, path)
	return nil
}

// showNote runs note on path, its output on stderr, killed with its children
// at deadline.
func showNote(h *hook.Hook, note, path, dir string, deadline time.Time) {
	left := time.Until(deadline)
	if left <= 0 || !onPath(note) {
		return
	}
	body, why := fill(note, path)
	if why != "" {
		fmt.Fprintf(h.Stderr, "SKIP note: %s (%s)\n", note, why)
		return
	}
	cmd := proc.Command(left, "bash", "-c", body)
	cmd.KillGroup()
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, h.Stderr, h.Stderr
	_ = cmd.Run() // a note only shows what it finds
}

// formatBudget bounds everything one edit runs, fixers, on_edit, and notes
// together, inside post-edit-dispatch's timeout in hooks.json
// (TestBudgetsFitTheirHooks).
const formatBudget = 15 * time.Second

// onEdit formats path with the first of chain whose binary is on PATH, by
// deadline, and says which ran or failed, or that none could run.
func onEdit(chain []config.EditCommand, path, dir string, deadline time.Time) string {
	var tried []string
	for _, c := range chain {
		if !onPath(c.Cmd) {
			tried = append(tried, strings.Fields(c.Cmd)[0])
			continue
		}
		left := time.Until(deadline)
		if left <= 0 {
			return "SKIP on_edit: " + c.Cmd + " (out of time)\n"
		}
		body, why := fill(c.Cmd, path)
		if why != "" {
			return "SKIP on_edit: " + c.Cmd + " (" + why + ")\n"
		}
		if err := runFormatter(c, body, path, dir, left); err != nil {
			return fmt.Sprintf("FAIL on_edit: %s (%v)\n", c.Cmd, err)
		}
		return "RAN on_edit: " + c.Cmd + "\n"
	}
	return "SKIP on_edit (none on PATH: " + strings.Join(tried, ", ") + ")\n"
}

// onPath is true when cmd's first word is on PATH under that name: bash
// runs the literal name, so an alias kittool accepts (fdfind for fd) doesn't count.
func onPath(cmd string) bool {
	words := strings.Fields(cmd)
	if len(words) == 0 {
		return false
	}
	path, err := kittool.Path(words[0])
	return err == nil && filepath.Base(path) == filepath.Base(words[0])
}

// fill is cmd with {file} as path, one shell word, or why it can't be.
func fill(cmd, path string) (body, why string) {
	return enforce.Fill(cmd, map[string][]string{"{file}": {path}})
}

// runFormatter runs body, c filled in, on path, killed with its children
// after timeout. A stdout formatter reads the file on stdin; its output
// replaces the file only when it exits 0 with output.
func runFormatter(c config.EditCommand, body, path, dir string, timeout time.Duration) error {
	cmd := proc.Command(timeout, "bash", "-c", body)
	cmd.KillGroup()
	cmd.Dir, cmd.Stderr = dir, io.Discard
	var out bytes.Buffer
	if c.Stdout {
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		cmd.Stdin, cmd.Stdout = in, &out
	}
	err := cmd.Run()
	switch {
	case cmd.TimedOut():
		return errors.New("out of time")
	case err != nil || !c.Stdout:
		return err
	case out.Len() == 0:
		return errors.New("no output")
	}
	return rewrite(path, out.Bytes())
}

// rewrite replaces the file at path with data, keeping its mode, and through
// a symlink (CLAUDE.md -> AGENTS.md), never over it.
func rewrite(path string, data []byte) error {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	return fsx.WriteAtomic(target, data, info.Mode().Perm())
}
