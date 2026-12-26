package compress

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/config"
)

// words is n plain words, a sentence with no end.
func words(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }

// items is n list items, each opened by marker.
func items(marker string, n int) string { return strings.Repeat(marker+"one more entry\n", n) }

// around is 200 plain words, line on its own, and 200 more.
func around(line string) string {
	part := strings.Repeat(words(20)+".\n\n", 10)
	return part + line + "\n\n" + part
}

// found is each finding as "kind line size".
func found(r Result) []string {
	var out []string
	for _, f := range r.Findings {
		out = append(out, fmt.Sprintf("%s %d %d", f.Kind, f.Line, f.Size))
	}
	return out
}

func TestCheckFindsWhatIsHardToRead(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		text string
		want []string
	}{
		"empty":       {"", nil},
		"blank lines": {"\n \n\t\n", nil},

		"25 words":                               {words(25) + ".", nil},
		"26 words":                               {words(26) + ".", []string{"packed 1 26"}},
		"two sentences of 20 words":              {words(20) + ". " + words(20) + ".", nil},
		"a long sentence wrapped over two lines": {"Short one here.\n" + words(13) + "\n" + words(13) + ".", []string{"packed 1 26"}},
		"a long list item":                       {"- [ ] 3. " + words(26), []string{"packed 1 26"}},
		"e.g. doesn't end a sentence":            {words(13) + ", e.g. " + words(12) + ".", []string{"packed 1 26"}},
		"no. ends a sentence":                    {words(20) + " no. " + words(20) + ".", nil},
		"a path ends a sentence":                 {words(20) + " /etc/hosts. " + words(20) + ".", nil},
		"a version doesn't end a sentence":       {words(20) + " Go 1.27.5 " + words(4) + ".", []string{"packed 1 26"}},
		"a sentence may open in lower case":      {words(20) + ". npm " + words(19) + ".", nil},
		"a full stop inside code":                {words(13) + " `a. b` " + words(12) + ".", []string{"packed 1 26"}},
		"a code span is one word":                {words(24) + " `git commit -q -m x`.", nil},
		"a link counts its text, not its target": {words(23) + " [two words](https://example.com/a).", nil},

		"three names and numbers":              {"Run `a` and `b` 3 times.", nil},
		"four names and numbers":               {"Run `a` and `b` 3 times in 5 minutes.", []string{"packed 1 9"}},
		"a date and a version are one each":    {"On 2026-12-24 we shipped 0.15.0 with `kit`.", nil},
		"a number in a link's text":            {"See [ADR 19](docs/adr/0019.md) and [ADR 2](docs/adr/0002.md) for 3 more.", nil},
		"bare paths and a file:line are names": {"Both go/a/b.go and ~/x and size.go:148 and /etc/hosts changed.", []string{"packed 1 9"}},
		"a slash between words is no path":     {"The read/write and and/or and on/off and in/out cases pass.", nil},

		"a block of 60 words":              {strings.Repeat(words(20)+". ", 3), nil},
		"a block of 61 words":              {strings.Repeat(words(20)+". ", 3) + "More.", []string{"block 1 61"}},
		"a wrapped block":                  {"Intro line here.\n\n" + strings.Repeat(words(20)+".\n", 3) + "More.", []string{"block 3 61"}},
		"a blank line splits a block":      {strings.Repeat(words(20)+". ", 2) + "\n\n" + strings.Repeat(words(20)+". ", 2), nil},
		"nested items are their own block": {"- " + words(20) + ". " + words(20) + ".\n  - " + words(20) + ". " + words(20) + ".", nil},
		"a second paragraph in an item":    {"- " + words(20) + ". " + words(20) + ".\n\n  " + words(20) + ". " + words(20) + ".", nil},

		"7 items":                                {items("- ", 7), nil},
		"8 items":                                {"Intro line here.\n\n" + items("- ", 8), []string{"list 3 8"}},
		"8 numbered items":                       {items("1. ", 8), []string{"list 1 8"}},
		"8 steps with checkboxes":                {items("- [ ] 1. ", 8), []string{"list 1 8"}},
		"8 items over blank lines":               {strings.Repeat("- one more entry\n\n", 8), []string{"list 1 8"}},
		"8 items under two headings":             {items("- ", 4) + "\n## Then\n\n" + items("- ", 4), nil},
		"a paragraph ends a list":                {items("- ", 4) + "\nThen these follow.\n\n" + items("- ", 4), nil},
		"bullets, then numbers":                  {items("- ", 4) + items("1. ", 4), nil},
		"a nested list counts apart":             {items("- ", 4) + items("  - ", 4) + items("- ", 3), nil},
		"8 nested items":                         {"- one more entry\n" + items("  - ", 8), []string{"list 2 8"}},
		"8 items with nested ones between":       {strings.Repeat("- one more entry\n  - a nested entry\n", 8), []string{"list 1 8"}},
		"a code block between steps":             {items("1. ", 4) + "\n```sh\nls\n```\n\n" + items("1. ", 4), []string{"list 1 8"}},
		"a rule or bold text is no list":         {strings.Repeat("**Bold** words open this.\n\n---\n\n", 9), nil},
		"a nested list after each item is apart": {strings.Repeat("- one more entry\n"+items("  - ", 3), 4), nil},

		"300 words under a heading":     {"# Title\n\n" + strings.Repeat(words(20)+".\n\n", 15), nil},
		"301 words under a heading":     {"# Title\n\n" + strings.Repeat(words(20)+".\n\n", 15) + "More.", []string{"heading 1 301"}},
		"301 words with no heading":     {strings.Repeat(words(20)+".\n\n", 15) + "More.", []string{"heading 1 301"}},
		"a heading splits the words":    {strings.Repeat(words(20)+".\n\n", 10) + "## Then\n\n" + strings.Repeat(words(20)+".\n\n", 10), nil},
		"the first of two is too long":  {"# A\n\n" + strings.Repeat(words(20)+".\n\n", 16) + "# B\n\nShort one here.", []string{"heading 1 320"}},
		"a # with no space is no title": {strings.Repeat(words(20)+".\n\n", 15) + "#tag\n", []string{"heading 1 301"}},

		"a bold line splits the words":         {around("**Then**"), nil},
		"a bold line with its colon inside":    {around("**Then:**"), nil},
		"a bold line with its colon outside":   {around("**Then**:"), nil},
		"a bold line in underscores":           {around("__Then__"), nil},
		"a bold line with italics in it":       {around("**Then *this* one**"), nil},
		"a bold and italic line":               {around("***Then***"), nil},
		"a bold line right above its text":     {strings.Repeat(words(20)+".\n\n", 10) + "**Then**\n" + strings.Repeat(words(20)+".\n\n", 10), nil},
		"a bold line's words aren't counted":   {"**The next part**\n\n" + strings.Repeat(words(20)+".\n\n", 15), nil},
		"a long bold line is still a sentence": {"**" + words(26) + ".**", []string{"packed 1 26"}},
		"bold that opens a line":               {around("**Then** this."), []string{"heading 1 402"}},
		"bold that ends a line":                {around("This **then**"), []string{"heading 1 402"}},
		"two bold parts on a line":             {around("**Then** and **this**"), []string{"heading 1 403"}},
		"an italic line":                       {around("*Then*"), []string{"heading 1 401"}},
		"a bold list item":                     {around("- **Then**"), []string{"heading 1 401"}},
		"a bold line inside a list item":       {"- one more entry\n\n  **Then**\n\n" + items("- ", 7), []string{"list 1 8"}},
		"a bold line ends a list":              {items("- ", 4) + "\n**Then**\n\n" + items("- ", 4), nil},
		"a bold line in a code block":          {around("```text\n**Then**\n```"), []string{"heading 1 400"}},
		"a bold line inside a paragraph":       {strings.Repeat(words(20)+".\n\n", 15) + "Some more\n**bold words**\nend here.", []string{"heading 1 306"}},

		"frontmatter":             {"---\nname: " + words(70) + "\n---\nShort one here.", nil},
		"code":                    {"```text\n" + words(400) + "\n```\n", nil},
		"a table":                 {"| a | b |\n| --- | --- |\n" + strings.Repeat("| "+words(40)+" | `a` 1 2 3 |\n", 10), nil},
		"a quote":                 {"> " + words(400), nil},
		"a comment":               {"<!-- " + words(400) + " -->", nil},
		"a comment over lines":    {"Short one here.\n\n<!--\n" + words(40) + "\n\n" + items("- ", 8) + "-->\n\n" + words(26) + ".", []string{"packed 16 26"}},
		"a comment never closed":  {"Short one here.\n\n<!-- what changed\n" + words(400), nil},
		"a comment named in code": {"Put `<!--` first.\n\n" + words(26) + ".", []string{"packed 3 26"}},
		"a table with no outer pipes": {"Name | Count\n--- | ---:\n" + strings.Repeat(words(40)+" | 4\n", 3) + "\n" + words(26) + ".",
			[]string{"packed 7 26"}},
		"a pipe with no table":   {words(13) + " | " + words(13) + ".", []string{"packed 1 26"}},
		"8 bullet characters":    {items("\u2022 ", 8), []string{"list 1 8"}},
		"windows line endings":   {"- " + words(3) + "\r\n" + strings.Repeat("- one more\r\n", 7), []string{"list 1 8"}},
		"no newline at the end":  {"# A\n- " + words(26), []string{"packed 2 26"}},
		"findings in line order": {items("- ", 8) + "\n" + words(26) + ".", []string{"list 1 8", "packed 10 26"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := found(check(tt.text, Doc)); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A post shows each line by itself, so a bold one needs no blank line above it.
func TestABoldLineEndsAStretchInAPostWithNoBlankLineAboveIt(t *testing.T) {
	t.Parallel()
	part := strings.Repeat(words(20)+".\n", 10)
	for form, want := range map[Form][]string{Post: nil, Doc: {"block 1 402", "heading 1 402"}} {
		if got := found(check(part+"**Then**\n"+part+"More.", form)); !slices.Equal(got, want) {
			t.Errorf("form %d: got %q, want %q", form, got, want)
		}
	}
}

// Neither a stop that doesn't end the sentence nor a pipe that opens no table
// makes the text before it be read again. With the race detector, that takes
// over 90 s, and a slow machine needs 5 s for the check as it is.
func TestCheckTakesTimeInStepWithTheText(t *testing.T) {
	t.Parallel()
	for name, part := range map[string]string{"abbreviations": "e.g. ", "pipes": "a | b\n", "open comments": "`<!--` "} {
		start := time.Now()
		check(strings.Repeat(part, 10_000), Doc)
		if took := time.Since(start); took > 20*time.Second {
			t.Errorf("%s took %v", name, took)
		}
	}
}

// One packed sentence can't send a text back, or nearly every text would go.
func TestPackedNeedsThreeAndOverTheLevelsShare(t *testing.T) {
	t.Parallel()
	packed, plain := words(26)+".\n\n", "Short one here.\n\n"
	for _, tt := range []struct {
		name, level   string
		packed, plain int
		want          bool
	}{
		{"nothing", standard, 0, 0, false},
		{"two of two", standard, 2, 0, false},
		{"three of three", standard, 3, 0, true},
		{"three of fourteen", standard, 3, 11, true},
		{"three of fifteen is one in five", standard, 3, 12, false},
		{"four of nineteen", standard, 4, 15, true},
		{"three of eleven, light", "light", 3, 8, true},
		{"three of twelve is one in four, light", "light", 3, 9, false},
		{"two of two, strict", "strict", 2, 0, false},
		{"three of twenty-nine, strict", "strict", 3, 26, true},
		{"three of thirty is one in ten, strict", "strict", 3, 27, false},
		{"three of fourteen by hand with the check off", "off", 3, 11, true},
	} {
		text := strings.Repeat(packed, tt.packed) + strings.Repeat(plain, tt.plain)
		if got := check(text, Doc).tooPacked(levelOf(tt.level)); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
	// A label of one or two words isn't a sentence, so it hides no packed one.
	if text := strings.Repeat(packed, 3) + strings.Repeat("- Proof:\n", 5) + strings.Repeat("- One label\n", 7); !check(text, Doc).tooPacked(levelOf(standard)) {
		t.Error("labels counted as sentences")
	}
}

func TestAFindingShowsWhereItsTextOpens(t *testing.T) {
	t.Parallel()
	r := check("## Setup\n\n- **Do:** "+words(26)+".\n", Doc)
	if len(r.Findings) != 1 || !strings.HasPrefix(r.Findings[0].Text, "**Do:** word word") || len(r.Findings[0].Text) > 70 {
		t.Errorf("%+v", r.Findings)
	}
}

// A value easy_read takes with no level here would read a text at standard
// unasked.
func TestEachEasyReadValueButOffHasALevel(t *testing.T) {
	t.Parallel()
	want := slices.DeleteFunc(slices.Clone(config.EasyReads), func(v string) bool { return v == "off" })
	if got := slices.Sorted(maps.Keys(levels)); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("levels %v, easy_read takes %v", got, want)
	}
}
