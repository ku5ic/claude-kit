package compress

import (
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
	"github.com/ku5ic/claude-kit/go/internal/md"
)

// lineKind is what a line is to a reader.
type lineKind int

const (
	proseLine  lineKind = iota
	tableLine           // a table's row, with or without its outer pipes
	hiddenLine          // an HTML comment, which a rendered text doesn't show
	codeLine            // a code block or frontmatter
)

// textLine is a line without its line ending, and its 1-based number.
type textLine struct {
	n    int
	text string
	kind lineKind
}

var (
	pipeRow = lazyre.New(`^[ \t]*\|`)
	// delimiterRow is the row under a table's header, by GitHub's rule.
	delimiterRow = lazyre.New(`^[ \t]*\|?[ \t]*:?-+:?[ \t]*(?:\|[ \t]*:?-+:?[ \t]*)+\|?[ \t]*$`)
	commentLine  = lazyre.New(`^[ \t]*<!--.*-->[ \t]*$`)
	// commentOpen starts a comment that a later line closes. One inside a line
	// may be a code span that only names it.
	commentOpen = lazyre.New(`^[ \t]*<!--`)
)

const commentEnd = "-->"

// linesOf is each line of a Markdown text. A comment never closed hides the
// rest, as it does once rendered.
func linesOf(text string) []textLine {
	var out []textLine
	inComment, inTable := false, false
	for l := range md.Lines(text) {
		line := textLine{len(out) + 1, strings.TrimRight(l.Text, " \t\r\n"), codeLine}
		switch {
		case inComment:
			line.kind = hiddenLine
			inComment = !strings.Contains(line.text, commentEnd)
		case l.Kind != md.Prose:
		case commentLine().MatchString(line.text):
			line.kind = hiddenLine
		case commentOpen().MatchString(line.text) && !strings.Contains(line.text, commentEnd):
			line.kind = hiddenLine
			inComment = true
		case pipeRow().MatchString(line.text), inTable && strings.Contains(line.text, "|"):
			line.kind = tableLine
		case delimiterRow().MatchString(line.text) && len(out) > 0 && isHeader(out[len(out)-1]):
			line.kind, out[len(out)-1].kind = tableLine, tableLine
		default:
			line.kind = proseLine
		}
		inTable = line.kind == tableLine
		out = append(out, line)
	}
	return out
}

// isHeader is whether a delimiter row under l makes it a table's header.
func isHeader(l textLine) bool { return l.kind == proseLine && strings.Contains(l.text, "|") }
