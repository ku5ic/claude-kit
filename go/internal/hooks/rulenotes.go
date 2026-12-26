package hooks

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/slop"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
)

// fileMoments are the rule_notes moments an opened file starts.
var fileMoments = []struct {
	name   string
	covers func(cfg *config.Config, path string) bool
}{
	{config.MomentSource, func(cfg *config.Config, path string) bool {
		return slices.Contains(stackctx.FileMapSkills(cfg.SkillFileMap, path), "engineering-fundamentals")
	}},
	{config.MomentMarkdown, func(_ *config.Config, path string) bool {
		return slices.Contains([]string{".md", ".mdx", ".markdown"}, strings.ToLower(filepath.Ext(path)))
	}},
	{config.MomentUI, func(_ *config.Config, path string) bool { return slop.IsUI(path) }},
}

// RuleNotes sends Claude the note of each moment the call starts: a file
// moment's when it opens the first file the moment covers, and bashMoments,
// the ones a Bash command starts itself. bashReads are the files it reads. A
// report's moment also asks for checked claims, every time.
func RuleNotes(h *hook.Hook, bashReads, bashMoments []string) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	if slices.Contains(bashMoments, config.MomentReport) {
		askToCheckClaims(h, "PreToolUse")
	}
	started := slices.Clone(bashMoments)
	paths, reads := touchedPaths(h, bashReads)
	noted := notedFile(h, reads)
	for _, moment := range fileMoments {
		covered := func(path string) bool { return moment.covers(h.Config(), path) && noted(path) }
		// Asked first, since noted may look for the project's root.
		if len(dueNote(h, moment.name)) > 0 && slices.ContainsFunc(paths, covered) {
			started = append(started, moment.name)
		}
	}
	for _, moment := range started {
		if err := sendNote(h, "PreToolUse", moment); err != nil {
			return err
		}
	}
	return nil
}

// dueNote is the rule files moment's note has yet to bring: once for the
// session, once for each agent, and again after forgetNotes. A loaded skill
// doesn't stop the note, since loading one reads none of its rule files. The
// notes go off with skills-nudge.
func dueNote(h *hook.Hook, moment string) []string {
	cfg, marker := h.Config(), noteMarker(h, moment)
	if cfg == nil || h.RuleDisabled("skills-nudge") || marker == "" || fsx.IsFile(marker) {
		return nil
	}
	return cfg.RuleNotes[moment]
}

// notedFile is whether opening a path may start a moment: never a plan or a
// scratch file, and a read only in the project.
func notedFile(h *hook.Hook, reads bool) func(path string) bool {
	cwd := h.Payload.Cwd()
	inProject := projectTest(h)
	return func(path string) bool {
		path = fsx.Abs(cwd, path)
		if h.Paths.IsScratch(path) || reads && !inProject(path) {
			return false
		}
		return !slices.ContainsFunc([]string{project.PlanDir(h.Paths, cwd), h.Paths.PlansHome()}, func(dir string) bool {
			return fsx.Within(fsx.PhysicalPath(dir), fsx.PhysicalPath(path))
		})
	}
}

// sendNote adds moment's note for Claude on event, when it's due and no call
// running beside this one took the moment's marker first. A note with no room
// left keeps its marker unwritten, so a later call brings it.
func sendNote(h *hook.Hook, event, moment string) error {
	text := noteText(h.Paths.Root, dueNote(h, moment))
	if text == "" || !hasRoom(h, text) {
		return nil
	}
	if !h.DryRun {
		switch err := fsx.CreateNew(noteMarker(h, moment), 0o600); {
		case errors.Is(err, fs.ErrExist):
			return nil
		case err != nil:
			return err
		}
	}
	h.AddContext(event, text)
	return nil
}

// forgetNotes makes each of the main session's notes due again. A compaction
// drops the ones it got, and a session that ended in the middle of a call
// never got that call's note, though its marker says so. An agent keeps its own
// context, so its markers stay.
func forgetNotes(h *hook.Hook, cfg *config.Config) {
	if h.DryRun {
		return
	}
	for moment := range cfg.RuleNotes {
		_ = os.Remove(noteMarker(h, moment)) // a missing marker is already due
	}
}

// noteText is each of files' whole text under its path from root, which its
// links are relative to; "" when none can be read. Root is named once, since a
// note has little room. A file that can't be read is left out: loading the
// config warned of it.
func noteText(root string, files []string) string {
	var b strings.Builder
	for _, file := range files {
		if data, err := os.ReadFile(filepath.Join(root, file)); err == nil {
			fmt.Fprintf(&b, "\n\n%s:\n\n%s", file, strings.TrimSpace(string(data)))
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return "The rules for this work. Their paths start at " + root + "." + b.String()
}

// hasRoom is whether text fits in what Claude Code takes from one hook, after
// what this run's checks already said. Alone, it goes out whatever its length.
func hasRoom(h *hook.Hook, text string) bool {
	said := strings.Join(h.Contexts(), "\n")
	return said == "" || len(said)+len(text) <= contextRoom
}

// noteMarker is the marker that the session, or the agent making the call,
// got moment's note; "" when the session can't be named.
func noteMarker(h *hook.Hook, moment string) string {
	parts := []string{moment}
	if agent := h.Payload.String(hook.KeyAgentID); agent != "" {
		parts = append(parts, agent)
	}
	return h.Paths.SessionFile(cache.RulesNoted, h.Payload.SessionID(), parts...)
}
