// Package planfile reads a plan's steps: the checklist
// skills/kit-rules/reference/workflow.md section 3 has a plan end with.
package planfile

import (
	"bytes"
	"slices"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
	"github.com/ku5ic/claude-kit/go/internal/md"
)

var (
	// Step matches a checklist item, Open an unticked one, and Done a ticked one.
	Step = lazyre.New(`(?m)^\s*[-*] \[[ xX]\]`)
	Open = lazyre.New(`(?m)^\s*[-*] \[ \]`)
	Done = lazyre.New(`(?m)^\s*[-*] \[[xX]\]`)

	// emptyBox matches an unticked box anywhere, box any brackets that open a
	// list item or a table cell: what they hold, and what follows them.
	emptyBox = lazyre.New(`\[[ \t]+\]|\x{2610}`)
	box      = lazyre.New(`(?m)(?:^[\s>]*(?:(?:[-*+]|\d+[.)])[ \t]+)+|\|[ \t]*)[*_~]*\[([^\]\n]*)\]([(\[]?)`)

	// stepsHeading opens that list; the next heading at its level or above ends it.
	stepsHeading = lazyre.New(`(?m)^##[ \t]+Steps[ \t]*$`)
	nextHeading  = lazyre.New(`(?m)^#{1,2}[ \t]`)
)

// Unfinished is whether plan has an unticked box anywhere, its examples and
// the sections past its steps included. A plan is deleted on the answer, so
// any box but [x] and [X] counts, [WIP] too. A link's brackets are no box.
func Unfinished(plan []byte) bool {
	return emptyBox().Match(plan) || slices.ContainsFunc(box().FindAllSubmatch(plan, -1), func(m [][]byte) bool {
		return len(m[2]) == 0 && !bytes.EqualFold(m[1], []byte("x"))
	})
}

// Steps is the part of a plan its steps are read from: the "## Steps"
// section, else the whole plan, minus fenced code, whose checkboxes are
// examples rather than steps.
func Steps(plan []byte) []byte {
	if loc := stepsHeading().FindIndex(plan); loc != nil {
		plan = plan[loc[1]:]
		if next := nextHeading().FindIndex(plan); next != nil {
			plan = plan[:next[0]]
		}
	}
	var kept []byte
	for l := range md.Lines(string(plan)) {
		if l.Kind == md.Prose || l.Kind == md.Front {
			kept = append(kept, l.Text...)
		}
	}
	return kept
}
