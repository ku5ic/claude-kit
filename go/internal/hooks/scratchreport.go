package hooks

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// checkedReports are the scratch report kinds whose claims are checked:
// every skill's and agent's but uncheckedReports.
var checkedReports = slices.Concat(toppedReports, []string{
	"test", "incident", "launch", "pr-description", "pr-reply", "pr-review", "release-notes", "retro", "rfc", "runbook", "stakeholder", "tickets",
})

// uncheckedReports are the kinds no check reads: unslop's, the user's own
// draft, prompt's, brainstorm's, notes of what the user said, and skill's, a
// folder of research reports below the scratch root.
var uncheckedReports = []string{"unslop", "prompt", "brainstorm", "skill"}

// KnownReport is whether base names a report of a kind a skill or agent writes.
func KnownReport(base string) bool {
	return reportName(base, checkedReports) || reportName(base, uncheckedReports)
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

// toppedReports are the scratch report kinds that open with a short top, so
// CheckCompress reads them: each skill's that writes in the report-format
// shape. A draft, a runbook, and any other doc is checked by hand.
var toppedReports = []string{
	"explore", "debug", "review", "session", "improve", "deps", "plan-critique", "refresh", "queue",
	"a11y", "arch", "ci", "debt", "doc-drift", "infra", "perf", "security", "slop", "verify",
	"flags", "readiness", "skills", "tests", "tokens", "audit-all",
	"challenge", "contract", "evaluate", "from-design", "history", "impact", "migrate", "tour", "visual",
}

// ToppedReport is whether CheckCompress reads a scratch report named base.
func ToppedReport(base string) bool { return reportName(base, toppedReports) }

// measuredReports are the scratch report kinds CheckSize measures.
var measuredReports = []string{"explore", "debug"}

// MeasuredReport is whether CheckSize measures a scratch report named base.
func MeasuredReport(base string) bool { return reportName(base, measuredReports) }
