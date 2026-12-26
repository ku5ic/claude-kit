package compress

import (
	"fmt"
	"slices"
	"testing"
)

func TestLostListsEachFactTheRewriteDropped(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		before, after string
		want          []string
	}{
		"nothing changed":    {"It took 5 s in `a.go`.", "It took 5 s in `a.go`.", nil},
		"two empty texts":    {"", "", nil},
		"words are no facts": {"The gate runs every check twice.", "The gate runs.", nil},
		"a new fact":         {"It is slow.", "It takes 5 s.", nil},
		"everything":         {"See `a` and 5.", "", []string{"code a", "number 5"}},

		"a number":                  {"It took 5 s over 3 runs.", "It took 5 s.", []string{"number 3"}},
		"a code span":               {"Run `kit slop` first.", "Run the scan first.", []string{"code kit slop"}},
		"a link":                    {"See [the docs](https://a.dev/x).", "See the docs.", []string{"link https://a.dev/x"}},
		"a bare URL":                {"See https://a.dev/x.", "See the docs.", []string{"link https://a.dev/x"}},
		"a file:line":               {"It fails at go/a.go:14.", "It fails at go/a.go.", []string{"place go/a.go:14"}},
		"a path":                    {"Edit docs/adr/0019.md now.", "Edit the ADR now.", []string{"path docs/adr/0019.md"}},
		"a path from the root":      {"Edit /etc/hosts now.", "Edit the file now.", []string{"path /etc/hosts"}},
		"a longer path":             {"Edit go/a/b.go now.", "Edit b.go now.", []string{"path go/a/b.go"}},
		"a fact in a table":         {"| a | 24% |\n| b | `x` |\n", "It fell.", []string{"number 24", "code x"}},
		"a fact in a heading":       {"## Step 4 of `a`\n", "## The step\n", []string{"code a", "number 4"}},
		"a file:line from the root": {"It fails at /go/a.go:14.", "It fails.", []string{"place /go/a.go:14"}},
		"code in a link's text":     {"See [`size.go:148`](https://a.dev/x).", "See https://a.dev/x.", []string{"code size.go:148"}},
		"each once":                 {"Run `a`, then `a` again.", "Run it.", []string{"code a"}},

		"moved":                          {"Run `a` 3 times.\n\nThen stop.", "Then stop.\n\n| `a` | 3 |\n", nil},
		"moved into a code block":        {"Run `kit slop` first.", "```sh\nkit slop\n```\n", nil},
		"named as left out":              {"It took 5 s in `a`.", "It works.\n\nLeft out: 5 s in `a`, an old run.", nil},
		"wrapped onto two lines":         {"Run `kit slop now` first.", "Run `kit slop\nnow` first.", nil},
		"no longer code":                 {"Run `kit` in `go/a.go`.", "Run kit in go/a.go.", nil},
		"a short path in a longer one":   {"Edit `size.go` now.", "Edit go/internal/size.go now.", nil},
		"a longer range at that line":    {"See a.go:14.", "See a.go:14-20.", nil},
		"a URL now a link":               {"See https://a.dev/x.", "See [x](https://a.dev/x).", nil},
		"a part of another word is lost": {"Run `kit` now.", "Run the kitten now.", []string{"code kit"}},
		"a part of another line is lost": {"See a.go:14.", "See a.go:140.", []string{"place a.go:14"}},

		"a comma in thousands":       {"It read 1,200 lines and 3400 words.", "It read 1200 lines and 3,400 words.", nil},
		"a number as a word":         {"It ran 3 times.", "It ran three times.", nil},
		"a word now a number":        {"It ran three times.", "It ran 3 times.", nil},
		"a unit apart":               {"It took 8.88s, 24% of 64KB.", "It took 8.88 s, 24 percent of 64 KB.", nil},
		"a range in words":           {"Use 3-5 of 7/9.", "Use 3 to 5, from 7 of 9.", nil},
		"another number":             {"It took 15 s.", "It took 5 s in 0.15.0 and 150 more.", []string{"number 15"}},
		"a decimal is one number":    {"It took 1.5 s.", "It took 1 to 5 s.", []string{"number 1.5"}},
		"a date is one number":       {"Since 2026-12-24.", "Since 2026, on 12 or 24.", []string{"number 2026-12-24"}},
		"a version with its v":       {"Go v1.27 only.", "Go 1.27 only.", nil},
		"a list renumbered":          {"1. Stop.\n2. Go.\n- [ ] 3. Wait.\n", "- Stop.\n- Go.\n- Wait.\n", nil},
		"digits in a word or a hash": {"The utf8 fix 4a3c7113 in sha256.", "The fix.", nil},
		"an anchor in the same text": {"See [below](#setup).", "See below.", nil},
		"a unit joined on":           {"It took 30 mins.", "It took 30mins.", nil},
		"a heading's own number":     {"## 3. Steps\n\nGo.\n", "## Steps\n\nGo.\n", nil},
		"a heading's number, nested": {"### 3.1) Steps\n", "### Steps\n", nil},
		"a count in a heading":       {"## 3 steps\n", "## Steps\n", []string{"number 3"}},
		"a closing tag":              {"<details>\nIt ran.\n</details>\n", "It ran.\n", nil},
		"a path in angle brackets":   {"Edit </etc/hosts> now.", "Edit it now.", []string{"path /etc/hosts"}},
		"a hidden comment":           {"<!--\nName the 3 files in `a`.\n-->\nIt ran.\n", "It ran.\n", nil},
		"a table with no outer pipes": {"Name | Count\n--- | ---\n`x` | 24\n", "It fell.",
			[]string{"code x", "number 24"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, f := range Lost(tt.before, tt.after) {
				got = append(got, f.Kind+" "+f.Text)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLostSaysWhereAFactWas(t *testing.T) {
	t.Parallel()
	lost := Lost("# Title\n\nIt ran.\nIt took 5 s.\n", "It ran.")
	if len(lost) != 1 || lost[0].Line != 4 {
		t.Errorf("%+v", lost)
	}
}

func TestLimitsCountsTheWordsThatNarrowAClaim(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		before, after string
		want          []string
	}{
		"the same count":         {"It's not on. Only one ran.", "Only one ran, and it is not on.", nil},
		"a lost not":             {"It does not run.", "It does run.", []string{"not 1 0"}},
		"n't and cannot are not": {"It doesn't run and cannot stop.", "It does not run.", []string{"not 2 1"}},
		"a curly apostrophe":     {"It doesn\u2019t run.", "It does not run.", nil},
		"only and never":         {"Only this. Never that.", "This, then that.", []string{"only 1 0", "never 1 0"}},
		"more of one":            {"It runs.", "It never runs.", []string{"never 0 1"}},
		"inside another word":    {"Nothing noted, commonly.", "Fine.", nil},
		"in code":                {"Set `not` to on.\n\n```py\nif not x:\n```\n", "Set it to on.", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, c := range Limits(tt.before, tt.after) {
				got = append(got, fmt.Sprintf("%s %d %d", c.Word, c.Before, c.After))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
