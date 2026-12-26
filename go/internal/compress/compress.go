// Package compress finds what makes a text hard to read: packed sentences,
// long blocks, long lists, long stretches with no heading, and waste words that
// pile up. Length alone is never a finding, and neither is anything in code, a
// table, or a quote.
package compress

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
	"github.com/ku5ic/claude-kit/go/internal/slop"
)

// The most a text holds before it's a finding.
const (
	sentenceWords = 25
	sentenceNames = 3 // names and numbers in one sentence
	blockWords    = 60
	listItems     = 7
	headingWords  = 300 // words with no heading or bold line between them
)

// packedMin is the fewest packed sentences that make a text too packed.
const packedMin = 3

// level is how strict a reading is. A text is too packed past one packed
// sentence in share. With mild set, a long block, a long list, a stretch with
// no heading, or waste words are named, and never make a text hard to read by
// themselves.
type level struct {
	share int
	mild  bool
}

// standard is the level a text is read at by default.
const standard = "standard"

// levels are the easy_read values that read a text.
var levels = map[string]level{"light": {4, true}, standard: {5, false}, "strict": {10, false}}

// levelOf is easyRead's level. A value that reads nothing, off, is standard,
// for a text checked by hand.
func levelOf(easyRead string) level {
	if l, ok := levels[easyRead]; ok {
		return l
	}
	return levels[standard]
}

// labelWords is the most words a label such as "Proof:" has. It's no sentence.
const labelWords = 2

// Kind is what a Finding is.
type Kind string

const (
	Packed  Kind = "packed"  // a sentence with too many words, or too many names and numbers
	Block   Kind = "block"   // a paragraph or list item with too many words
	List    Kind = "list"    // a list with too many items at one level
	Heading Kind = "heading" // too many words since the last heading
	Waste   Kind = "waste"   // too many slop.waste words
)

// Finding is one hard-to-read part of a text: the 1-based line it starts on,
// its size in words, or in items for a List, a Packed one's names and numbers,
// and the text it opens with, or for Waste, the words.
type Finding struct {
	Kind  Kind
	Line  int
	Size  int
	Names int
	Text  string
}

// Result is what Check found, in line order, and how many sentences it read.
type Result struct {
	Findings  []Finding
	Sentences int
}

// Form is how a text reaches its reader.
type Form int

const (
	Doc    Form = iota // a document, whose wrapped lines join
	Topped             // a document that opens with a short top
	Post               // a post, each of whose lines shows by itself
)

// Causes is what makes a Markdown text hard to read by cfg's easy_read, and none
// when it's easy. What's wrong with a Topped one's short top comes first.
func Causes(cfg *config.Config, text string, form Form) []Finding {
	return read(cfg, text, form).causes(levelOf(cfg.Reading()))
}

// read is check, with the waste words that pile up last, and what's wrong with
// a Topped text's short top first.
func read(cfg *config.Config, text string, form Form) Result {
	r := check(text, form)
	if waste := slop.Waste(cfg, shown(text)); len(waste) > 0 {
		r.Findings = append(r.Findings, wasteFinding(waste))
	}
	if form == Topped {
		r.Findings = append(CheckTop(text), r.Findings...)
	}
	return r
}

// shown is slop.Prose of text without what a comment hides.
func shown(text string) []slop.Segment {
	lines := linesOf(text)
	return slices.DeleteFunc(slop.Prose(text), func(s slop.Segment) bool { return lines[s.Line-1].kind == hiddenLine })
}

// wasteFinding is one finding for a text's waste words, which only count
// together, each named once.
func wasteFinding(hits []slop.Hit) Finding {
	var named []string
	for _, h := range hits {
		if w := strconv.Quote(strings.ToLower(h.Match)); !slices.Contains(named, w) {
			named = append(named, w)
		}
	}
	return Finding{Kind: Waste, Line: hits[0].Line, Size: len(hits), Text: strings.Join(named, ", ")}
}

// causes is each finding when r is hard to read at l, a packed sentence only
// when enough of them are.
func (r Result) causes(l level) []Finding {
	if r.tooPacked(l) {
		return r.Findings
	}
	if l.mild && !slices.ContainsFunc(r.Findings, func(f Finding) bool { return f.Kind == Top }) {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(r.Findings), func(f Finding) bool { return f.Kind == Packed })
}

// tooPacked is whether enough of the sentences are packed for l.
func (r Result) tooPacked(l level) bool {
	packed := r.packed()
	return packed >= packedMin && packed*l.share > r.Sentences
}

func (r Result) packed() int {
	n := 0
	for _, f := range r.Findings {
		if f.Kind == Packed {
			n++
		}
	}
	return n
}

// String is what f says is wrong, on one line.
func (f Finding) String() string {
	switch f.Kind {
	case Packed:
		if f.Names > sentenceNames {
			return fmt.Sprintf("packed sentence, %d words with %d names and numbers: %q", f.Size, f.Names, f.Text)
		}
		return fmt.Sprintf("packed sentence, %d words: %q", f.Size, f.Text)
	case Block:
		return fmt.Sprintf("long block, %d words: %q", f.Size, f.Text)
	case List:
		return fmt.Sprintf("long list, %d items: %q", f.Size, f.Text)
	case Heading:
		return fmt.Sprintf("no heading for %d words", f.Size)
	case Waste:
		return fmt.Sprintf("%d waste words from here on: %s", f.Size, f.Text)
	}
	return f.Text
}

var (
	headingLine = lazyre.New(`^ {0,3}#{1,6}(?:[ \t]|$)`)
	// boldLine is one bold span and nothing else. Indented, it belongs to a
	// list item.
	boldLine = lazyre.New(`^(?:\*\*(?:[^*]|\*[^*])+\*{2,3}|__(?:[^_]|_[^_])+__)[:.]?$`)
	// A chat post's list opens each item with a bullet character.
	listItem = lazyre.New(`^([ \t]*)([` + bullets + `]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?(?:\d{1,9}[.)][ \t]+)?`)
	// noProse is a quote or a rule.
	noProse = lazyre.New(`^[ \t]*(?:>|(?:(?:-[ \t]*){3,}|(?:\*[ \t]*){3,}|(?:_[ \t]*){3,})$)`)
)

// bullets are the characters that open an unnumbered item, for a character
// class too, so the hyphen comes first.
const bullets = "-*+\u2022\u25e6\u25aa"

// check finds what's hard to read in a Markdown text.
func check(text string, form Form) Result {
	r := reader{stretch: 1, breaks: form == Post}
	for _, l := range linesOf(text) {
		r.line = l.n
		r.read(l.text, l.kind)
	}
	r.endStretch(r.line + 1)
	slices.SortStableFunc(r.Findings, func(a, b Finding) int { return a.Line - b.Line })
	return r.Result
}

// reader holds what check has open at a line: the block, the lists around it,
// outermost first, and the stretch since the last heading.
type reader struct {
	Result
	line   int
	breaks bool // each line is its own block

	block   []string
	blockAt int
	blank   bool // the line before was blank

	lists []openList

	stretch      int // the line the stretch starts on
	stretchWords int
}

// openList is a list still open: its items' indent, whether they're numbered,
// the line it starts on with the text there, and its items so far.
type openList struct {
	indent   int
	numbered bool
	at       int
	text     string
	items    int
}

func (r *reader) read(line string, kind lineKind) {
	item := listItem().FindStringSubmatch(line)
	switch {
	case kind == codeLine:
		r.endBlock()
	case kind != proseLine:
		r.endBlock()
		r.endLists(indentOf(line))
	case line == "":
		r.endBlock()
		r.blank = true
		return
	case headingLine().MatchString(line):
		r.endStretch(r.line)
	case (len(r.block) == 0 || r.breaks) && boldLine().MatchString(line):
		r.endStretch(r.line)
		// Still a sentence, so a long one can't hide in bold.
		r.open(line)
		r.endBlock()
		r.stretchWords = 0
	case noProse().MatchString(line):
		r.endBlock()
		r.endLists(indentOf(line))
	case item != nil:
		r.endBlock()
		r.addItem(len(item[1]), item[2], line)
		r.open(line[len(item[0]):])
	default:
		if r.blank {
			r.endLists(indentOf(line))
		}
		if r.breaks {
			r.endBlock()
		}
		r.open(line)
	}
	r.blank = false
}

// open adds text to the open block, or starts one.
func (r *reader) open(text string) {
	if len(r.block) == 0 {
		r.blockAt = r.line
	}
	r.block = append(r.block, strings.TrimSpace(text))
}

// addItem counts an item in the list at its indent, after ending each list
// deeper than it and one whose marker is of the other kind.
func (r *reader) addItem(indent int, marker, line string) {
	numbered := !strings.Contains(bullets, marker)
	r.endLists(indent + 1)
	if n := len(r.lists); n > 0 && r.lists[n-1].indent == indent && r.lists[n-1].numbered != numbered {
		r.endLists(indent)
	}
	if n := len(r.lists); n == 0 || r.lists[n-1].indent < indent {
		r.lists = append(r.lists, openList{indent: indent, numbered: numbered, at: r.line, text: line})
	}
	r.lists[len(r.lists)-1].items++
}

// endLists ends each open list indented by indent or more.
func (r *reader) endLists(indent int) {
	for n := len(r.lists); n > 0 && r.lists[n-1].indent >= indent; n = len(r.lists) {
		if l := r.lists[n-1]; l.items > listItems {
			r.add(List, l.at, l.items, l.text)
		}
		r.lists = r.lists[:n-1]
	}
}

// endStretch ends the block, the lists, and the stretch open before a heading
// on line next, or before the text's end.
func (r *reader) endStretch(next int) {
	r.endBlock()
	r.endLists(0)
	if r.stretchWords > headingWords {
		r.add(Heading, r.stretch, r.stretchWords, "")
	}
	r.stretch, r.stretchWords = next, 0
}

// endBlock measures the open block, each of its sentences on its own.
func (r *reader) endBlock() {
	if len(r.block) == 0 {
		return
	}
	text := strings.Join(r.block, " ")
	r.block = nil
	total := 0
	for _, s := range sentences(text) {
		words, names := measure(s)
		total += words
		if words > labelWords {
			r.Sentences++
		}
		if words > sentenceWords || names > sentenceNames {
			r.Findings = append(r.Findings, Finding{Packed, r.blockAt, words, names, clip(s)})
		}
	}
	if total > blockWords {
		r.add(Block, r.blockAt, total, text)
	}
	r.stretchWords += total
}

func (r *reader) add(kind Kind, line, size int, text string) {
	r.Findings = append(r.Findings, Finding{Kind: kind, Line: line, Size: size, Text: clip(text)})
}

// shownChars is how much of a finding's text is kept.
const shownChars = 60

func clip(s string) string {
	s = strings.TrimSpace(s)
	if runes := []rune(s); len(runes) > shownChars {
		return strings.TrimSpace(string(runes[:shownChars])) + "..."
	}
	return s
}

// indentOf is how many characters of space line starts with.
func indentOf(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) }

var (
	// name is a code span, a link (its text and target), a URL, a file:line,
	// or a path: one that ends in a file's extension, or that opens with ~/,
	// ./, ../, or /.
	name = lazyre.New("``.+?``|`[^`]+`" +
		`|\[([^\]]*)\]\(([^)]*)\)|(https?://[^\s)]+)` +
		`|((?:~?/)?(?:[\w.-]+/)*[\w-]+\.[A-Za-z]\w*:\d+(?:-\d+)?)` +
		`|((?:[\w.-]+/)+[\w.-]*\.[A-Za-z]\w*\b` +
		`|(?:^|\B)(?:~|\.{1,2})?/[\w.-]+(?:/[\w.-]+)*)`)

	sentenceEnd = lazyre.New(`[.!?][)"'*_\x{201D}]*\s+`)
	abbreviated = lazyre.New(`(?i)(?:^|[\s(])(?:e\.g|i\.e|vs|cf|approx|dr|mr|mrs)\.$`)
	word        = lazyre.New(`[\p{L}\p{N}]`)
	digit       = lazyre.New(`\p{N}`)
)

// abbreviationBytes holds the longest of abbreviated, "approx.", with the
// character before it.
const abbreviationBytes = len(" approx.")

// sentences splits a block after each full stop, question mark, or exclamation
// mark that a space follows. One inside a name, or after an abbreviation that
// can't end a sentence, doesn't split.
func sentences(block string) []string {
	names := name().FindAllStringIndex(block, -1)
	var out []string
	start := 0
	for _, end := range sentenceEnd().FindAllStringIndex(block, -1) {
		// Both are in order, so a name that ends before this stop is done with.
		for len(names) > 0 && names[0][1]-1 <= end[0] {
			names = names[1:]
		}
		inName := len(names) > 0 && names[0][0] <= end[0]
		if inName || abbreviated().MatchString(block[max(start, end[0]+1-abbreviationBytes):end[0]+1]) {
			continue
		}
		out = append(out, block[start:end[1]])
		start = end[1]
	}
	if start < len(block) {
		out = append(out, block[start:])
	}
	return out
}

// mark stands in for a name while a sentence is counted.
const mark = "\uE000"

// measure is how many words s has, and how many names and numbers. A name is
// one word, a link as many as its text has.
func measure(s string) (words, names int) {
	masked := replaceNames(s)
	names = strings.Count(masked, mark)
	for field := range strings.FieldsSeq(masked) {
		named := strings.Contains(field, mark)
		if named || word().MatchString(field) {
			words++
		}
		if !named && digit().MatchString(field) {
			names++
		}
	}
	return words, names
}

// replaceNames is s with a mark for each name, and a plain word for each
// further word of a link's text.
func replaceNames(s string) string {
	return name().ReplaceAllStringFunc(s, func(m string) string {
		linkText := name().FindStringSubmatch(m)[1]
		return mark + strings.Repeat(" w", max(len(strings.Fields(linkText))-1, 0))
	})
}
