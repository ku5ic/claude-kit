package config

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// RuleNotes gives each moment the rule files whose text Claude gets then, by
// their path from the kit's root.
type RuleNotes map[string][]string

// The moments RuleNotes can name: planning starts, a source, Markdown, or UI
// file is opened, files are staged or a diff is read, or a report's path is
// asked for.
const (
	MomentPlanning = "planning"
	MomentSource   = "source"
	MomentMarkdown = "markdown"
	MomentUI       = "ui"
	MomentCommit   = "commit"
	MomentReport   = "report"
)

var moments = []string{MomentPlanning, MomentSource, MomentMarkdown, MomentUI, MomentCommit, MomentReport}

// Noted is whether rule notes bring skill's rules, so no hint to load the
// whole skill is due. Only the kit's own notes count, since an overlay may add
// one file of a skill whose other files still need the hint. The notes go off
// with skills-nudge.
func (c *Config) Noted(skill string) bool {
	return !slices.Contains(c.DisabledRules, "skills-nudge") && slices.ContainsFunc(c.RuleNotes.files(), func(file string) bool {
		return strings.HasPrefix(file, "skills/"+skill+"/") && slices.Contains(c.KitNotes, file)
	})
}

// files is every file n names.
func (n RuleNotes) files() []string { return slices.Concat(slices.Collect(maps.Values(n))...) }

// kitNotes is the files the base files' own rule_notes name. It reads parts
// before an overlay merges in, which grows their lists.
func kitNotes(parts []layer) []string {
	for _, part := range parts {
		var notes RuleNotes
		if node := mappingValue(part.node, "rule_notes"); node != nil && node.Decode(&notes) == nil {
			return notes.files()
		}
	}
	return nil
}

// missingNotes names each file an overlay adds that isn't under root, the
// kit's root. A test holds the kit's own.
func (c *Config) missingNotes(root string) []error {
	var errs []error
	for _, moment := range slices.Sorted(maps.Keys(c.RuleNotes)) {
		for _, file := range c.RuleNotes[moment] {
			if root != "" && !slices.Contains(c.KitNotes, file) && !fsx.IsFile(filepath.Join(root, file)) {
				errs = append(errs, fmt.Errorf("rule_notes: %s names %q, which isn't a file under the kit's root, so it's left out", moment, file))
			}
		}
	}
	return errs
}

// problems names each unknown moment, which would silently send nothing.
func (n RuleNotes) problems() []error {
	var errs []error
	for _, moment := range slices.Sorted(maps.Keys(n)) {
		if !slices.Contains(moments, moment) {
			errs = append(errs, fmt.Errorf("rule_notes: %q is no moment, so its files are never sent; a moment is one of %s", moment, strings.Join(moments, ", ")))
		}
	}
	return errs
}
