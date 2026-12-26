package slop

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func detector(t *testing.T, disabled ...string) *Detector {
	t.Helper()
	cfg := testutil.KitConfig(t)
	cfg.DisabledRules = disabled
	return New(cfg)
}

// rules is the rule id of each hit, in order.
func rules(r Result) []string {
	var ids []string
	for _, h := range r.Hits {
		ids = append(ids, h.Rule)
	}
	return ids
}

func scan(d *Detector, text, surface string) Result {
	return d.Scan(Prose(text), surface)
}

func TestTiers(t *testing.T) {
	t.Parallel()
	d := detector(t)
	cases := []struct {
		name, text, surface string
		want                []string
	}{
		// Tier 1: any single hit.
		{"hope it helps", "That's the fix. I hope this helps!", "chat", []string{"hope-helps"}},
		{"offer more", "Let me know if you want the tests too.", "chat", []string{"offer-more"}},
		{"stock opener", "Certainly! Here's the patch.", "chat", []string{"stock-opener"}},
		{"opener in a list item", "- Great question, it depends.", "file", []string{"stock-opener"}},
		{"absolutely right", "You're absolutely right, it was the cache.", "chat", []string{"absolutely-right"}},
		{"leaked citation", "Sales rose 4% contentReference[oaicite:1]", "file", []string{"citation-leak"}},
		{"ai utm", "See [docs](https://x.dev/a?utm_source=chatgpt.com).", "file", []string{"ai-utm"}},
		{"placeholder date", "Released on 2026-XX-XX by [Your Name].", "file", []string{"placeholder", "placeholder"}},
		// Tier 2: structural.
		{"copula", "The hook serves as the entry point.", "file", []string{"copula"}},
		{"not only", "It not only caches but also logs.", "file", []string{"not-only"}},
		{"ing tail", "The gate reruns, ensuring consistent output.", "file", []string{"ing-tail"}},
		{"significance", "Caching plays a crucial role in the gate.", "file", []string{"significance"}},
		{"sheds light", "The trace sheds light on the race.", "file", []string{"significance"}},
		{"not x but y", "It's not a cache, but a queue.", "file", []string{"not-x-but-y"}},
		{"not x, it's y", "It's not a bug; it's the config.", "file", []string{"not-x-but-y"}},
		{"in summary", "In summary, the gate is faster.", "chat", []string{"in-conclusion"}},
		{"overall opener", "Overall, the change is small.", "chat", []string{"in-conclusion"}},
		{"navigating", "It means navigating the complexities of auth.", "file", []string{"navigating"}},
		{"vague connection", "He was associated with the review hook.", "file", []string{"vague-connection"}},
		{"corrective framing", "A cache hit should not be confused with a pass.", "chat", []string{"corrective-framing"}},
		{"generic reason in a commit", "Refactor the loader to improve readability.", "commit", []string{"generic-reason"}},
		{"generic reason in a file", "Refactor the loader to improve readability.", "file", nil},
		{"addressed feedback", "Addressed review feedback.", "commit", []string{"addressed-feedback"}},
		{"joining colon", "The rule says this: it blocks.", "file", []string{"joining-colon"}},
		{"an inline list after a colon", "Run them in this order: a, b, c.", "file", nil},
		{"a code span after a colon", "The set is fixed: use `a` or `b` here.", "file", nil},
		{"a joining colon in a report notes", "The rule says this: it blocks.", "report", []string{"joining-colon"}},
		{"offers more detail", "Want me to go deeper on the parser?", "chat", []string{"offer-more"}},
		{"anything else", "Is there anything else to change?", "chat", []string{"offer-more"}},
		{"an email greeting", "I hope this email finds you well.", "file", []string{"finds-you-well"}},
		{"a knowledge cutoff", "As of my last knowledge update, it was 3.10.", "chat", []string{"as-an-ai"}},
		{"a staged reveal", "Here's the thing. The cache is cold.", "chat", []string{"staged-reveal"}},
		{"a staged reveal, asked", "The part nobody tells you about? It locks.", "file", []string{"staged-reveal"}},
		{"what you need to know", "Here's what you need to know about the gate.", "file", []string{"staged-reveal"}},
		{"diving in", "Let's dive in.", "file", []string{"dive-in"}},
		{"the last section named", "Now that we've covered the cache, look at the gate.", "file", []string{"dive-in"}},
		{"a claim of depth", "At its core, the gate is a loop.", "file", []string{"core-claim"}},
		{"why it matters", "This matters because the cache is shared.", "pr", []string{"core-claim"}},
		{"arguing with no one", "Don't get me wrong, the cache helps.", "chat", []string{"pre-rebuttal"}},
		{"two hedges", "It could potentially drop a write.", "file", []string{"double-hedge"}},
		{"less this, more that", "Less friction, more shipping.", "file", []string{"less-more"}},
		{"a stock frame", "In today's fast-paced world, builds must be quick.", "file", []string{"stock-frame"}},
		{"stock praise", "The report gives valuable insights.", "file", []string{"stock-praise"}},
		{"a turning point", "The release was a key turning point.", "file", []string{"significance"}},
		{"a reminder", "The outage is a stark reminder to test restores.", "file", []string{"significance"}},
		{"crucial to note", "It's crucial to note that the lock is shared.", "file", []string{"worth-noting"}},
		{"not just but also", "It not just caches but also logs.", "file", []string{"not-only"}},
		{"thrilled", "I'm thrilled to announce version 2.", "file", []string{"thrilled"}},
		// Tier 3 alone never reports.
		{"one when it comes to", "When it comes to locks, order matters.", "file", nil},
		{"one rather than", "It runs the file form rather than the tree.", "file", nil},
		{"preserving in a PR", "Split the parser while preserving behavior.", "pr", nil},
		{"one era word", "A robust estimator of the median.", "file", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := rules(scan(d, c.text, c.surface)); !slices.Equal(got, c.want) {
				t.Errorf("hits = %v, want %v", got, c.want)
			}
		})
	}
}

// A rule's note_on surfaces take its hits as notes: they never block there,
// and still block everywhere else.
func TestNoteOnNotesWithoutBlocking(t *testing.T) {
	t.Parallel()
	d := detector(t)
	const text = "The rule says this: it blocks."
	for surface, wantBlock := range map[string]bool{"report": false, "pr": true, "file": true} {
		res := d.Scan(Prose(text), surface)
		if blocks := len(d.Blocking(res)) > 0; blocks != wantBlock {
			t.Errorf("%s: blocks %v, want %v", surface, blocks, wantBlock)
		}
		if notes := len(d.Notes(res)) > 0; notes == wantBlock {
			t.Errorf("%s: notes %v, want %v", surface, notes, !wantBlock)
		}
	}
}

func TestNotTells(t *testing.T) {
	t.Parallel()
	d := detector(t)
	texts := map[string]string{
		"quoted tell":         `Avoid "serves as the entry point"; say "is".`,
		"curly quoted tell":   "Avoid " + string(rune(0x201C)) + "I hope this helps" + string(rune(0x201D)) + " at the end.",
		"code span":           "The rule matches `serves as a` and `I hope this helps`.",
		"double backtick":     "Write ``a `serves as a` b`` literally.",
		"fenced block":        "Before.\n\n```text\nI hope this helps\n```\n\nAfter.",
		"frontmatter":         "---\ndescription: I hope this helps\n---\n\nBody.",
		"blockquote":          "> Certainly! I hope this helps.\n\nOur reply.",
		"of course mid-text":  "Of course, the cache is cold on the first run.",
		"certainly in prose":  "That's certainly the slower path.",
		"technical relation":  "The token associated with the session expires.",
		"acts as":             "nginx acts as a reverse proxy.",
		"preserving in files": "The formatter runs while preserving comments.",
		"spec wording":        "Such values should be treated as declarations.",
		"concessive but":      "This is not very efficient, but it works.",
		"overall mid-text":    "The overall time dropped by half.",
		"a core":              "Pin the job to its core and rerun it.",
		"one hedge":           "The write could fail when the disk is full.",
		"a reason":            "The order matters because the lock is shared.",
		"less than":           "It uses less memory, more often than not.",
		"a real honest word":  "Honestly, the first design was simpler.",
		"not just":            "Check every bucket, not just the first one.",
		"a depth":             "Dive two levels into the tree.",
		"navigating a tree":   "Navigating the tree needs a parent pointer.",
	}
	for name, text := range texts {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := rules(scan(d, text, "file")); len(got) != 0 {
				t.Errorf("hits = %v, want none", got)
			}
		})
	}
}

func TestDensity(t *testing.T) {
	t.Parallel()
	d := detector(t)
	dense := "We delve into the pivotal, multifaceted landscape of caching."
	r := scan(d, dense, "file")
	if !r.Dense {
		t.Fatalf("not dense: score %.1f, hits %v", r.Score, rules(r))
	}
	if got := rules(r); len(got) != 4 || got[0] != "vocabulary" {
		t.Errorf("hits = %v, want 4 vocabulary hits", got)
	}
	for _, h := range r.Hits {
		if d.Blocks(h) {
			t.Errorf("tier 3 hit %v blocks", h)
		}
	}
	// Inflected forms count too.
	inflected := "We delved into the intricacies and showcased groundbreaking work."
	if r := scan(d, inflected, "file"); !r.Dense {
		t.Errorf("inflected forms not dense: score %.1f, hits %v", r.Score, rules(r))
	}
	// Words common in human technical prose are off the list.
	common := "A practical, clearer, steady way to prioritize seamless builds."
	if r := scan(d, common, "file"); r.Score != 0 {
		t.Errorf("common words scored %.1f, hits %v", r.Score, rules(r))
	}
	// The same words spread over a long text stay under the threshold.
	sparse := dense + strings.Repeat(" The gate runs each check on the changed files and exits.", 20)
	if r := scan(d, sparse, "file"); r.Dense || len(r.Hits) != 0 {
		t.Errorf("sparse text dense %v, hits %v", r.Dense, rules(r))
	}
}

func TestDisabledRules(t *testing.T) {
	t.Parallel()
	d := detector(t, "slop-copula", "slop-vocabulary")
	if got := rules(scan(d, "The hook serves as the entry point.", "file")); len(got) != 0 {
		t.Errorf("disabled copula still hits: %v", got)
	}
	if r := scan(d, "We delve into the pivotal, multifaceted landscape.", "file"); r.Dense {
		t.Errorf("disabled vocabulary still dense: %v", rules(r))
	}
}

func TestBlocks(t *testing.T) {
	t.Parallel()
	d := detector(t)
	r := scan(d, "The hook serves as the entry point. I hope this helps. A robust, meticulous, comprehensive tool.", "chat")
	var blocked []string
	for _, h := range d.Blocking(r) {
		blocked = append(blocked, h.Rule)
	}
	slices.Sort(blocked)
	if !slices.Equal(blocked, []string{"copula", "hope-helps"}) {
		t.Errorf("blocking = %v, want tiers 1 and 2 only: [copula hope-helps]", blocked)
	}
}

func TestProse(t *testing.T) {
	t.Parallel()
	text := strings.Join([]string{
		"# Title", // 1
		"<!-- unslop: allow quoting the research -->", // 2
		"",                                        // 3
		"The hook serves as the entry point.",     // 4: exempt
		"The next line counts.",                   // 5
		"<!-- unslop: allow -->",                  // 6: no reason, no marker
		"It has `code` and \"a quote\" in it.",    // 7
		"Name `unslop: allow <reason>` in prose.", // 8: a mention
	}, "\n")
	segs := Prose(text)
	if _, allows, _ := Segments("a.md", "", text); len(allows) != 1 || allows[0] != (Allow{2, "quoting the research"}) {
		t.Errorf("allows = %+v", allows)
	}
	var lines []int
	for _, s := range segs {
		lines = append(lines, s.Line)
	}
	if want := []int{1, 5, 6, 7, 8}; !slices.Equal(lines, want) {
		t.Errorf("lines = %v, want %v", lines, want)
	}
	if seven := segs[3].Text; strings.Contains(seven, "code") || strings.Contains(seven, "quote") {
		t.Errorf("code span or quote left in %q", seven)
	}
}

func TestStripCode(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"a `b` c":         "a ` c",
		"a ``b ` c`` d":   "a ` d",
		"unclosed `b c":   "unclosed `b c",
		"two `a` and `b`": "two ` and `",
	}
	for in, want := range cases {
		if got := stripCode(in); got != want {
			t.Errorf("stripCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRun(t *testing.T) {
	t.Parallel()
	cfg := testutil.KitConfig(t)
	dir := t.TempDir()
	put := func(name, body string) string {
		path := filepath.Join(dir, name)
		testutil.Put(t, dir, name, body)
		return path
	}
	tell := put("tell.md", "Done. I hope this helps.\n")
	soft := put("soft.md", "The hook serves as the entry point.\n")
	dense := put("dense.md", "A robust, meticulous, comprehensive tool.\n")
	clean := put("clean.md", "The hook is the entry point.\n")
	code := put("logo.png", "PNG\n")
	skipped := put("testdata/x.md", "I hope this helps.\n")

	cases := []struct {
		name   string
		args   []string
		stdin  string
		status int
		out    string
		errOut string
	}{
		{"tier 1 blocks", []string{tell}, "", 1, `:1: T1 hope-helps "I hope this helps" -> cut it`, ""},
		{"tier 2 blocks", []string{soft}, "", 1, `:1: T2 copula "serves as the" -> is`, ""},
		{"dense tier 3 is reported, not blocked", []string{dense}, "", 0, "tier 3 density", ""},
		{"clean", []string{clean}, "", 0, "", ""},
		{"no reader", []string{code}, "", 0, "", "not scanned"},
		{"skipped", []string{skipped}, "", 0, "", "skipped (slop.skip)"},
		{"stdin", []string{"--surface", "commit", "-"}, "Addressed review feedback.\n", 1, "-:1: T2 addressed-feedback", ""},
		{"stdin as UI code", []string{"--surface", "ui", "-"}, `<h1 className="bg-clip-text text-transparent">`, 1, "-:1: T2 ui-gradient-text", ""},
		{"stdin as prose skips UI rules", []string{"--surface", "chat", "-"}, `<h1 className="bg-clip-text text-transparent">`, 0, "", ""},
		{"stdin needs a surface", []string{"-"}, "x", 2, "", "stdin needs --surface"},
		{"unknown surface", []string{"--surface=email", clean}, "", 2, "", "is no surface"},
		{"no file", nil, "", 2, "", "no file"},
		{"help", []string{"--help"}, "", 0, "usage: kit slop", ""},
		{"-h", []string{"-h", clean}, "", 0, "usage: kit slop", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var out, errOut bytes.Buffer
			status := Run(cfg, c.args, strings.NewReader(c.stdin), &out, &errOut)
			if status != c.status {
				t.Errorf("status %d, want %d; stdout %q stderr %q", status, c.status, out.String(), errOut.String())
			}
			if !strings.Contains(out.String(), c.out) || c.out == "" && out.Len() > 0 {
				t.Errorf("stdout %q, want %q", out.String(), c.out)
			}
			if !strings.Contains(errOut.String(), c.errOut) {
				t.Errorf("stderr %q, want %q", errOut.String(), c.errOut)
			}
		})
	}
}

// TestShippedLexicon guards the shipped kit.yml: config load has nothing to
// warn about, so New leaves no rule out.
func TestShippedLexicon(t *testing.T) {
	t.Parallel()
	_, warnings, err := config.Load(config.Paths{Base: "../../../kit.yml", Overlay: filepath.Join(t.TempDir(), "none.yml")})
	if err != nil || len(warnings) > 0 {
		t.Fatalf("err %v, warnings %v", err, warnings)
	}
}

// A rule with no match would hit at every position, and one that doesn't
// compile would take the rest down with it; New leaves out just that rule.
func TestNewLeavesOutABrokenRule(t *testing.T) {
	t.Parallel()
	cfg := testutil.KitConfig(t)
	cfg.Slop.Rules = append(cfg.Slop.Rules,
		config.SlopRule{ID: "empty", Tier: 1, Fix: "x"},
		config.SlopRule{ID: "unbalanced", Tier: 1, Match: "(foo", Fix: "x"})
	if got := rules(scan(New(cfg), "Plain text. I hope this helps.", "file")); !slices.Equal(got, []string{"hope-helps"}) {
		t.Errorf("hits = %v, want [hope-helps]", got)
	}
}

// Waste words are human too, so they count only once several pile up.
func TestWasteCountsOncePiledUp(t *testing.T) {
	t.Parallel()
	const plain = "The gate reads one file for each step and then it stops there. "
	padded := "In order to fix this, we actually had to add a cache. It is basically a map."
	for name, tc := range map[string]struct {
		text string
		want []string
	}{
		"three in a short text":      {padded, []string{"In order to", "actually", "basically"}},
		"two":                        {"In order to fix this, we actually added a cache.", nil},
		"three in a long text":       {padded + "\n\n" + strings.Repeat(plain, 25), nil},
		"code and quotes":            {"Run `in order to`, `actually`, and `basically`. Avoid \"really\" and \"very\".", nil},
		"the same one three times":   {"A very big, very slow, very old cache.", []string{"very", "very", "very"}},
		"a longer word that has one": {"Every delivery is recovery work, and everybody reallyfied it.", nil},
		"none":                       {plain, nil},
		"an empty text":              {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, h := range Waste(testutil.KitConfig(t), Prose(tc.text)) {
				got = append(got, h.Match)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	if got := Waste(&config.Config{}, Prose(padded)); got != nil {
		t.Errorf("no waste list, got %v", got)
	}
}

// The density note is a fact about the file, with no instruction in it.
func TestDensityNoteStatesTheScore(t *testing.T) {
	got := detector(t).DensityNote("notes.md", Result{Score: 4.25})
	if !strings.HasPrefix(got, "notes.md reads dense with AI-era vocabulary (4.2 tier 3 hits per ") || !strings.HasSuffix(got, "words). Not blocked; the slop-patterns skill has the rewrite.") {
		t.Errorf("DensityNote = %q", got)
	}
}
