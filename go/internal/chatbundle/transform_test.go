package chatbundle

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestChatTextMatchesTheGoldens(t *testing.T) {
	t.Parallel()
	rules := map[string]rule{
		"skills/kit-rules/reference/change.md":   {"Change", []string{"5", "8", "10"}},
		"skills/kit-rules/reference/evidence.md": {"Evidence", []string{"1"}},
		"skills/kit-rules/reference/output.md":   {"Output", []string{"1", "4"}},
	}
	b := &bundle{files: map[string][]byte{"skills/write-commit/SKILL.md": nil}}
	for _, name := range []string{"commit", "chat", "SKILL"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := testutil.Read(t, filepath.Join("testdata", name+".md"))
			got, errs := b.chatText(name+".md", in, rules)
			if len(errs) > 0 {
				t.Fatal(errs)
			}
			if want := testutil.Read(t, filepath.Join("testdata", name+".golden")); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// A bundled write skill tells chat where its material comes from: its own
// note when it has one, else the shared one.
func TestAWriteSkillGetsAChatNote(t *testing.T) {
	t.Parallel()
	const tone = "# /write-x\n\nWrite x.\n\nTone and shape: the rules.\n\n"
	const own = "In claude.ai chat, the thread is the material.\n\n"
	for name, tc := range map[string]struct{ file, in, want string }{
		"with none, the shared one":      {"skills/write-x/SKILL.md", tone + "## Procedure\n", tone + pasteNote + "\n\n## Procedure\n"},
		"with its own, that one alone":   {"skills/write-x/SKILL.md", tone + "<!-- chat: only\n" + own + "-->\n\n## Procedure\n", tone + own + "## Procedure\n"},
		"a note on one section isn't it": {"skills/write-x/SKILL.md", tone + "<!-- chat: skip -->\n\n## Context\n\n<!-- chat: end -->\n\n<!-- chat: only\n" + own + "-->\n\n## Output\n", tone + pasteNote + "\n\n" + own + "## Output\n"},
		"a reference file gets none":     {"skills/write-x/reference/a.md", tone + "## A\n", tone + "## A\n"},
		"a skill that writes no text":    {"skills/investigate/SKILL.md", tone + "## A\n", tone + "## A\n"},
		"a mention isn't a note of one":  {"skills/write-x/SKILL.md", tone + "It runs In claude.ai chat, too.\n", tone + pasteNote + "\n\nIt runs In claude.ai chat, too.\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, errs := (&bundle{}).chatText(tc.file, tc.in, nil)
			if len(errs) > 0 {
				t.Fatal(errs)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	if _, errs := (&bundle{}).chatText("skills/write-x/SKILL.md", "# /write-x\n\n## Procedure\n", nil); len(errs) == 0 {
		t.Error("a write skill with no note and no place for one passes")
	}
}

func TestMarkers(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ in, want string }{
		"no markers is untouched": {"a\n\n\nb\n", "a\n\n\nb\n"},
		"a skip leaves one blank": {"a\n\n<!-- chat: skip -->\n\nb\n\n<!-- chat: end -->\n\nc\n", "a\n\nc\n"},
		"only keeps its text":     {"a\n\n<!-- chat: only\nb\n-->\n\nc\n", "a\n\nb\n\nc\n"},
		"indented in a list":      {"- a\n  <!-- chat: skip -->\n  b\n  <!-- chat: end -->\n- c\n", "- a\n- c\n"},
		"other comments stay":     {"<!-- failure -->\n<!-- unslop: allow -->\n", "<!-- failure -->\n<!-- unslop: allow -->\n"},
		"a fence's marker stays":  {"```\n<!-- chat: skip -->\n```\n", "```\n<!-- chat: skip -->\n```\n"},
		"a skip swallows a fence": {"<!-- chat: skip -->\n```\n<!-- chat: end -->\n```\n<!-- chat: end -->\nb\n", "b\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := applyMarkers(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBadMarkers(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ in, want string }{
		"unclosed skip":    {"a\n<!-- chat: skip -->\nb\n", "line 2: marker never closed"},
		"unclosed only":    {"<!-- chat: only\nb\n", "line 1: marker never closed"},
		"stray end":        {"<!-- chat: end -->\n", "bad marker"},
		"misspelled":       {"<!-- chat: skp -->\n", "bad marker"},
		"one-line only":    {"<!-- chat: only b -->\n", "bad marker"},
		"nested":           {"<!-- chat: skip -->\n<!-- chat: only\n", "line 2: marker inside the one opened at line 1"},
		"end in an only":   {"<!-- chat: only\n<!-- chat: end -->\n-->\n", "marker inside"},
		"close is no skip": {"<!-- chat: skip -->\n-->\n", "never closed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := applyMarkers(tc.in); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err %v, want %q", err, tc.want)
			}
		})
	}
}

func TestParseRule(t *testing.T) {
	t.Parallel()
	got, err := parseRule("# Change\n\n## 1. One\n\n```\n## 2. In a fence\n```\n\n## 10. Ten\n")
	if err != nil {
		t.Fatal(err)
	}
	if got.title != "Change" || strings.Join(got.sections, " ") != "1 10" {
		t.Errorf("got %+v", got)
	}
	if _, err := parseRule("no title\n"); err == nil {
		t.Error("a rule with no title passed")
	}
}

func TestLinks(t *testing.T) {
	t.Parallel()
	rules := map[string]rule{"skills/kit-rules/reference/change.md": {"Change", []string{"1", "2", "3"}}}
	b := &bundle{files: map[string][]byte{"skills/a/reference/x.md": nil, "skills/a/SKILL.md": nil}}
	for name, tc := range map[string]struct{ in, want string }{
		"bare rule":          {"`skills/kit-rules/reference/change.md`", "the kit-rules skill, Change"},
		"possessive":         {"`skills/kit-rules/reference/change.md`'s rule", "the kit-rules skill, Change's rule"},
		"one section":        {"`skills/kit-rules/reference/change.md` section 2.", "the kit-rules skill, Change section 2."},
		"several sections":   {"`skills/kit-rules/reference/change.md` sections 1, 2, and 3", "the kit-rules skill, Change sections 1, 2, and 3"},
		"two sections":       {"`skills/kit-rules/reference/change.md` sections 1 and 2", "the kit-rules skill, Change sections 1 and 2"},
		"unbundled rule":     {"`skills/kit-rules/reference/verify.md` section 9", "`skills/kit-rules/reference/verify.md` section 9"},
		"bundled skill":      {"`skills/a/reference/x.md`", "`reference/x.md` in the a skill"},
		"unbundled skill":    {"`skills/b/reference/x.md`", "`skills/b/reference/x.md`"},
		"bundled SKILL.md":   {"`skills/a/SKILL.md`", "the a skill"},
		"unbundled SKILL.md": {"`skills/b/SKILL.md`", "`skills/b/SKILL.md`"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, errs := b.rewriteLinks("f.md", tc.in, rules)
			if len(errs) > 0 {
				t.Fatal(errs)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLinkToADroppedSectionFails(t *testing.T) {
	t.Parallel()
	rules := map[string]rule{"skills/kit-rules/reference/change.md": {"Change", []string{"1", "3"}}}
	_, errs := (&bundle{}).rewriteLinks("f.md", "`skills/kit-rules/reference/change.md` sections 1, 2, and 4", rules)
	if len(errs) != 2 || !strings.Contains(errs[0].Error(), "f.md: links skills/kit-rules/reference/change.md section 2") {
		t.Errorf("errs %v", errs)
	}
}

func TestTrimFrontmatter(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ in, want string }{
		"drops the Claude Code keys": {
			"---\nname: a\nargument-hint: <x>\ndescription: b\nuser-invocable: false\n---\nBody.\n",
			"---\nname: a\ndescription: b\n---\nBody.\n",
		},
		"drops a list": {
			"---\nname: a\nallowed-tools:\n  - Bash(git diff *)\ndescription: b\n---\n",
			"---\nname: a\ndescription: b\n---\n",
		},
		"keeps a long line whole": {
			"---\nname: a\ndescription: " + strings.Repeat("word ", 60) + "end\n---\n",
			"---\nname: a\ndescription: " + strings.Repeat("word ", 60) + "end\n---\n",
		},
		"no frontmatter stays":     {"Body.\n", "Body.\n"},
		"broken frontmatter stays": {"---\nname: [a\n---\n", "---\nname: [a\n---\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := trimFrontmatter(tc.in); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLint(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		line string
		want string // "" when the line is clean
	}{
		"shell block":         {"Today: !`date`", "shell block"},
		"a span ending in !":  {"Rule `great!` and `(?i)oops!` (on pr)", ""},
		"arguments":           {"Use $ARGUMENTS here", "$ARGUMENTS"},
		"kit command":         {"Run `kit scratch-dir` first", "kit command"},
		"kit.yml":             {"The lists live in kit.yml", "kit.yml"},
		"rule file":           {"See skills/kit-rules/reference/verify.md", "rule file"},
		"skills path":         {"See skills/pr/SKILL.md", "skills/ path"},
		"AskUserQuestion":     {"Ask with AskUserQuestion", "AskUserQuestion"},
		"gh command":          {"Run gh pr view", "gh command"},
		"git command":         {"Run git log", "git command"},
		"env var":             {"Set CLAUDE_PLUGIN_ROOT", "CLAUDE_ env var"},
		"hyphenated skill":    {"Follow test-patterns for this", "skill not in the bundle"},
		"code-spanned skill":  {"Load `pr` first", "skill not in the bundle"},
		"typed skill":         {"Run /audit now", "skill not in the bundle"},
		"typed in code":       {"So `/audit-debt` finds it", "skill not in the bundle"},
		"the word audit":      {"An audit of the pr is fine", ""},
		"a bundled skill":     {"Use the write skill and slop-patterns", ""},
		"the kit in prose":    {"The kit has a claude-kit config, and git history", ""},
		"a longer word":       {"Follow my-test-patterns-thing", ""},
		"the rules skill":     {"See the kit-rules skill", ""},
		"a sentence on rules": {"These rules apply", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := &bundle{
				files:  map[string][]byte{"skills/a/x.md": []byte("clean\n" + tc.line + "\n"), "skills/a/run.sh": []byte("git log\n")},
				others: []string{"audit", "pr", "test-patterns"},
			}
			errs := b.lint()
			if tc.want == "" {
				if len(errs) > 0 {
					t.Errorf("flagged a clean line: %v", errs)
				}
				return
			}
			if len(errs) == 0 || !strings.Contains(errs[0].Error(), "skills/a/x.md:2: "+tc.want) {
				t.Errorf("errs %v, want skills/a/x.md:2: %s", errs, tc.want)
			}
		})
	}
}

func TestBundleRunsTheTransforms(t *testing.T) {
	t.Parallel()
	root, cfg := checkout(t)
	testutil.Put(t, root, "skills/alpha/SKILL.md", "---\nname: alpha\ndescription: Use for alpha work.\nargument-hint: <x>\n---\n\n<!-- chat: skip -->\n\nDropped.\n\n<!-- chat: end -->\n\nSee `skills/kit-rules/reference/change.md` section 1.\n")
	testutil.Put(t, root, "skills/kit-rules/reference/output.md", "# Output\n\n<!-- chat: skip -->\n\nDropped.\n\n<!-- chat: end -->\n\n## 4. External\n\nSee `skills/kit-rules/reference/change.md` section 1.\n")
	cfg.ChatBundle.Rules = []string{"skills/kit-rules/reference/output.md", "skills/kit-rules/reference/change.md"}
	files := buildZip(t, root, cfg)
	for name, want := range map[string]string{
		"skills/alpha/SKILL.md":     "---\nname: alpha\ndescription: Use for alpha work.\n---\n\nSee the kit-rules skill, Change section 1.\n",
		"skills/kit-rules/SKILL.md": "---\nname: kit-rules\ndescription: Load for coding.\n---\n\nThe head.\n\n# Output\n\n## 4. External\n\nSee the kit-rules skill, Change section 1.\n\n# Change\n\n## 1. One\n",
	} {
		if files[name] != want {
			t.Errorf("%s: got %q, want %q", name, files[name], want)
		}
	}
}

// The real bundle, as chat gets it. go test caches past edits to these
// files, so CI's bundle chat --check stays the real gate.
func TestRealBundleIsClean(t *testing.T) {
	t.Parallel()
	cfg := testutil.KitConfig(t)
	b, err := build("../../..", cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range slices.Concat(b.transform(cfg.ChatBundle), b.problems(cfg.ChatBundle), b.lint()) {
		t.Error(err)
	}
}
