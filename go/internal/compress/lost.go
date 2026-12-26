package compress

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// The kinds of Fact. A place is a file:line.
const (
	number = "number"
	code   = "code"
	link   = "link"
	place  = "place"
	path   = "path"
)

// Fact is something a rewrite has to keep, and the line it was on.
type Fact struct {
	Kind, Text string
	Line       int
}

// Lost is each number, code span, link, file:line, and path in before that
// after lacks, once each. Anywhere in after counts, a code block or a list of
// what was left out too. What before holds in a code block is no fact.
// shortcut: a number is known by its value, so one of two equal numbers can go
// unseen; telling them apart takes the words around each.
func Lost(before, after string) []Fact {
	held := holds(after)
	var lost []Fact
	seen := map[string]bool{}
	for _, p := range paragraphs(before) {
		for _, f := range append(namesIn(p), numbersIn(p)...) {
			if key := f.Kind + " " + f.Text; !seen[key] && !held(f) {
				lost = append(lost, f)
				seen[key] = true
			}
		}
	}
	slices.SortStableFunc(lost, func(a, b Fact) int { return a.Line - b.Line })
	return lost
}

// holds reports whether text has a fact: a number by its value, in digits or
// as a word, and anything else as it's written.
func holds(text string) func(Fact) bool {
	numbers := map[string]bool{}
	// A unit written out may be joined on, as in 30mins.
	for _, n := range digitsIn(text, len(text)) {
		numbers[n.value] = true
	}
	for _, w := range numberWord().FindAllString(text, -1) {
		numbers[numberWords[strings.ToLower(w)]] = true
	}
	flat := oneLine(text)
	return func(f Fact) bool {
		if f.Kind == number {
			return numbers[f.Text]
		}
		return containsWhole(flat, f.Text)
	}
}

// paragraph is lines of prose that belong together, from line on.
type paragraph struct {
	line int
	text string
}

// lineAt is the line of p.text's byte at.
func (p paragraph) lineAt(at int) int { return p.line + strings.Count(p.text[:at], "\n") }

// numberedHeading is a heading's marks and the number of its place, "3." or
// "3.1)". A bare number may be a count.
var numberedHeading = lazyre.New(`^ {0,3}#{1,6}[ \t]+\d{1,9}(?:\.\d{1,9})*[.)][ \t]+`)

// paragraphs is what a reader sees of text outside its code, tables, headings,
// and quotes included. A list item or a numbered heading starts one, without
// its marker, whose number is no fact.
func paragraphs(text string) []paragraph {
	var out []paragraph
	open := false
	for _, l := range linesOf(text) {
		if l.kind == codeLine || l.kind == hiddenLine || l.text == "" {
			open = false
			continue
		}
		marker := listItem().FindString(l.text) + numberedHeading().FindString(l.text)
		if open && marker == "" {
			out[len(out)-1].text += "\n" + l.text
			continue
		}
		out = append(out, paragraph{l.n, l.text[len(marker):]})
		open = true
	}
	return out
}

// namesIn is each fact in p that name matches.
func namesIn(p paragraph) []Fact {
	var out []Fact
	for _, at := range name().FindAllStringIndex(p.text, -1) {
		line := p.lineAt(at[0])
		m := name().FindStringSubmatch(p.text[at[0]:at[1]])
		linkText, target, url, fileLine, file := m[1], m[2], m[3], m[4], m[5]
		switch {
		case target != "":
			// An anchor points into the text itself.
			if to := strings.Fields(target); len(to) > 0 && !strings.HasPrefix(to[0], "#") {
				out = append(out, Fact{link, to[0], line})
			}
			out = append(out, namesIn(paragraph{line, linkText})...)
		case url != "":
			out = append(out, Fact{link, trimEnd(url), line})
		case fileLine != "":
			out = append(out, Fact{place, fileLine, line})
		case isClosingTag(p.text, at):
		case file != "":
			out = append(out, Fact{path, trimEnd(file), line})
		case strings.HasPrefix(m[0], "`"):
			out = append(out, Fact{code, oneLine(strings.Trim(m[0], "`")), line})
		}
	}
	return out
}

// isClosingTag is whether the name at of text is the /details of a closing
// </details>, and no path in angle brackets.
func isClosingTag(text string, at []int) bool {
	tag, isRooted := strings.CutPrefix(text[at[0]:at[1]], "/")
	return isRooted && !strings.Contains(tag, "/") && strings.HasSuffix(text[:at[0]], "<") && strings.HasPrefix(text[at[1]:], ">")
}

// numbersIn is each number in p outside its names.
func numbersIn(p paragraph) []Fact {
	masked := name().ReplaceAllStringFunc(p.text, func(m string) string {
		return strings.Repeat(" ", len(m)-strings.Count(m, "\n")) + strings.Repeat("\n", strings.Count(m, "\n"))
	})
	found := digitsIn(masked, unitLetters)
	out := make([]Fact, len(found))
	for i, n := range found {
		out[i] = Fact{number, n.value, p.lineAt(n.at)}
	}
	return out
}

var (
	// digits is a date, a number with commas in its thousands, or any other
	// number, a version or a time whole.
	digits = lazyre.New(`\d{4}-\d{2}-\d{2}|\d+(?:,\d{3})+(?:\.\d+)?|\d+(?:[.:]\d+)*`)

	numberWord  = lazyre.New(`(?i)\b(?:zero|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve)\b`)
	numberWords = map[string]string{"zero": "0", "one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6",
		"seven": "7", "eight": "8", "nine": "9", "ten": "10", "eleven": "11", "twelve": "12"}
)

type numberAt struct {
	at    int
	value string
}

// digitsIn is each number in text, without the commas in its thousands. Digits
// inside a word or a hash are no number, nor are ones with a unit of more than
// maxUnit letters against them.
func digitsIn(text string, maxUnit int) []numberAt {
	var out []numberAt
	for _, m := range digits().FindAllStringIndex(text, -1) {
		if standsAlone(text, m[0], m[1], maxUnit) {
			out = append(out, numberAt{m[0], strings.ReplaceAll(text[m[0]:m[1]], ",", "")})
		}
	}
	return out
}

// unitLetters is the most letters a unit written against its number has.
const unitLetters = 3

// standsAlone reports whether the digits at text[from:to] are a number: only a
// v right before them, only a unit of maxUnit letters or fewer right after.
func standsAlone(text string, from, to, maxUnit int) bool {
	head := text[:from]
	if version := strings.TrimSuffix(head, "v"); version != head && !endsInWord(version) {
		head = version
	}
	tail := text[to:]
	unit := strings.TrimLeftFunc(tail, unicode.IsLetter)
	return !endsInWord(head) && !startsWithWord(unit) && utf8.RuneCountInString(tail[:len(tail)-len(unit)]) <= maxUnit
}

// containsWhole reports whether text has part where no letter or digit runs on
// from either end that is one.
func containsWhole(text, part string) bool {
	for from := 0; ; {
		i := strings.Index(text[from:], part)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(part)
		runsOn := startsWithWord(part) && endsInWord(text[:start]) || endsInWord(part) && startsWithWord(text[end:])
		if !runsOn {
			return true
		}
		from = start + 1
	}
}

func startsWithWord(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return isWord(r)
}

func endsInWord(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return isWord(r)
}

func isWord(r rune) bool {
	return r == '_' || r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

// oneLine is s with each run of space as one.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// trimEnd is a path or URL without the punctuation of the sentence around it.
func trimEnd(s string) string { return strings.TrimRight(s, `.,;:!?>*_"'`) }

// Change is how often a word stands in a text before and after a rewrite.
type Change struct {
	Word          string
	Before, After int
}

// String is c on one line.
func (c Change) String() string {
	return fmt.Sprintf("%q stood %d time(s), and now %d", c.Word, c.Before, c.After)
}

// limitWord is a word that narrows a claim, on its own or as the end of one.
var limitWord = lazyre.New(`(?i)\b(?:(not|only|never)|can(not)|\w*n['\x{2019}]t)\b`)

// Limits is each word that narrows a claim, not, only, or never, whose count a
// rewrite changed. "n't" counts as not. A changed count isn't a lost fact,
// since a rewrite can say the same without the word.
func Limits(before, after string) []Change {
	was, is := limits(before), limits(after)
	var out []Change
	for _, w := range []string{"not", "only", "never"} {
		if was[w] != is[w] {
			out = append(out, Change{w, was[w], is[w]})
		}
	}
	return out
}

func limits(text string) map[string]int {
	count := map[string]int{}
	for _, p := range paragraphs(text) {
		for _, m := range limitWord().FindAllStringSubmatch(name().ReplaceAllString(p.text, " "), -1) {
			word := strings.ToLower(m[1])
			if word == "" {
				word = "not" // cannot, or n't
			}
			count[word]++
		}
	}
	return count
}
