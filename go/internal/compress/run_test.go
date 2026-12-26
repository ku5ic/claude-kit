package compress

import (
	"io"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

const goodTop = "- **Result:** It works.\n- **Decide:** none\n- **Risks:** none\n- **Numbers:** 4 steps\n"

func TestRunPrintsWhatIsHardToRead(t *testing.T) {
	t.Parallel()
	long := words(26) + ".\n\n"
	dir := t.TempDir()
	for name, text := range map[string]string{
		"good.md":   "# Plan\n\n" + goodTop,
		"empty.md":  "",
		"list.md":   "# Plan\n\n" + items("- ", 8),
		"few.md":    "# Plan\n\n" + long + strings.Repeat("Short one here.\n\n", 9),
		"packed.md": strings.Repeat(long, 3),
		"names.md":  "Run `a` and `b` 3 times in 5 minutes.\n",
		"block.md":  strings.Repeat(words(20)+". ", 4),
		"gap.md":    "# Plan\n\n" + strings.Repeat(words(20)+".\n\n", 16),
		"tell.md":   "The cache plays a crucial role here.\n",
		"old.md":    "It took 5 s in `a.go`.\n\nIt does not run.\n",
		"kept.md":   "`a.go` does run, in 5 s.\n",
		"lost.md":   "It is not slow.\n",
		"odd.md":    "Run `a\x1b[2Jb` first.\n",
	} {
		testutil.Put(t, dir, name, text)
	}
	cfg := testutil.KitConfig(t)
	for name, tt := range map[string]struct {
		args   []string
		stdin  string
		code   int
		stdout string // each line of it, in order
		stderr string // a part of it
	}{
		"an easy text": {[]string{"good.md"}, "", 0, "good.md: easy to read, 0 of 2 sentences packed", ""},
		"an empty one": {[]string{"empty.md"}, "", 0, "empty.md: easy to read, 0 of 0 sentences packed", ""},
		"a few packed sentences pass": {[]string{"few.md"}, "", 0,
			`few.md:3: packed sentence, 26 words: "` + words(12) + `..."` + "\nfew.md: easy to read, 1 of 10 sentences packed", ""},
		"a long list": {[]string{"list.md"}, "", 1,
			`list.md:3: long list, 8 items: "- one more entry"` + "\nlist.md: hard to read, 0 of 8 sentences packed", ""},
		"too many names": {[]string{"names.md"}, "", 0,
			"names.md:1: packed sentence, 9 words with 4 names and numbers: \"Run `a` and `b` 3 times in 5 minutes.\"\nnames.md: easy to read, 1 of 1 sentences packed", ""},
		"a long block": {[]string{"block.md"}, "", 1,
			`block.md:1: long block, 80 words: "` + words(12) + `..."` + "\nblock.md: hard to read, 0 of 4 sentences packed", ""},
		"no heading": {[]string{"gap.md"}, "", 1,
			"gap.md:1: no heading for 320 words\ngap.md: hard to read, 0 of 16 sentences packed", ""},
		"filler": {[]string{"tell.md"}, "", 1,
			`tell.md:1: filler, T2 significance "plays a crucial role" -> name the concrete effect, or cut it` + "\ntell.md: hard to read, 0 of 1 sentences packed", ""},
		"waste words": {[]string{"-"}, "In order to fix this, we actually had to add a cache. It is actually very simple.\n", 1,
			`-:1: 4 waste words from here on: "in order to", "actually", "very"` + "\n-: hard to read, 0 of 2 sentences packed", ""},
		"waste words in a hidden comment": {[]string{"-"}, "<!--\nIn order to fix this, we actually had to add a very small cache.\n-->\nIt ran in full.\n", 0,
			"-: easy to read, 0 of 1 sentences packed", ""},
		"a top that's there": {[]string{"--top", "good.md"}, "", 0, "good.md: easy to read, 0 of 2 sentences packed", ""},
		"a top that isn't": {[]string{"empty.md", "--top"}, "", 1,
			"empty.md:1: no short top\nempty.md: hard to read, 0 of 0 sentences packed", ""},
		"stdin": {[]string{"-"}, items("- ", 8), 1,
			`-:1: long list, 8 items: "- one more entry"` + "\n-: hard to read, 0 of 8 sentences packed", ""},

		"a rewrite that kept each fact": {[]string{"old.md", "kept.md"}, "", 0,
			"note: \"not\" stood 1 time(s), and now 0\nkept.md: no fact of old.md is missing", ""},
		"a rewrite that lost two": {[]string{"old.md", "lost.md"}, "", 1,
			"old.md:1: lost code \"a.go\"\nold.md:1: lost number \"5\"\nlost.md: 2 fact(s) of old.md missing", ""},
		"the old text on stdin": {[]string{"-", "empty.md"}, "It took 5 s.\n", 1, "-:1: lost number \"5\"\nempty.md: 1 fact(s) of - missing", ""},
		"a control character stays quoted": {[]string{"odd.md", "good.md"}, "", 1,
			`odd.md:1: lost code "a\x1b[2Jb"` + "\ngood.md: 1 fact(s) of odd.md missing", ""},

		"no arguments":         {nil, "", 2, "", "usage: kit compress"},
		"three files":          {[]string{"a", "b", "c"}, "", 2, "", "usage: kit compress"},
		"a top of a rewrite":   {[]string{"--top", "old.md", "kept.md"}, "", 2, "", "usage: kit compress"},
		"stdin twice":          {[]string{"-", "-"}, "", 2, "", "usage: kit compress"},
		"an unknown flag":      {[]string{"--fix", "good.md"}, "", 2, "", `unknown flag "--fix"`},
		"a missing file":       {[]string{"gone.md"}, "", 2, "", "gone.md"},
		"a missing second one": {[]string{"old.md", "gone.md"}, "", 2, "", "gone.md"},
		"a folder":             {[]string{"."}, "", 2, "", "not a regular file"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out, errs strings.Builder
			code := Run(cfg, dir, tt.args, strings.NewReader(tt.stdin), &out, &errs)
			if code != tt.code || strings.TrimSpace(out.String()) != tt.stdout {
				t.Errorf("exit %d, want %d; got\n%s\nwant\n%s", code, tt.code, out.String(), tt.stdout)
			}
			if !strings.Contains(errs.String(), tt.stderr) || (tt.stderr == "") != (errs.String() == "") {
				t.Errorf("stderr %q, want %q", errs.String(), tt.stderr)
			}
		})
	}
}

// By hand, a text is read at easy_read's level, and at standard when it's off.
func TestRunReadsAtTheSetLevel(t *testing.T) {
	t.Parallel()
	list, packed := items("- ", 8), strings.Repeat(words(26)+".\n\n", 3)+strings.Repeat("Short one here.\n\n", 13)
	for level, want := range map[string][2]int{"light": {0, 0}, "standard": {1, 0}, "strict": {1, 1}, "off": {1, 0}, "": {1, 0}} {
		cfg := testutil.KitConfig(t)
		cfg.EasyRead = level
		for i, text := range []string{list, packed} {
			if code := Run(cfg, t.TempDir(), []string{"-"}, strings.NewReader(text), io.Discard, io.Discard); code != want[i] {
				t.Errorf("easy_read %q, text %d: exit %d, want %d", level, i, code, want[i])
			}
		}
	}
}
