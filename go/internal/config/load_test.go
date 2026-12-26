package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRealKitYMLLoadsCleanly(t *testing.T) {
	// The personal overlay, when CLAUDE_KIT_PERSONAL points at one.
	var overlay string
	if dir := os.Getenv("CLAUDE_KIT_PERSONAL"); dir != "" {
		overlay = filepath.Join(dir, "claude-kit.local.yml")
	}
	cfg, warnings, err := Load(Paths{Base: "../../../kit.yml", Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		t.Errorf("warning: %s", w)
	}
	lists := map[string]int{
		"protected_branches": len(cfg.ProtectedBranches),
		"rc_files":           len(cfg.RCFiles),
		"sensitive_paths":    len(cfg.SensitivePaths),
		"tools":              len(cfg.Tools),
		"on_edit":            len(cfg.OnEdit),
		"dependency_skills":  len(cfg.DependencySkills),
		"lockfile_globs":     len(cfg.LockfileGlobs),
		"deny_flags":         len(cfg.DenyFlags),
		"gate_env":           len(cfg.GateEnv),
		"global_installs":    len(cfg.GlobalInstalls),
		"chat_bundle.skills": len(cfg.ChatBundle.Skills),
		"chat_bundle.rules":  len(cfg.ChatBundle.Rules),
	}
	for name, n := range lists {
		if n == 0 {
			t.Errorf("%s is empty", name)
		}
	}
	for _, pattern := range cfg.GlobalInstalls {
		if _, err := regexp.Compile(pattern); err != nil {
			t.Errorf("global_installs %q: %v", pattern, err)
		}
	}
}

func TestOverlayMergesMapsAndAppendsSequences(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "protected_branches: [main]\nlog_max_lines: 5\nreply_length: terse\nreply_limits:\n  modes: {terse: {chat: 40}}\n  write: {commit: 50}\n")
	overlay := write(t, dir, "over.yml", "protected_branches: [develop]\nlog_max_lines: 7\nreply_limits:\n  write: {pr: 80}\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil || len(warnings) > 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if got := strings.Join(cfg.ProtectedBranches, ","); got != "main,develop" {
		t.Errorf("protected_branches = %s", got)
	}
	if cfg.LogMaxLines != 7 {
		t.Errorf("log_max_lines = %d, want the overlay's 7", cfg.LogMaxLines)
	}
	if l := cfg.ReplyLimits; l.Chat != 40 || l.Write["commit"] != 50 || l.Write["pr"] != 80 {
		t.Errorf("reply_limits = %+v", l)
	}
}

// A quoted "!x" in an overlay list removes kit.yml's x. In sensitive_paths
// one that removes nothing stays as an exception; anywhere else it warns.
func TestOverlayBangRemovesAnItem(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "protected_branches: [main, master]\nsensitive_paths: [.env, .env.*]\n")
	overlay := write(t, dir, "over.yml", "protected_branches: [\"!master\", \"!trunk\"]\nsensitive_paths: [\"!.env\", \"!.env.example\"]\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.ProtectedBranches, ","); got != "main" {
		t.Errorf("protected_branches = %s, want main", got)
	}
	if got := strings.Join(cfg.SensitivePaths, ","); got != ".env.*,!.env.example" {
		t.Errorf("sensitive_paths = %s, want .env.*,!.env.example", got)
	}
	if len(warnings) != 1 || warnings[0].File != overlay || warnings[0].Err.Error() != "protected_branches: !trunk removes nothing: no earlier list holds it" {
		t.Errorf("warnings = %v, want one for !trunk", warnings)
	}
}

// slop.block_tiers is a setting, not a list to add to, and a slop rule is
// keyed by its id: the overlay replaces both rather than appending.
func TestOverlayReplacesBlockTiersAndRulesByID(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "slop:\n  block_tiers: [1, 2]\n  rules:\n    - {id: a, tier: 2, match: x, fix: y}\n    - {id: b, tier: 1, match: x, fix: y}\n")
	overlay := write(t, dir, "over.yml", "slop:\n  block_tiers: [1]\n  rules:\n    - {id: a, tier: 3, match: z}\n    - {id: c, tier: 1, match: x, fix: y}\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil || len(warnings) > 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if got := cfg.Slop.BlockTiers; !slices.Equal(got, []int{1}) {
		t.Errorf("block_tiers = %v, want [1]", got)
	}
	var got []string
	for _, r := range cfg.Slop.Rules {
		got = append(got, fmt.Sprintf("%s:%d:%s", r.ID, r.Tier, r.Match))
	}
	if want := []string{"a:3:z", "b:1:x", "c:1:x"}; !slices.Equal(got, want) {
		t.Errorf("rules = %v, want %v", got, want)
	}
}

// An argv is a setting: the overlay's replaces kit.yml's, never extends it.
func TestOverlayReplacesArgvLists(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "claims:\n  command: [a, b]\npackage_lookups:\n  ecosystems:\n    go:\n      private_cmd: [go, env, GOPRIVATE]\n")
	overlay := write(t, dir, "over.yml", "claims:\n  command: [stub]\npackage_lookups:\n  ecosystems:\n    go:\n      private_cmd: [my-tool]\n")
	cfg, _, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Claims.Command; !slices.Equal(got, []string{"stub"}) {
		t.Errorf("claims.command = %q, want [stub]", got)
	}
	if got := cfg.PackageLookups.Ecosystems["go"].PrivateCmd; !slices.Equal(got, []string{"my-tool"}) {
		t.Errorf("private_cmd = %q, want [my-tool]", got)
	}
}

// The overlay's on_edit rules come after kit.yml's, so the last match, the
// overlay's, wins.
func TestOverlayOnEditRulesAppend(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "on_edit:\n  - {globs: [\"*.md\"], run: [{cmd: \"a {file}\"}]}\n")
	overlay := write(t, dir, "over.yml", "on_edit:\n  - {globs: [\"*.toml\"], run: [{cmd: \"c {file}\", stdout: true}]}\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil || len(warnings) > 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if len(cfg.OnEdit) != 2 || cfg.OnEdit[1].Globs[0] != "*.toml" || !cfg.OnEdit[1].Run[0].Stdout {
		t.Errorf("on_edit = %+v", cfg.OnEdit)
	}
}

func TestCheckDisabledMatchesKindOrLabel(t *testing.T) {
	cfg := &Config{DisabledChecks: []string{"typecheck", "lint (package.json: lint:css) [web]", "test (package.json: test:unit)", ""}}
	for _, c := range []struct {
		kind, label string
		want        bool
	}{
		{"typecheck", "typecheck (package.json: tsc)", true},
		{"lint", "lint (package.json: lint:css) [web]", true},
		{"lint", "lint (package.json: lint) [web]", false},
		{"test", "test (package.json: test:unit)", true},
		{"test", "test (package.json: test)", false},
		// A label without " [dir]" names the gate in every subproject.
		{"test", "test (package.json: test:unit) [e2e]", true},
		// A "[dir]" label stays exact.
		{"lint", "lint (package.json: lint:css) [api]", false},
		// An empty entry names nothing, not a gate with no kind.
		{"", "check (Makefile: all)", false},
	} {
		if got := cfg.CheckDisabled(c.kind, c.label); got != c.want {
			t.Errorf("CheckDisabled(%q, %q) = %v, want %v", c.kind, c.label, got, c.want)
		}
	}
}

// A single word that isn't a kind names nothing; a label can't be judged
// without the project.
func TestDisablesThatCanNameNothingWarn(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "")
	overlay := write(t, dir, "over.yml", "disabled_checks: [lint, \"lint (package.json: lint:css) [web]\", vet, \"\"]\n")
	_, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		if w.File != overlay {
			t.Errorf("warning names %s, want the overlay", w.File)
		}
		got = append(got, w.Err.Error())
	}
	kinds := "lint, typecheck, test, format-check, deadcode, security"
	want := `disabled_checks: "vet" is no check kind (` + kinds + `) or gate label|disabled_checks: "" is no check kind (` + kinds + `) or gate label`
	if strings.Join(got, "|") != want {
		t.Errorf("warnings =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.ReplaceAll(want, "|", "\n"))
	}
}

// A global_installs pattern that doesn't compile blocks every command it's
// checked against, so load says so.
func TestABadGlobalInstallPatternWarns(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "global_installs: ['npm (i|install) -g']\n")
	overlay := write(t, dir, "over.yml", "global_installs: ['pip install (--user']\n")
	_, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0].File != overlay || !strings.Contains(warnings[0].Err.Error(), `global_installs: "pip install (--user"`) {
		t.Errorf("warnings = %v, want one naming the overlay's bad pattern", warnings)
	}
	// With the overlay merged in, a bad pattern kit.yml holds still names kit.yml.
	write(t, dir, "kit.yml", "global_installs: ['npm (i|install']\n")
	write(t, dir, "over.yml", "global_installs: ['pip install --user']\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0].File != base {
		t.Errorf("warnings = %v, want one naming kit.yml", warnings)
	}
	if _, bad := cfg.InstallPatterns(Paths{Base: base, Overlay: overlay}); len(bad) != 1 || bad[0].File != base {
		t.Errorf("InstallPatterns bad = %v, want one naming kit.yml", bad)
	}
}

func TestDeniedFlag(t *testing.T) {
	cfg := &Config{DenyFlags: []string{"--fix", "--watch"}}
	for words, want := range map[string]string{
		"eslint --fix .":                 "--fix",
		"vitest --watch=true":            "--watch",
		"vitest run --watch=false":       "",
		"eslint --fix-dry-run .":         "",
		"prettier --check . --watch=off": "",
	} {
		if got := cfg.DeniedFlag(strings.Fields(words)); got != want {
			t.Errorf("%q: %q, want %q", words, got, want)
		}
	}
}

func TestNegativeReplyLimitsWarn(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "reply_limits:\n  modes: {terse: {chat: -5, explain: 80}}\n  write: {commit: -1}\nsize_budgets: {plan: 1500, post: -3}\n")
	_, warnings, err := Load(Paths{Base: base})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		got = append(got, w.Err.Error())
	}
	want := `reply_limits: modes.terse.chat is -5; a ceiling is 0 (off) or more|reply_limits: write.commit is -1; a ceiling is 0 (off) or more|size_budgets: post is -3; a budget is 0 (off) or more`
	if strings.Join(got, "|") != want {
		t.Errorf("warnings = %q, want %q", got, want)
	}
}

func TestUnknownClaimKindWarns(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "claims:\n  only: [post, chat, posts]\n")
	_, warnings, err := Load(Paths{Base: base})
	if err != nil {
		t.Fatal(err)
	}
	want := `claims: only has "posts"; a kind is one of plan, report, scratch, post, chat`
	if len(warnings) != 1 || warnings[0].Err.Error() != want {
		t.Errorf("warnings = %v, want %q", warnings, want)
	}
}

func TestUnknownRuleNoteMomentWarns(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "rule_notes:\n  source: [a.md]\n  sources: [b.md]\n")
	_, warnings, err := Load(Paths{Base: base})
	if err != nil {
		t.Fatal(err)
	}
	want := `rule_notes: "sources" is no moment, so its files are never sent; a moment is one of planning, source, markdown, ui, commit, report`
	if len(warnings) != 1 || warnings[0].Err.Error() != want {
		t.Errorf("warnings = %v, want %q", warnings, want)
	}
}

func TestBrokenSlopRulesWarn(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", `slop:
  block_tiers: [1, 3]
  rules:
    - {id: ok, tier: 1, match: 'x', fix: cut}
    - {id: ok, tier: 4, on: [email], match: '(', fix: cut}
    - {tier: 2, match: 'y'}
    - {id: dense, tier: 3, match: 'z'}
`)
	_, warnings, err := Load(Paths{Base: base})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		got = append(got, w.Err.Error())
	}
	want := []string{
		`slop.rules ok: id repeated`,
		`slop.rules ok: tier 4; a tier is 1, 2, or 3`,
		`slop.rules ok: "email" is no surface (file, commit, pr, report, chat, ui)`,
		`slop.rules ok: match doesn't compile: "("`,
		`slop.rules #3: no id`,
		`slop.rules #3: a tier 2 rule needs a fix`,
		`slop.block_tiers: 3; only tiers 1 and 2 block`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("warnings =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestEmptyOnEditCmdWarns(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "on_edit:\n  - globs: [\"*.toml\"]\n    run: [{cmd: \"taplo fmt {file}\"}, {cmd: \" \"}]\n")
	cfg, warnings, err := Load(Paths{Base: base})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		got = append(got, w.Err.Error())
	}
	want := `on_edit: the rule for ["*.toml"] has a run entry with no cmd (entry 2 of 2); it's dropped`
	if strings.Join(got, "|") != want {
		t.Errorf("warnings = %q, want %q", got, want)
	}
	if run := cfg.OnEdit[0].Run; len(run) != 1 || run[0].Cmd != "taplo fmt {file}" {
		t.Errorf("run = %v, want only the taplo entry", run)
	}
}

func TestUnknownKeysWarnWithTheirFile(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "protected_branches: [main]\non_edit:\n  - globs: [a]\n    signal_fies: [a]\n")
	overlay := write(t, dir, "over.yml", "protected_brnches: [dev]\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 2 {
		t.Fatalf("want 2 warnings, got %v", warnings)
	}
	if warnings[0].File != base || !strings.Contains(warnings[0].Err.Error(), "signal_fies") {
		t.Errorf("first warning = %s", warnings[0])
	}
	if warnings[1].File != overlay || !strings.Contains(warnings[1].Err.Error(), "protected_brnches") {
		t.Errorf("second warning = %s", warnings[1])
	}
	if strings.Join(cfg.ProtectedBranches, ",") != "main" {
		t.Errorf("a misspelled overlay key must not change anything: %v", cfg.ProtectedBranches)
	}
}

// With a ClaudeDir, Load serves its cached result until a file changes: a
// cached load matches a fresh one, warnings included, and an overlay
// written, edited, or removed is seen on the next load.
func TestLoadCacheFollowsTheFiles(t *testing.T) {
	dir := t.TempDir()
	p := Paths{ClaudeDir: dir, Base: write(t, dir, "kit.yml", "protected_branches: [main]\n"), Overlay: filepath.Join(dir, "over.yml")}
	branches := func(wantWarnings int) string {
		t.Helper()
		cfg, warnings, err := Load(p)
		if err != nil || len(warnings) != wantWarnings {
			t.Fatalf("err=%v warnings=%v, want %d", err, warnings, wantWarnings)
		}
		return strings.Join(cfg.ProtectedBranches, ",")
	}
	if got := branches(0); got != "main" {
		t.Fatalf("first load = %s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "cache", "config.gob")); err != nil {
		t.Fatalf("no cache written: %v", err)
	}
	if got := branches(0); got != "main" {
		t.Errorf("cached load = %s", got)
	}
	write(t, dir, "over.yml", "protected_branches: [dev]\nprotected_brnches: [x]\n")
	for range 2 { // fresh, then cached
		if got := branches(1); got != "main,dev" {
			t.Errorf("after the overlay appears = %s", got)
		}
	}
	write(t, dir, "over.yml", "protected_branches: [release]\n")
	if got := branches(0); got != "main,release" {
		t.Errorf("after the overlay changes = %s", got)
	}
	if err := os.Remove(p.Overlay); err != nil {
		t.Fatal(err)
	}
	if got := branches(0); got != "main" {
		t.Errorf("after the overlay goes = %s", got)
	}
}

func TestDefaultsAndMissingOverlay(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "tools: [rg]\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: filepath.Join(dir, "absent.yml")})
	if err != nil || len(warnings) > 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if cfg.LogMaxLines != 10000 || cfg.GateTimeout != 90 {
		t.Errorf("defaults: log_max_lines=%d gate_timeout=%d", cfg.LogMaxLines, cfg.GateTimeout)
	}
}

// A retention below a day would empty every scratch folder daily, so it
// falls back to the default.
func TestScratchDays(t *testing.T) {
	for overlay, want := range map[string]int{"scratch_days: 3\n": 3, "scratch_days: 0\n": 14, "scratch_days: -1\n": 14, "tools: [rg]\n": 14} {
		dir := t.TempDir()
		cfg, _, err := Load(Paths{Base: write(t, dir, "kit.yml", "tools: [jq]\n"), Overlay: write(t, dir, "over.yml", overlay)})
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ScratchDays != want {
			t.Errorf("%q: scratch_days = %d, want %d", overlay, cfg.ScratchDays, want)
		}
	}
}

func TestLoadBaseIgnoresTheOverlay(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "chat_bundle:\n  skills: [alpha]\n")
	overlay := write(t, dir, "over.yml", "chat_bundle:\n  skills: [beta]\n")
	cfg, warnings, err := LoadBase(Paths{Base: base, Overlay: overlay})
	if err != nil || len(warnings) > 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if !slices.Equal(cfg.ChatBundle.Skills, []string{"alpha"}) || cfg.Tag != "base" {
		t.Errorf("skills %v, tag %q", cfg.ChatBundle.Skills, cfg.Tag)
	}
}

func TestResolveCheckoutIgnoresThePluginRoot(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	exe := write(t, filepath.Join(dir, "bin"), "kit", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", t.TempDir())

	p, err := ResolveCheckout(exe)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "kit.yml"); p.Root != dir || p.Base != want {
		t.Errorf("root %q, base %q, want %q and %q", p.Root, p.Base, dir, want)
	}
}

func TestEmptyOrCommentOnlyOverlayIsQuiet(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "tools: [rg]\n")
	for _, body := range []string{"", "# nothing yet\n"} {
		overlay := write(t, dir, "over.yml", body)
		if _, warnings, err := Load(Paths{Base: base, Overlay: overlay}); err != nil || len(warnings) > 0 {
			t.Errorf("overlay %q: err=%v warnings=%v", body, err, warnings)
		}
	}
}

// A type error only surfaces after the merge (a scalar replaces the base's
// list), and used to nil the whole config, switching every guard off.
func TestOverlayThatBreaksTheMergeFallsBackToBase(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "protected_branches: [main]\n")
	overlay := write(t, dir, "over.yml", "protected_branches: main\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cfg.ProtectedBranches, ",") != "main" {
		t.Errorf("protected_branches = %v", cfg.ProtectedBranches)
	}
	if cfg.Tag != "base" {
		t.Errorf("tag = %q, want base", cfg.Tag)
	}
	ignored := false
	for _, w := range warnings {
		ignored = ignored || (w.File == overlay && strings.HasPrefix(w.Err.Error(), "ignored: "))
	}
	if !ignored {
		t.Errorf("no ignored-overlay warning without a preset in %v", warnings)
	}
}

// With a preset, the warning says the preset is dropped too.
func TestOverlayThatBreaksTheMergeNamesItsPreset(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "presets"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "presets"), "light.yml", "step_pause: plan\n")
	base := write(t, dir, "kit.yml", "protected_branches: [main]\n")
	overlay := write(t, dir, "over.yml", "preset: light\nprotected_branches: main\n")
	_, warnings, err := Load(Paths{Root: dir, Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(warnings, func(w Warning) bool {
		return w.File == overlay && strings.HasPrefix(w.Err.Error(), "ignored, with the preset: ")
	}) {
		t.Errorf("no ignored-with-the-preset warning in %v", warnings)
	}
}

// kit config prints what Load uses: an overlay Load drops for breaking the
// merge is left out of Merged too.
func TestMergedLeavesOutAnOverlayThatBreaksTheMerge(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "protected_branches: [main]\n")
	overlay := write(t, dir, "over.yml", "protected_branches: main\n")
	doc, err := Merged(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	value := mappingValue(doc, "protected_branches")
	if value == nil || value.Kind != yaml.SequenceNode || value.LineComment != "kit.yml" {
		t.Errorf("protected_branches = %+v; want kit.yml's list, set by kit.yml alone", value)
	}
}

func TestBrokenOverlayIsIgnoredWithAWarning(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "protected_branches: [main]\n")
	overlay := write(t, dir, "over.yml", "protected_branches: [unclosed\n")
	cfg, warnings, err := Load(Paths{Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0].File != overlay {
		t.Fatalf("warnings = %v", warnings)
	}
	if strings.Join(cfg.ProtectedBranches, ",") != "main" {
		t.Errorf("protected_branches = %v", cfg.ProtectedBranches)
	}
}

func TestSessionFile(t *testing.T) {
	p := Paths{ClaudeDir: "/h"}
	if got := p.SessionFile("skills-loaded", "s1", "bash-patterns"); got != "/h/cache/skills-loaded/s1-bash-patterns" {
		t.Errorf("got %q", got)
	}
	if got := p.SessionFile("plan-active", "s1"); got != "/h/cache/plan-active/s1" {
		t.Errorf("got %q", got)
	}
	for _, bad := range []string{"", "../x", `a\b`} {
		if got := p.SessionFile("plan-active", bad); got != "" {
			t.Errorf("session %q: %q, want none", bad, got)
		}
	}
	// A part from a payload, a tool name or an agent id, is held to the same.
	for _, bad := range []string{"../../x", `a\b`, "mcp/x"} {
		if got := p.SessionFile("claims", "s1", "tool", bad); got != "" {
			t.Errorf("part %q: %q, want none", bad, got)
		}
	}
}

func TestIsScratch(t *testing.T) {
	pad := fmt.Sprintf("/tmp/claude-%d/-Users-u-repo/1234-session", os.Getuid())
	for path, want := range map[string]bool{
		"/repo/.claude/scratch":            true,
		"/repo/.claude/scratch/":           true,
		"/repo/.claude/scratch/a/b.md":     true,
		"/home/u/.claude/scratch/x.log":    true,
		"/repo/src/scratch/x.go":           false,
		"/repo/scratch/x.go":               false,
		"/repo/.claude/scratchpad/x":       false,
		"/repo/.claude/scratch/../src/x":   false,
		"/repo/.claude/plans/scratch.md":   false,
		"/home/u/.config/claude/scratch":   true,
		"/home/u/.config/claude/scratch/r": true,
		"/home/u/.config/claude/scratchy":  false,
		// Claude Code's session scratchpad, for this user only.
		pad + "/scratchpad":                 true,
		pad + "/scratchpad/wt1/m":           true,
		"/private" + pad + "/scratchpad/x":  true,
		pad + "/tasks/a.output":             false,
		pad + "/scratchpad/../tasks/x":      false,
		"/tmp/claude-0/-p/s/scratchpad/x":   os.Getuid() == 0,
		"/repo/tmp" + pad + "/scratchpad/x": false,
	} {
		if got := (Paths{ClaudeDir: "/home/u/.config/claude"}).IsScratch(path); got != want {
			t.Errorf("IsScratch(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestAMissingRuleNoteFileWarns(t *testing.T) {
	dir := t.TempDir()
	base := write(t, dir, "kit.yml", "rule_notes:\n  source: [there.md]\n")
	write(t, dir, "there.md", "x")
	overlay := write(t, dir, "over.yml", "rule_notes:\n  source: [typo.md]\n")
	_, warnings, err := Load(Paths{Root: dir, Base: base, Overlay: overlay})
	if err != nil {
		t.Fatal(err)
	}
	want := `rule_notes: source names "typo.md", which isn't a file under the kit's root, so it's left out`
	if len(warnings) != 1 || warnings[0].File != overlay || warnings[0].Err.Error() != want {
		t.Errorf("warnings = %v, want %q for the overlay", warnings, want)
	}
}
