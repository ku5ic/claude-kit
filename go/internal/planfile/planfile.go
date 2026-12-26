// Package planfile reads a plan's steps: the checklist
// skills/kit-rules/reference/workflow.md section 3 has a plan end with.
package planfile

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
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
	stepsHeading = lazyre.New(`(?m)^##[ \t]+Steps[ \t\r]*$`)
	nextHeading  = lazyre.New(`(?m)^#{1,2}[ \t]`)

	// heading is a heading's text, and listItem any item of a list.
	heading  = lazyre.New(`^#{1,6}[ \t]+(.*?)[ \t]*#*\s*$`)
	listItem = lazyre.New(`^\s*(?:[-*+]|\d+[.)])[ \t]`)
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
	start, end := section(plan)
	var kept []byte
	for l := range md.Lines(string(plan[start:end])) {
		if isProse(l) {
			kept = append(kept, l.Text...)
		}
	}
	return kept
}

// section is where the part Steps reads starts and ends in plan.
func section(plan []byte) (start, end int) {
	at, found := 0, false
	for l := range md.Lines(string(plan)) {
		switch {
		case !isProse(l): // a # in code is a comment
		case !found && stepsHeading().MatchString(l.Text):
			start, found = at+len(strings.TrimRight(l.Text, "\r\n")), true
		case found && nextHeading().MatchString(l.Text):
			return start, at
		}
		at += len(l.Text)
	}
	return start, len(plan)
}

// Position is where a plan stands: its next step, and how many it has.
type Position struct {
	Heading string // the heading above the step, "" when that's "## Steps"
	Step    string // the step's whole text, its code and nested items too
	Line    int    // where the step starts in the plan, from 1
	N       int    // the step's number, counting every step before it
	Total   int
	Open    int
}

// Next is plan's position at its first open step, by the steps Steps reads.
// It's false when none is open, and Total still counts the ticked ones.
func Next(plan []byte) (Position, bool) {
	start, end := section(plan)
	lines := slices.Collect(md.Lines(string(plan[start:end])))
	first := bytes.Count(plan[:start], []byte("\n")) + 1
	var p Position
	above := ""
	for i, l := range lines {
		if title := headingOf(l); title != "" {
			above = title
		}
		if !isProse(l) || !Step().MatchString(l.Text) {
			continue
		}
		p.Total++
		if !Open().MatchString(l.Text) {
			continue
		}
		if p.Open++; p.Open == 1 {
			p.Heading, p.Step, p.Line, p.N = above, item(lines[i:]), first+i, p.Total
		}
	}
	return p, p.Open > 0
}

// item is the text of the list item lines open with: up to a heading, or to a
// line indented no deeper that starts another item or follows a blank line.
func item(lines []md.Line) string {
	indent := indentOf(lines[0].Text)
	var text strings.Builder
	text.WriteString(lines[0].Text)
	blank := false
	for _, l := range lines[1:] {
		empty := strings.TrimSpace(l.Text) == ""
		if isProse(l) && !empty && indentOf(l.Text) <= indent && (blank || headingOf(l) != "" || listItem().MatchString(l.Text)) {
			break
		}
		text.WriteString(l.Text)
		blank = empty
	}
	return strings.TrimSpace(strings.ReplaceAll(text.String(), "\r\n", "\n"))
}

// isProse is whether l is a line Steps keeps.
func isProse(l md.Line) bool { return l.Kind == md.Prose || l.Kind == md.Front }

// headingOf is l's heading text, "" when l is none.
func headingOf(l md.Line) string {
	if m := heading().FindStringSubmatch(l.Text); m != nil && isProse(l) {
		return m[1]
	}
	return ""
}

// indentOf is how many characters of space line starts with.
func indentOf(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) }

// HasOpenStep is whether the plan at path has an unticked step; false when
// it can't be read.
func HasOpenStep(path string) bool {
	data, err := fsx.ReadRegular(path)
	return err == nil && Open().Match(Steps(data))
}

// OpenPlans is each plan directly in dir that still has an open step, the most
// recently modified first.
func OpenPlans(dir string) []string {
	entries, _ := os.ReadDir(dir)
	mods := map[string]time.Time{}
	var plans []string
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		if path := filepath.Join(dir, entry.Name()); HasOpenStep(path) {
			plans = append(plans, path)
			mods[path] = info.ModTime()
		}
	}
	slices.SortStableFunc(plans, func(a, b string) int { return mods[b].Compare(mods[a]) })
	return plans
}
