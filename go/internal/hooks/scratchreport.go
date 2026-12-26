package hooks

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// checkedReports are the scratch report kinds whose claims are checked:
// every skill's and agent's but unslop's, the user's own draft, prompt's,
// brainstorm's, notes of what the user said, and skill's, a folder of research
// reports below the scratch root.
var checkedReports = []string{
	"explore", "debug", "review", "session", "improve", "deps", "pr-review", "plan-critique", "refresh", "test",
	"a11y", "arch", "ci", "debt", "doc-drift", "infra", "perf", "security", "slop", "verify",
	"flags", "readiness", "skills", "tests", "tokens", "audit-all",
	"challenge", "contract", "evaluate", "from-design", "history", "impact", "migrate", "tour", "visual",
	"incident", "launch", "pr-description", "pr-reply", "queue", "release-notes", "retro", "rfc", "runbook", "stakeholder", "tickets",
}

// atScratchRoot is true for a file directly in a scratch dir, where
// `kit scratch-dir <kind> <slug>` puts a report; a report's raw files sit
// a level down.
func atScratchRoot(paths config.Paths, path string) bool {
	dir := filepath.Dir(filepath.Clean(path))
	root, ok := paths.ScratchRoot(dir)
	return ok && root == dir
}

// scratchReport is true for a report of one of kinds in scratch, the files
// `kit scratch-dir <kind> <slug>` names, in any case.
func scratchReport(h *hook.Hook, path string, kinds ...string) bool {
	return path != "" && h.Paths.IsScratch(path) && reportName(filepath.Base(path), kinds)
}

// reportName is whether base is a report's file name of one of kinds.
func reportName(base string, kinds []string) bool {
	name := strings.ToLower(strings.TrimSuffix(base, filepath.Ext(base)))
	return strings.EqualFold(filepath.Ext(base), ".md") &&
		slices.ContainsFunc(kinds, func(kind string) bool { return name == kind || strings.HasPrefix(name, kind+"-") })
}

// measuredReports are the scratch report kinds CheckSize measures.
var measuredReports = []string{"explore", "debug"}

// MeasuredReport is whether CheckSize measures a scratch report named base.
func MeasuredReport(base string) bool { return reportName(base, measuredReports) }
