package compress

import (
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// Top is the Kind of what's wrong with a short top.
const Top Kind = "top"

// TopLabels are the parts of a short top, in order. A part with nothing to say
// holds "none", so a gap shows.
var TopLabels = []string{"Result", "Decide", "Risks", "Numbers"}

var (
	// topLabel is a line opening with a label, in a list or not. Bold sets a
	// label off by itself, and a plain one needs its colon.
	topLabel = lazyre.New(`^[ \t]*(?:[-*+][ \t]+)?(?:(Result|Decide|Risks|Numbers):|\*\*(Result|Decide|Risks|Numbers)[:.]?\*\*)(.*)$`)
	// topHeading is a heading that is a label, or that has text after its colon.
	topHeading = lazyre.New(`^ {0,3}#+[ \t]+(?:\*\*)?(Result|Decide|Risks|Numbers)(?:\*\*)?(?:[:.](.*))?$`)
)

// topPart is one label's place in a top, and whether it says anything.
type topPart struct {
	label  string
	line   int
	filled bool
}

// CheckTop finds what's wrong with a text's short top, the four TopLabels
// under its first heading. A title comes before that heading, and the labels
// may follow the title directly. It finds nothing in a good top.
func CheckTop(text string) []Finding {
	parts := topParts(text)
	if len(parts) == 0 {
		return []Finding{{Kind: Top, Line: 1, Text: "no short top"}}
	}
	var out []Finding
	last := 0
	for i, p := range parts {
		place := slices.Index(TopLabels, p.label)
		if i > 0 && place < last {
			out = append(out, Finding{Kind: Top, Line: p.line, Text: p.label + " comes after " + TopLabels[last]})
		}
		last = max(last, place)
		if !p.filled {
			out = append(out, Finding{Kind: Top, Line: p.line, Text: p.label + " is empty"})
		}
	}
	for _, label := range TopLabels {
		if !slices.ContainsFunc(parts, func(p topPart) bool { return p.label == label }) {
			out = append(out, Finding{Kind: Top, Line: 1, Text: "no " + label})
		}
	}
	return out
}

// topParts is each label in the first section of text, the first of each. What
// follows a label, up to the next label or heading, fills it. A label that is
// itself a heading opens the top or carries it on.
func topParts(text string) []topPart {
	var parts []topPart
	var at section
	for _, l := range linesOf(text) {
		line := l.text
		if l.kind == codeLine || l.kind == hiddenLine {
			continue
		}
		label, rest := labelOf(line)
		isNew := label != "" && !slices.ContainsFunc(parts, func(p topPart) bool { return p.label == label })
		if headingLine().MatchString(line) {
			if !at.enter(line, isNew, len(parts) > 0) {
				break
			}
			if !isNew {
				continue
			}
		}
		if isNew {
			parts = append(parts, topPart{label: label, line: l.n})
		} else {
			rest = line
		}
		if len(parts) > 0 && word().MatchString(rest) {
			parts[len(parts)-1].filled = true
		}
	}
	return parts
}

// section is where a text's reader is: the headings passed, whether the first
// was a title, and the last one's level.
type section struct {
	headings int
	titled   bool
	level    int
}

// enter passes a heading, and reports whether the top can hold what follows
// it. The top is in the first section, and a label's own heading opens it
// there, or carries on one already open.
func (s *section) enter(heading string, isLabel, open bool) bool {
	s.headings++
	level := strings.Count(strings.Fields(heading)[0], "#")
	deeper := level > s.level
	s.level = level
	if s.headings == 1 {
		s.titled = level == 1
	}
	first := s.headings == 1 || s.titled && s.headings == 2
	if isLabel {
		return open || first || deeper
	}
	return first && !open
}

// labelOf is the label line opens with, as a heading or not, and what the line
// says after it. The label is empty when there's none.
func labelOf(line string) (label, rest string) {
	if m := topHeading().FindStringSubmatch(line); m != nil {
		return m[1], m[2]
	}
	if m := topLabel().FindStringSubmatch(line); m != nil {
		return m[1] + m[2], m[3]
	}
	return "", ""
}
