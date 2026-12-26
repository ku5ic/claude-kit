package hooks

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
)

// SkillsNudge is nudgeFiles for the files a call opens, bashReads for a Bash
// command. guard-dispatch runs it on an edit only with guard-skills off. A
// read is nudged too, so the skill can load before the first edit of the file
// it covers.
func SkillsNudge(h *hook.Hook, bashReads []string) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	paths, reads := touchedPaths(h, bashReads)
	if reads {
		cfg, inProject := h.Config(), projectTest(h)
		paths = slices.DeleteFunc(paths, func(path string) bool {
			return cfg == nil || len(stackctx.FileMapSkills(cfg.SkillFileMap, path)) == 0 || !inProject(path)
		})
	}
	return nudgeFiles(h, paths)
}

// touchedPaths is the files a call opens, and whether it only reads them: an
// edit's or a Read's file_path, a Grep's path and its glob joined to it, or
// bashReads for any other tool.
func touchedPaths(h *hook.Hook, bashReads []string) (paths []string, reads bool) {
	p := h.Payload
	switch tool := p.String(hook.KeyToolName); {
	case slices.Contains(filePathTools, tool):
		return []string{p.FilePath()}, false
	case tool == "Read":
		return []string{p.FilePath()}, true
	case tool == "Grep":
		root := searchRoot(h)
		if p.String(hook.KeyInputPath) != "" {
			paths = append(paths, root)
		}
		if glob := p.String(hook.KeyInputGlob); glob != "" {
			paths = append(paths, filepath.Join(root, glob))
		}
		return paths, true
	}
	return bashReads, true
}

// projectTest is whether a path is in the project. A file read elsewhere is
// rarely about to be edited, so a read there starts nothing. The project's
// root is found on the first call: outside a repo, Root runs git.
func projectTest(h *hook.Hook) func(path string) bool {
	cwd := h.Payload.Cwd()
	root := sync.OnceValue(func() string {
		root, _ := project.Root(cwd)
		return fsx.PhysicalPath(root)
	})
	return func(path string) bool {
		// ResolvedParent too, for a glob, whose parent may not exist.
		return fsx.Within(root(), fsx.ResolvedParent(fsx.PhysicalPath(fsx.Abs(cwd, path))))
	}
}

// nudgeFiles names each patterns skill paths map to that the session hasn't
// loaded and no rule note covers, with its "Before | Read" rows, once per
// skill per session, and lets the call through.
func nudgeFiles(h *hook.Hook, paths []string) error {
	cfg := h.Config()
	if cfg == nil || h.RuleDisabled("skills-nudge") {
		return nil
	}
	session := h.Payload.SessionID()
	marker := func(skill string) string { return h.Paths.SessionFile(cache.SkillsNudged, session, skill) }
	// Skipping a nudged skill before the skills log is read keeps every
	// later read of its file type from streaming the log again.
	skip := func(skill string) bool {
		return stackctx.Unhinted(cfg, skill) || marker(skill) == "" || fsx.IsFile(marker(skill))
	}
	var b strings.Builder
	for _, skill := range unloadedSkills(h, paths, skip) {
		if !h.DryRun {
			_ = fsx.WriteAtomic(marker(skill), nil, 0o600)
		}
		b.WriteString(skillNudge(filepath.Join(h.Paths.Root, "skills", skill), skill))
	}
	if b.Len() > 0 {
		h.AddContext("PreToolUse", stackctx.ReadReferences+"\n"+strings.TrimSuffix(b.String(), "\n"))
	}
	return nil
}

// skillNudge is the nudge for one skill: its name, then one line per row of
// its SKILL.md's "Before | Read" table, the action and the file's path.
func skillNudge(dir, skill string) string {
	var b strings.Builder
	b.WriteString(skill + " covers this file and isn't loaded this session; the Skill tool loads it. Its table:\n")
	for _, row := range tableRows(dir) {
		b.WriteString("- " + row.before + " -> " + strings.Join(row.files, ", ") + "\n")
	}
	return b.String()
}

// tableRow is one row of a "Before | Read" table: the action, then the
// absolute paths of the references it links.
type tableRow struct {
	before string
	files  []string
}

// tableLink is a reference link in a "Before | Read" table row.
var tableLink = regexp.MustCompile(`\]\((reference/[^)/]+\.md)\)`)

// tableRows is the rows of dir's SKILL.md "Before | Read" table whose
// references exist; none when it has no table.
func tableRows(dir string) []tableRow {
	data, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return nil
	}
	var rows []tableRow
	inTable := false
	for line := range strings.Lines(string(data)) {
		switch {
		case strings.HasPrefix(line, "| Before "):
			inTable = true
		case inTable && !strings.HasPrefix(line, "|"):
			inTable = false
		case inTable:
			cells := strings.Split(line, "|")
			if len(cells) < 3 {
				continue
			}
			row := tableRow{before: strings.TrimSpace(cells[1])}
			for _, m := range tableLink.FindAllStringSubmatch(line, -1) {
				if path := filepath.Join(dir, m[1]); fsx.IsFile(path) {
					row.files = append(row.files, path)
				}
			}
			if len(row.files) > 0 {
				rows = append(rows, row)
			}
		}
	}
	return rows
}
