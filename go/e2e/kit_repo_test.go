package e2e

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/codegraph"
	"github.com/ku5ic/claude-kit/go/internal/compress"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hooks"
	"github.com/ku5ic/claude-kit/go/internal/kitcmd"
	"github.com/ku5ic/claude-kit/go/internal/md"
	"github.com/ku5ic/claude-kit/go/internal/slop"
	"github.com/ku5ic/claude-kit/go/internal/sources"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
	"github.com/ku5ic/claude-kit/go/internal/weaken"
)

// TestKitRepo checks the kit's own files agree with each other: what kit.yml
// names exists, skill and agent frontmatter is valid, and two skills that
// share a report shape still share it.
func TestKitRepo(t *testing.T) {
	t.Parallel()
	t.Run("kit.yml holds only known keys", func(t *testing.T) {
		_, warnings, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil || len(warnings) > 0 {
			t.Errorf("err=%v warnings=%v", err, warnings)
		}
	})

	t.Run("every /config choice in plugin.json is a value the kit accepts, and every row is titled Kit: and short", func(t *testing.T) {
		// A longer description is a wall of text in /config; its details go in
		// docs/configuration.md.
		const maxWords = 35
		var manifest struct {
			UserConfig map[string]struct {
				Title       string   `json:"title"`
				Description string   `json:"description"`
				Options     []string `json:"options"`
				Default     any      `json:"default"`
			} `json:"userConfig"`
		}
		data, err := os.ReadFile(filepath.Join(kitRoot, ".claude-plugin", "plugin.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &manifest); err != nil {
			t.Fatal(err)
		}
		presets, err := filepath.Glob(filepath.Join(kitRoot, "presets", "*.yml"))
		if err != nil {
			t.Fatal(err)
		}
		var presetNames []string
		for _, path := range presets {
			presetNames = append(presetNames, strings.TrimSuffix(filepath.Base(path), ".yml"))
		}
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml")})
		if err != nil {
			t.Fatal(err)
		}
		pickers := map[string][]string{
			"preset":       presetNames,
			"step_pause":   config.StepPauses,
			"receipt":      config.Receipts,
			"reply_length": slices.Collect(maps.Keys(cfg.ReplyLimits.Modes)),
			"easy_read":    config.EasyReads,
		}
		for key, choices := range config.Rows {
			pickers[key] = slices.Collect(maps.Keys(choices))
		}
		for key, accepted := range pickers {
			option, ok := manifest.UserConfig[key]
			if !ok {
				t.Errorf("userConfig has no %s row", key)
				continue
			}
			if option.Default != "default" || !slices.Contains(option.Options, "default") {
				t.Errorf("%s: default %v, options %v, want a default choice that's also the default", key, option.Default, option.Options)
			}
			for _, choice := range option.Options {
				if choice != "default" && !slices.Contains(accepted, choice) {
					t.Errorf("%s offers %q, which the kit doesn't accept (%v)", key, choice, accepted)
				}
			}
			for _, choice := range accepted {
				if !slices.Contains(option.Options, choice) {
					t.Errorf("%s doesn't offer %q, which the kit accepts", key, choice)
				}
			}
		}
		for key, option := range manifest.UserConfig {
			if _, isMod := option.Default.(bool); !isMod && pickers[key] == nil {
				t.Errorf("%s: no code reads this row", key)
			}
			if !strings.HasPrefix(option.Title, "Kit: ") {
				t.Errorf("%s: title %q doesn't start with \"Kit: \"", key, option.Title)
			}
			words := len(strings.Fields(option.Description))
			if words == 0 || words > maxWords {
				t.Errorf("%s: description has %d words, want 1 to %d", key, words, maxWords)
			}
			for _, choice := range option.Options {
				if !strings.Contains(option.Description, choice+":") {
					t.Errorf("%s: description doesn't say what %q does", key, choice)
				}
			}
		}
	})

	t.Run("each stack's test-file globs name its test files, not sources", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		notCode := func(path string) bool { return !weaken.IsCode(cfg.WeakenedChecks, path) }
		isTest := func(path string) bool { return weaken.IsTest(cfg.WeakenedChecks, path) }
		for _, stack := range []struct {
			name   string
			isTest func(string) bool
			paths  map[string]bool
		}{
			{"Java: test classes, not production files that start with Test", notCode, map[string]bool{
				"src/test/java/com/acme/TestStrings.java":   true,
				"src/test/java/com/acme/StringsTest.java":   true,
				"src/main/java/com/acme/Testimonial.java":   false,
				"src/main/java/com/acme/Testing/Util.java":  false,
				"src/main/java/com/acme/TestimonialBo.java": false,
			}},
			{"Kotlin: Surefire's test classes, not production files that start with Test", notCode, map[string]bool{
				"src/test/kotlin/com/acme/TestStrings.kt":      true,
				"src/test/kotlin/com/acme/StringsTest.kt":      true,
				"src/test/kotlin/com/acme/StringsTests.kt":     true,
				"src/commonTest/kotlin/com/acme/IoTestCase.kt": true,
				"src/main/kotlin/com/acme/Testimonial.kt":      false,
				"build.gradle.kts":                             false,
			}},
			{"C#: files in a .Tests project, not a project named for tests", isTest, map[string]bool{
				"PrimeService.Tests/PrimeService_IsPrimeShould.cs": true,
				"tests/PrimeService.Tests/Services/UnitTest1.cs":   true,
				"src/PrimeService/PrimeService.cs":                 false,
				"src/TestsRunner/Program.cs":                       false,
				"PrimeService.Tests/PrimeService.Tests.csproj":     false,
			}},
			{"C and C++: GoogleTest, Catch2, and Ceedling files, not sources", isTest, map[string]bool{
				"src/hello_test.cc":              true,
				"samples/sample1_unittest.cc":    true,
				"tests/SelfTest/Misc.tests.cpp":  true,
				"test/test_some_functionality.c": true,
				"src/contest.c":                  false,
				"src/latest.cc":                  false,
				"include/test_utils.h":           false,
			}},
			{"Rust: integration tests, not sources", isTest, map[string]bool{
				"tests/integration.rs":        true,
				"crates/core/tests/parse.rs":  true,
				"src/lib.rs":                  false,
				"src/contests/score.rs":       false,
				"crates/core/src/tests_ui.rs": false,
			}},
			{"Ruby: RSpec and Minitest files, not lib files ending in test", notCode, map[string]bool{
				"spec/models/user_spec.rb": true,
				"test/models/user_test.rb": true,
				"test/test_user.rb":        true,
				"lib/contest.rb":           false,
				"lib/testing.rb":           false,
			}},
		} {
			for path, test := range stack.paths {
				if stack.isTest(path) != test {
					t.Errorf("%s: weakened_checks: %s is a test file = %v, want %v", stack.name, path, !test, test)
				}
				if slices.Contains(stackctx.FileMapSkills(cfg.SkillFileMap, path), "test-patterns") != test {
					t.Errorf("%s: skill_file_map: %s loads test-patterns = %v, want %v", stack.name, path, !test, test)
				}
			}
		}
	})

	t.Run("a file loads its language's packs, and no neighbor's", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			path       string
			has, lacks []string
		}{
			{"src/lib/Counter.svelte", []string{"svelte-patterns"}, nil},
			{"include/app.h", []string{"c-patterns", "cpp-patterns"}, nil},
			{"src/app.c", []string{"c-patterns"}, []string{"cpp-patterns"}},
			{"src/app.cpp", []string{"cpp-patterns"}, []string{"c-patterns"}},
			{"db/migrate/001_init.sql", []string{"engineering-fundamentals", "sql-patterns"}, nil},
		} {
			got := stackctx.FileMapSkills(cfg.SkillFileMap, tc.path)
			for _, pack := range tc.has {
				if !slices.Contains(got, pack) {
					t.Errorf("%s loads %v, which lacks %s", tc.path, got, pack)
				}
			}
			for _, pack := range tc.lacks {
				if slices.Contains(got, pack) {
					t.Errorf("%s loads %v, which has %s", tc.path, got, pack)
				}
			}
		}
	})

	t.Run("a framework's declared dependency suggests its skill", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ manifest, body, skill string }{
			{"Gemfile.lock", "GEM\n  remote: https://rubygems.org/\n  specs:\n    rails (8.1.4.1)\n", "rails-patterns"},
			{"Gemfile.lock", "GEM\n  remote: https://rubygems.org/\n  specs:\n    sinatra (4.2.2)\n", "sinatra-patterns"},
			{"Gemfile.lock", "GEM\n  remote: https://rubygems.org/\n  specs:\n    grape (4.1.0)\n", "grape-patterns"},
			{"pom.xml", "<project><parent><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-parent</artifactId></parent></project>", "spring-boot-patterns"},
			{"build.gradle.kts", "dependencies {\n  implementation(\"org.springframework.boot:spring-boot-starter-webmvc\")\n}\n", "spring-boot-patterns"},
			{"Api.csproj", "<Project Sdk=\"Microsoft.NET.Sdk.Web\">\n</Project>\n", "aspnet-core-patterns"},
			{"composer.json", `{"require": {"php": "^8.4", "laravel/framework": "^12.0"}}`, "laravel-patterns"},
			{"package.json", `{"dependencies": {"express": "^5.1.0"}}`, "express-patterns"},
			{"package.json", `{"devDependencies": {"@angular/build": "^22.0.0", "@angular/cli": "^22.0.0"}}`, "angular-patterns"},
			{"pyproject.toml", "[project]\nname = \"app\"\ndependencies = [\"Flask>=3.1\"]\n", "flask-patterns"},
			{"package.json", `{"devDependencies": {"svelte": "^5.40.0"}}`, "svelte-patterns"},
			{"package.json", `{"dependencies": {"@nestjs/core": "^11.0.0", "@nestjs/common": "^11.0.0"}}`, "nestjs-patterns"},
			{"Lib.csproj", "<Project Sdk=\"Microsoft.NET.Sdk\"><ItemGroup><FrameworkReference Include=\"Microsoft.AspNetCore.App\" /></ItemGroup></Project>\n", "aspnet-core-patterns"},
		} {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, tc.manifest), []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			declared := sources.Declared(dir)
			if !slices.ContainsFunc(cfg.DependencySkills, func(r config.DependencyRule) bool {
				return slices.Contains(r.Skills, tc.skill) && slices.ContainsFunc(r.Deps, declared.Has)
			}) {
				t.Errorf("%s declaring %q suggests no %s", tc.manifest, tc.body, tc.skill)
			}
		}
	})

	t.Run("every skill kit.yml names exists, and every suggested skill has a trigger", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		exists := func(skill string) bool {
			info, err := os.Stat(filepath.Join(kitRoot, "skills", skill))
			return err == nil && info.IsDir()
		}
		mapped := map[string][]string{}
		for _, rule := range cfg.SkillFileMap {
			mapped["skill_file_map"] = append(mapped["skill_file_map"], rule.Skills...)
		}
		for _, rule := range cfg.DependencySkills {
			mapped["dependency_skills"] = append(mapped["dependency_skills"], rule.Skills...)
		}
		for key, skills := range mapped {
			for _, skill := range skills {
				if !exists(skill) {
					t.Errorf("%s names %q, which has no skills/ directory", key, skill)
				}
				if !slices.Contains(cfg.GlobalSkills, skill) && cfg.SkillTriggers[skill] == "" {
					t.Errorf("%s suggests %q, but skill_triggers has no entry for it", key, skill)
				}
			}
		}
		for skill := range cfg.SkillTriggers {
			if !exists(skill) {
				t.Errorf("skill_triggers names %q, which has no skills/ directory", skill)
			}
		}
	})

	t.Run("skill and agent frontmatter pins only valid aliases, never model and effort together on a skill", func(t *testing.T) {
		files, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "SKILL.md"))
		agents, _ := filepath.Glob(filepath.Join(kitRoot, "agents", "*.md"))
		models := []string{"fable", "opus", "sonnet", "haiku", "best", "opusplan", "sonnet[1m]", "opus[1m]", "inherit", "default"}
		efforts := []string{"low", "medium", "high", "xhigh", "max"}
		// A dated id goes stale on every release; an alias always resolves.
		dated := regexp.MustCompile(`^claude-([a-z]+-)?[0-9]`)
		for _, file := range append(files, agents...) {
			rel, _ := filepath.Rel(kitRoot, file)
			front, ok := frontmatter(Read(t, file))
			if !ok {
				t.Errorf("%s: no frontmatter", rel)
				continue
			}
			model, effort := front["model"], front["effort"]
			switch {
			case model != "" && dated.MatchString(model):
				t.Errorf("%s: model %q is a dated pin; use an alias", rel, model)
			case model != "" && !slices.Contains(models, model) && !strings.HasPrefix(model, "claude-"):
				t.Errorf("%s: unknown model %q", rel, model)
			}
			if effort != "" && !slices.Contains(efforts, effort) {
				t.Errorf("%s: unknown effort %q", rel, effort)
			}
			if model == "haiku" && effort != "" {
				t.Errorf("%s: haiku takes no effort", rel)
			}
			// Claude Code drops a skill's model override when it also sets effort.
			if strings.HasPrefix(rel, "skills/") && model != "" && effort != "" {
				t.Errorf("%s: sets both model and effort; keep one", rel)
			}
		}
	})

	t.Run("every agent caps its turns and has a color Claude Code draws", func(t *testing.T) {
		agents, _ := filepath.Glob(filepath.Join(kitRoot, "agents", "*.md"))
		if len(agents) == 0 {
			t.Fatal("no agents found")
		}
		// code.claude.com/docs/en/sub-agents, Supported frontmatter fields.
		colors := []string{"red", "blue", "green", "yellow", "purple", "orange", "pink", "cyan"}
		for _, file := range agents {
			rel, _ := filepath.Rel(kitRoot, file)
			front, _ := frontmatter(Read(t, file))
			if n, err := strconv.Atoi(front["maxTurns"]); err != nil || n < 1 {
				t.Errorf("%s: maxTurns %q isn't a number of turns", rel, front["maxTurns"])
			}
			if !slices.Contains(colors, front["color"]) {
				t.Errorf("%s: color %q isn't one Claude Code documents", rel, front["color"])
			}
		}
	})

	// Set from the sizes after sources moved out; step 18's rewrite lowers them.
	const maxDescription, maxSkill = 200, 5 * 1024
	// The skills that aren't reference skills, so keep no sources.md;
	// skills/meta-refresh/SKILL.md points here for the list.
	// A procedure skill (isProcedure) keeps its sources too
	// (skills/meta-skill/SKILL.md, Rules), and its SKILL.md loads only
	// when it's started, so no size budget holds it.
	exempt := []string{"investigate", "report-format", "kit-rules", "slop-patterns"}
	t.Run("a reference skill keeps its sources in sources.md and fits its budget", func(t *testing.T) {
		// Reference skills with no version-dependent content: no sources.md,
		// and /meta-refresh takes them only when named.
		unversioned := []string{
			"engineering-fundamentals",
			// Procedure skills whose practice another skill owns: the stack
			// pattern skills, wcag-audit, slop-patterns, code-host-patterns,
			// engineering-fundamentals' thresholds, or meta-skill's and
			// meta-prompt's criteria.
			"audit-a11y", "audit-debt", "audit-skills", "audit-slop", "audit-tests", "pr-publish", "unslop",
			// Procedure skills that run only the kit's own steps, with no
			// outside practice to cite.
			"audit-all", "audit-doc-drift", "audit-verify", "code-impact", "code-tour", "meta-refresh",
			"write-devnote", "write-explainer",
		}
		url := regexp.MustCompile(`https?://`)
		dirs, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "SKILL.md"))
		for _, skill := range dirs {
			dir := filepath.Dir(skill)
			text := Read(t, skill)
			front, _ := frontmatter(text)
			procedure := isProcedure(filepath.Base(dir))
			refs, _ := filepath.Glob(filepath.Join(dir, "reference", "*.md"))
			if slices.Contains(exempt, filepath.Base(dir)) {
				continue
			}
			rel, _ := filepath.Rel(kitRoot, skill)
			// /meta-refresh reads it for every skill outside exempt.
			if _, err := os.Stat(filepath.Join(dir, "sources.md")); err != nil && !slices.Contains(unversioned, filepath.Base(dir)) {
				t.Errorf("%s: no sources.md; add it, or the skill to exempt if it's not a reference skill", rel)
			} else if err == nil && slices.Contains(unversioned, filepath.Base(dir)) {
				t.Errorf("%s: has a sources.md, so /meta-refresh must take it; drop it from unversioned", rel)
			}
			if n := len(front["description"]); !procedure && (n == 0 || n > maxDescription) {
				t.Errorf("%s: description is %d characters, want 1 to %d", rel, n, maxDescription)
			}
			if !procedure && len(text) > maxSkill {
				t.Errorf("%s: %d bytes, over the %d-byte budget", rel, len(text), maxSkill)
			}
			// The two skills that write and refresh sources.md name it.
			if strings.Contains(text, "sources.md") && !slices.Contains([]string{"meta-skill", "meta-refresh"}, filepath.Base(dir)) {
				t.Errorf("%s: names sources.md, which a session must never load", rel)
			}
			for _, file := range append(refs, skill) {
				rel, _ := filepath.Rel(kitRoot, file)
				for n, line := range proseLines(Read(t, file)) {
					if line == "## References" || line == "## Version notes" || url.MatchString(line) {
						t.Errorf("%s:%d: a source belongs in sources.md: %s", rel, n, line)
					}
				}
			}
		}
	})

	// Every session and agent pays for all of them, whatever its stack.
	t.Run("the pattern skills' descriptions fit one budget together", func(t *testing.T) {
		const maxTogether = 5000
		together := 0
		dirs, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*-patterns", "SKILL.md"))
		for _, skill := range dirs {
			front, _ := frontmatter(Read(t, skill))
			together += len(front["description"])
		}
		if together == 0 || together > maxTogether {
			t.Errorf("%d descriptions hold %d characters, want 1 to %d: say what the skill is and when to load it, and no topics", len(dirs), together, maxTogether)
		}
	})

	t.Run("a reference file over 100 lines opens with a Contents line", func(t *testing.T) {
		const maxLines, head = 100, 10
		refs, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "reference", "*.md"))
		local, _ := filepath.Glob(filepath.Join(kitRoot, ".claude", "skills", "*", "reference", "*.md"))
		for _, ref := range append(refs, local...) {
			text := Read(t, ref)
			if strings.Count(strings.TrimSuffix(text, "\n")+"\n", "\n") <= maxLines {
				continue
			}
			if !slices.ContainsFunc(strings.SplitN(text, "\n", head+1)[:head], func(l string) bool { return strings.HasPrefix(l, "Contents") }) {
				rel, _ := filepath.Rel(kitRoot, ref)
				t.Errorf("%s: over %d lines with no Contents line in its first %d (skills/meta-skill/reference/skill-authoring.md)", rel, maxLines, head)
			}
		}
	})

	t.Run("kit-rules' SKILL.md, whose hard rules a compaction carries over, fits the same budget", func(t *testing.T) {
		if n := len(Read(t, filepath.Join(kitRoot, "skills", "kit-rules", "SKILL.md"))); n > maxSkill {
			t.Errorf("skills/kit-rules/SKILL.md: %d bytes, over the %d-byte budget", n, maxSkill)
		}
	})

	t.Run("every cited file and rules section exists", func(t *testing.T) {
		for _, bad := range brokenPointers(t) {
			t.Error(bad)
		}
	})

	t.Run("kit.yml's JS and TS extension lists cover the Go sets", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		// A list holding a language's base extension holds all of its.
		langs := map[string][]string{"js": codegraph.JSExtensions, "ts": codegraph.TSExtensions}
		covers := func(what string, exts []string) {
			for base, set := range langs {
				if !slices.Contains(exts, base) {
					continue
				}
				for _, e := range set {
					if !slices.Contains(exts, e) {
						t.Errorf("%s lists %s but not %s", what, base, e)
					}
				}
			}
		}
		// skill_file_map: per skill, the basename globs of every rule naming it.
		bySkill := map[string][]string{}
		for _, rule := range cfg.SkillFileMap {
			for _, g := range rule.Globs {
				if ext, ok := strings.CutPrefix(g, "*."); ok && rule.On == "basename" {
					for _, skill := range rule.Skills {
						bySkill[skill] = append(bySkill[skill], ext)
					}
				}
			}
		}
		for skill, exts := range bySkill {
			covers("skill_file_map for "+skill, exts)
		}
	})

	// SKILL.md names only the rules Claude breaks most, so a block's message is
	// the only place the others say what to write instead.
	t.Run("a blocking slop rule carries its fix, and SKILL.md names no rule that's gone", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{"vocabulary"} // the word list's, which no rule entry holds
		for _, rule := range cfg.Slop.Rules {
			ids = append(ids, rule.ID)
			if slices.Contains(cfg.Slop.BlockTiers, rule.Tier) && rule.Fix == "" {
				t.Errorf("kit.d/slop.yml: blocking rule %s has no fix", rule.ID)
			}
		}
		_, table, _ := strings.Cut(Read(t, filepath.Join(kitRoot, "skills", "slop-patterns", "SKILL.md")), "| Habit |")
		table, _, _ = strings.Cut(table, "\n\n")
		rows := regexp.MustCompile("`([a-z-]+)`").FindAllStringSubmatch(table, -1)
		if len(rows) == 0 {
			t.Error("skills/slop-patterns/SKILL.md: no rule in its table")
		}
		for _, row := range rows {
			if !slices.Contains(ids, row[1]) {
				t.Errorf("skills/slop-patterns/SKILL.md names %s, no rule in kit.d/slop.yml", row[1])
			}
		}
	})

	// Where a language lives in the kit: every language code-graph reads
	// imports of, the slop guard reads comments of and skill_file_map
	// loads engineering-fundamentals for. /add-language follows this list.
	t.Run("every language code-graph scans is read by slop and skill_file_map", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		for _, ext := range codegraph.Extensions() {
			file := "a" + ext
			if !slop.Reads(file) {
				t.Errorf("slop has no comment syntax for %s (go/internal/slop/segments.go)", ext)
			}
			if !slices.Contains(stackctx.FileMapSkills(cfg.SkillFileMap, file), "engineering-fundamentals") {
				t.Errorf("skill_file_map loads engineering-fundamentals for no %s file (kit.yml)", ext)
			}
		}
	})

	t.Run("a skill with a Before | Read table links every reference it has", func(t *testing.T) {
		skills, err := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		gated := 0
		for _, skillMD := range skills {
			text := Read(t, skillMD)
			if !strings.Contains(text, "| Before ") {
				continue
			}
			gated++
			refs, _ := filepath.Glob(filepath.Join(filepath.Dir(skillMD), "reference", "*.md"))
			for _, ref := range refs {
				if !strings.Contains(text, "](reference/"+filepath.Base(ref)+")") {
					t.Errorf("%s doesn't link reference/%s, so no row ever sends Claude to it", skillMD, filepath.Base(ref))
				}
			}
		}
		if gated == 0 {
			t.Fatal("no skill has a Before | Read table")
		}
	})

	t.Run("a pattern skill holds the four standard files, each linked from its table", func(t *testing.T) {
		// Its topic files own a row in CLAUDE.md's table, so it keeps them.
		owners := []string{"test-patterns"}
		standard := []string{"upgrades.md", "anti-patterns.md", "practices.md", "tooling.md"}
		skills, err := filepath.Glob(filepath.Join(kitRoot, "skills", "*-patterns", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, skillMD := range skills {
			name := filepath.Base(filepath.Dir(skillMD))
			if slices.Contains(exempt, name) || slices.Contains(owners, name) {
				continue
			}
			var rows []string
			for line := range strings.Lines(Read(t, skillMD)) {
				if strings.HasPrefix(line, "|") {
					rows = append(rows, line)
				}
			}
			var missing []string
			for _, file := range standard {
				_, statErr := os.Stat(filepath.Join(filepath.Dir(skillMD), "reference", file))
				link := "](reference/" + file + ")"
				inTable := slices.ContainsFunc(rows, func(row string) bool { return strings.Contains(row, link) })
				if statErr != nil || !inTable {
					missing = append(missing, file)
				}
			}
			if len(missing) > 0 {
				t.Errorf("%s: no linked reference/%s", name, strings.Join(missing, ", reference/"))
			}
		}
	})

	// A file with a narrower row of its own gets skipped before an edit it
	// covers, so the files every edit needs share the first row.
	t.Run("a pattern skill's first row links every file an ordinary edit needs", func(t *testing.T) {
		// A file only a special job needs, such as an upgrade, keeps its row.
		apart := map[string]string{
			"c-patterns": "practices.md", "code-host-patterns": "practices.md",
			"git-patterns": "upgrades.md", "logging-patterns": "upgrades.md",
			"monitoring-patterns": "upgrades.md", "security-patterns": "upgrades.md",
		}
		skills, err := filepath.Glob(filepath.Join(kitRoot, "skills", "*-patterns", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, skillMD := range append(skills, filepath.Join(kitRoot, "templates", "pattern-skill", "SKILL.md")) {
			name := filepath.Base(filepath.Dir(skillMD))
			if slices.Contains(exempt, name) {
				continue
			}
			files := []string{"upgrades.md", "anti-patterns.md", "practices.md"}
			if name == "test-patterns" {
				files = []string{"anti-patterns.md", "principles.md"}
			}
			_, table, _ := strings.Cut(Read(t, skillMD), "\n| ---")
			_, rows, _ := strings.Cut(table, "\n")
			first, _, _ := strings.Cut(rows, "\n")
			for _, file := range files {
				if linked := strings.Contains(first, "](reference/"+file+")"); linked == (file == apart[name]) {
					t.Errorf("%s: first row links reference/%s: %v, want %v", name, file, linked, !linked)
				}
			}
		}
	})

	t.Run("a pattern skill points only at files that hold entries", func(t *testing.T) {
		const empty = "None for this stack."
		owners := []string{"test-patterns"}
		templateRows := beforeCells(Read(t, filepath.Join(kitRoot, "templates", "pattern-skill", "SKILL.md")))
		span := regexp.MustCompile("`([^`]+)`")
		skills, err := filepath.Glob(filepath.Join(kitRoot, "skills", "*-patterns", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, skillMD := range skills {
			name := filepath.Base(filepath.Dir(skillMD))
			if slices.Contains(exempt, name) || slices.Contains(owners, name) {
				continue
			}
			refDir := filepath.Join(filepath.Dir(skillMD), "reference")
			isEmpty := func(file string) bool {
				text, err := os.ReadFile(filepath.Join(refDir, file))
				return err != nil || strings.Contains(string(text), empty)
			}
			text := Read(t, skillMD)
			_, h1, _ := strings.Cut(text, "\n# ")
			stack, _, _ := strings.Cut(h1, " patterns")
			cells := beforeCells(text)
			for file, before := range cells {
				want, standard := templateRows[file]
				// The row every edit shares names no one file's topics.
				shared := before == cells["anti-patterns.md"]
				if standard && !shared && isEmpty(file) && before != strings.ReplaceAll(want, "<Stack>", stack) {
					t.Errorf("%s: the row for reference/%s names topics, but the file says %q; use the template's row", name, file, empty)
				}
			}
			refs, _ := filepath.Glob(filepath.Join(refDir, "*.md"))
			for _, ref := range refs {
				for _, m := range sentencePointers(Read(t, ref)) {
					target := m[1]
					if isEmpty(target) {
						t.Errorf("%s: reference/%s points at %s, which is missing or says %q", name, filepath.Base(ref), target, empty)
						continue
					}
					// The code the pointing sentence names is what the target must hold.
					held := Read(t, filepath.Join(refDir, target))
					for _, code := range span.FindAllStringSubmatch(m[0], -1) {
						if !strings.Contains(held, code[1]) {
							t.Errorf("%s: reference/%s sends `%s` to %s, which never mentions it", name, filepath.Base(ref), code[1], target)
						}
					}
				}
			}
		}
	})

	t.Run("section 4's table gives each kind of task a model and effort the Agent call takes, and each agent its row's", func(t *testing.T) {
		const rule = "skills/kit-rules/reference/subagents.md"
		text := Read(t, filepath.Join(kitRoot, rule))
		tasks := tableColumn(text, "## 4. Fan-out", "Task")
		models := tableColumn(text, "## 4. Fan-out", "Model")
		efforts := tableColumn(text, "## 4. Fan-out", "Effort")
		usual := tableColumn(text, "## 4. Fan-out", "Usual agent")
		if !slices.Equal(tasks, []string{"Collect", "Research", "Check", "Build", "Judge"}) || len(models) != len(tasks) || len(efforts) != len(tasks) || len(usual) != len(tasks) {
			t.Fatalf("%s section 4: tasks %v, models %v, efforts %v, usual agents %v", rule, tasks, models, efforts, usual)
		}
		rowOf := map[string]int{}
		for i, task := range tasks {
			// The aliases the Agent tool's model parameter takes.
			if !slices.Contains([]string{"haiku", "sonnet", "opus", "fable"}, models[i]) {
				t.Errorf("%s: model %q isn't one the Agent call takes", task, models[i])
			}
			unset := efforts[i] == "unset" && models[i] == "haiku"
			if !unset && !slices.Contains([]string{"low", "medium", "high", "xhigh", "max"}, efforts[i]) {
				t.Errorf("%s: effort %q isn't a level, or unset with haiku", task, efforts[i])
			}
			for _, name := range regexp.MustCompile(`kit:([a-z-]+)`).FindAllStringSubmatch(usual[i], -1) {
				rowOf[name[1]] = i
			}
		}
		agents, _ := filepath.Glob(filepath.Join(kitRoot, "agents", "*.md"))
		if len(agents) == 0 {
			t.Fatal("no agents found")
		}
		for _, file := range agents {
			name := strings.TrimSuffix(filepath.Base(file), ".md")
			front, _ := frontmatter(Read(t, file))
			i, ok := rowOf[name]
			if !ok {
				t.Errorf("kit:%s is in no row", name)
				continue
			}
			if effort := cmp.Or(front["effort"], "unset"); front["model"] != models[i] || effort != efforts[i] {
				t.Errorf("kit:%s: model %q and effort %q, but its row, %s, says %q and %q", name, front["model"], effort, tasks[i], models[i], efforts[i])
			}
		}
	})

	t.Run("the session start's table names real commands, none that posts or that only the user starts", func(t *testing.T) {
		text := Read(t, filepath.Join(kitRoot, "hooks", "commands.md"))
		if n := len(regexp.MustCompile(`[A-Za-z]\S*`).FindAllString(text, -1)); n >= 200 {
			t.Errorf("hooks/commands.md: %d words, want under 200", n)
		}
		commands := tableColumn("\n## Table\n"+text, "## Table", "Command")
		if len(commands) == 0 {
			t.Fatal("hooks/commands.md has no Command column")
		}
		// Each posts, merges, or files something after a yes, or waits for the user.
		left := []string{"audit-readiness", "brainstorm", "code-challenge", "deps", "pr-publish", "write-retro", "write-tickets"}
		for _, command := range commands {
			name, ok := strings.CutPrefix(command, "kit:")
			if _, err := os.Stat(filepath.Join(kitRoot, "skills", name, "SKILL.md")); !ok || err != nil || !isProcedure(name) || slices.Contains(left, name) {
				t.Errorf("hooks/commands.md starts %q", command)
			}
		}
	})

	t.Run("the session start's questions name a kit subcommand or a tool kit.yml lists", func(t *testing.T) {
		text := Read(t, filepath.Join(kitRoot, "hooks", "commands.md"))
		_, questions, _ := strings.Cut(text, "\n| Question")
		runs := tableColumn("\n## Table\n| Question"+questions, "## Table", "Run")
		if len(runs) == 0 {
			t.Fatal("hooks/commands.md has no Run column")
		}
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		for _, run := range runs {
			words := strings.Fields(run)
			isSubcommand := len(words) > 1 && words[0] == "kit" && slices.ContainsFunc(kitcmd.Commands, func(c kitcmd.Command) bool { return c.Name == words[1] })
			if !isSubcommand && !slices.Contains(cfg.Tools, words[0]) {
				t.Errorf("hooks/commands.md runs %q", run)
			}
		}
	})

	// An audit audit-all doesn't name is one its question never offers.
	t.Run("audit-all names every audit", func(t *testing.T) {
		text := Read(t, filepath.Join(kitRoot, "skills", "audit-all", "SKILL.md"))
		offered := tableColumn(text, "## Pick the audits", "Audit")
		_, onlyNamed, _ := strings.Cut(text, "\nReadiness")
		onlyNamed, _, _ = strings.Cut("readiness"+onlyNamed, " take their own input")
		dirs, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "audit-*"))
		for _, dir := range dirs {
			name := strings.TrimPrefix(filepath.Base(dir), "audit-")
			if name != "all" && !slices.Contains(offered, name) && !slices.Contains(regexp.MustCompile(`[a-z-]+`).FindAllString(onlyNamed, -1), name) {
				t.Errorf("skills/audit-all/SKILL.md doesn't name audit-%s", name)
			}
		}
	})

	t.Run("no skill hands its whole procedure to one auditor", func(t *testing.T) {
		skills, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "SKILL.md"))
		local, _ := filepath.Glob(filepath.Join(kitRoot, ".claude", "skills", "*", "SKILL.md"))
		for _, skill := range append(skills, local...) {
			text := Read(t, skill)
			rel, _ := filepath.Rel(kitRoot, skill)
			// Section 4 of skills/kit-rules/reference/subagents.md decides the split.
			for _, old := range []string{"It writes the report", "with this file's procedure"} {
				if strings.Contains(text, old) {
					t.Errorf("%s still says %q", rel, old)
				}
			}
			for n, line := range strings.Split(text, "\n") {
				if strings.Contains(strings.ToLower(line), "dispatch the auditor agent") && !strings.Contains(line, "one per") {
					t.Errorf("%s:%d dispatches one auditor for everything", rel, n+1)
				}
			}
		}
	})

	t.Run("docs/dependencies.md has a row for every kit.yml tool", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		page := Read(t, filepath.Join(kitRoot, "docs", "dependencies.md"))
		for _, tool := range cfg.Tools {
			if !regexp.MustCompile("(?m)^\\| `" + regexp.QuoteMeta(tool) + "` +\\|").MatchString(page) {
				t.Errorf("kit.yml tools has %s, which docs/dependencies.md has no row for", tool)
			}
		}
	})

	t.Run("docs/commands.md lists every command and docs/skills.md every other skill", func(t *testing.T) {
		commands := Read(t, filepath.Join(kitRoot, "docs", "commands.md"))
		skills := Read(t, filepath.Join(kitRoot, "docs", "skills.md"))
		dirs, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "SKILL.md"))
		for _, skill := range dirs {
			name := filepath.Base(filepath.Dir(skill))
			page, row, rel := skills, "`"+name+"`", "docs/skills.md"
			if isProcedure(name) {
				page, row, rel = commands, "`/"+name+"`", "docs/commands.md"
			}
			if !regexp.MustCompile("(?m)^\\| " + regexp.QuoteMeta(row) + " +\\|").MatchString(page) {
				t.Errorf("%s has no row for %s", rel, row)
			}
		}
	})

	t.Run("the tooling rule's CLI table names every kit.yml tool", func(t *testing.T) {
		cfg, _, err := config.Load(config.Paths{Base: filepath.Join(kitRoot, "kit.yml"), Overlay: filepath.Join(t.TempDir(), "none.yml")})
		if err != nil {
			t.Fatal(err)
		}
		rule := Read(t, filepath.Join(kitRoot, "skills/kit-rules/reference/tooling.md"))
		// Every word of every code span, and each word pair joined with -
		// (`git absorb` is git-absorb).
		var tools []string
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(rule, -1) {
			words := strings.Fields(m[1])
			for i, w := range words {
				tools = append(tools, w)
				if i+1 < len(words) {
					tools = append(tools, w+"-"+words[i+1])
				}
			}
		}
		for _, tool := range cfg.Tools {
			if !slices.Contains(tools, tool) {
				t.Errorf("kit.yml tools has %s, which skills/kit-rules/reference/tooling.md section 1 doesn't name", tool)
			}
		}
	})

	t.Run("every report template opens with a short top", func(t *testing.T) {
		skills, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "SKILL.md"))
		refs, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "reference", "*.md"))
		agents, _ := filepath.Glob(filepath.Join(kitRoot, "agents", "*.md"))
		templates := 0
		for _, path := range slices.Concat(skills, refs, agents) {
			text, template := Read(t, path), ""
			// A top's parts go by their labels, so a skill names one, never its place.
			if m := regexp.MustCompile(`(?i)first TL;DR bullet|TL;DR's first bullet`).FindString(text); m != "" {
				t.Errorf("%s says %q; name the label, such as the TL;DR's Result", path, m)
			}
			for l := range md.Lines(text) {
				switch l.Kind {
				case md.Code:
					template += l.Text
				case md.FenceClose:
					if strings.Contains(template, "\n## TL;DR\n") {
						templates++
						for _, f := range compress.CheckTop(template) {
							t.Errorf("%s: its report template: %s", path, f)
						}
					}
					template = ""
				}
			}
		}
		if templates == 0 {
			t.Error("no file holds a report template with a ## TL;DR")
		}
	})

	t.Run("check-compress reads each report a skill opens with a short top, and no other", func(t *testing.T) {
		scratchKind := regexp.MustCompile("kit scratch-dir ([a-z][a-z0-9-]*)")
		skills, _ := filepath.Glob(filepath.Join(kitRoot, "skills", "*", "SKILL.md"))
		agents, _ := filepath.Glob(filepath.Join(kitRoot, "agents", "*.md"))
		read := 0
		for _, path := range slices.Concat(skills, agents) {
			text := Read(t, path)
			refs, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "reference", "*.md"))
			topped := strings.Contains(text, "Load the report-format skill") || slices.ContainsFunc(append(refs, path), func(file string) bool {
				return strings.Contains(Read(t, file), "TL;DR")
			})
			for _, m := range scratchKind.FindAllStringSubmatch(text, -1) {
				kind := m[1]
				// An incident's file is a timeline, not a report.
				want := topped && kind != "incident"
				if got := hooks.ToppedReport(kind + "-x.md"); got != want {
					t.Errorf("%s writes a %s report with a short top: %v, and toppedReports in go/internal/hooks/scratchreport.go says %v", path, kind, want, got)
				}
				read++
			}
		}
		if read == 0 {
			t.Error("no skill names a scratch report")
		}
	})

	// Each file names a finding's parts in one sentence: report-format's
	// "A finding's parts:" line, and verify's step 3 "Extract every
	// finding's" line. The two group the parts differently, so each line
	// only has to hold every field, in any order.
	t.Run("audit verify parses every per-finding field the report format requires", func(t *testing.T) {
		for file, opening := range map[string]string{
			"skills/report-format/SKILL.md": "A finding's parts:",
			"skills/audit-verify/SKILL.md":  "Extract every finding's",
		} {
			var parts string
			for line := range strings.SplitSeq(Read(t, filepath.Join(kitRoot, file)), "\n") {
				if strings.Contains(line, opening) {
					parts = line
				}
			}
			if parts == "" {
				t.Errorf("%s has no line with %q", file, opening)
				continue
			}
			for _, field := range []string{"severity", "problem", "location", "Evidence", "Why it matters", "Fix", "Refs"} {
				if !regexp.MustCompile(`\b` + regexp.QuoteMeta(field) + `\b`).MatchString(parts) {
					t.Errorf("%s: its %q line lacks %q", file, opening, field)
				}
			}
		}
	})
}

// isProcedure is true for a procedure skill: one of the names
// skills/kit-rules/reference/workflow.md section 3 lists, the *-patterns
// skills aside.
func isProcedure(name string) bool {
	if strings.HasSuffix(name, "-patterns") {
		return false
	}
	for _, prefix := range []string{"audit-", "code-", "write-", "pr-", "meta-"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return name == "brainstorm" || name == "deps" || name == "unslop"
}

// tableColumn is the cells under column in the first table of the section
// heading opens, without backticks; none when that table lacks the column.
// An escaped \| stays inside its cell.
func tableColumn(text, heading, column string) []string {
	_, section, ok := strings.Cut(text, "\n"+heading+"\n")
	if !ok {
		return nil
	}
	section, _, _ = strings.Cut(section, "\n## ")
	at, header := -1, false
	var cells []string
	for line := range strings.SplitSeq(section, "\n") {
		row, isRow := strings.CutPrefix(line, "|")
		if !isRow {
			if header {
				break
			}
			continue
		}
		cols := strings.Split(strings.ReplaceAll(row, `\|`, "\x00"), "|")
		for i := range cols {
			cols[i] = strings.Trim(strings.TrimSpace(strings.ReplaceAll(cols[i], "\x00", "|")), "`")
		}
		switch {
		case !header:
			at, header = slices.Index(cols, column), true
		case at >= 0 && at < len(cols) && !strings.HasPrefix(cols[at], "--"):
			cells = append(cells, cols[at])
		}
	}
	return cells
}

// sentencePointers is each "see" or "as in" pointer to a reference file in
// text, as the sentence before it and the file it names.
func sentencePointers(text string) [][2]string {
	pointer := regexp.MustCompile("\\b(?:[Ss]ee|as in) `?([a-z-]+\\.md)`?")
	span := regexp.MustCompile("`[^`]*`")
	var found [][2]string
	for line := range strings.Lines(text) {
		for _, at := range pointer.FindAllStringSubmatchIndex(line, -1) {
			before := line[:at[0]]
			// A period inside a code span doesn't end the sentence.
			masked := span.ReplaceAllStringFunc(before, func(code string) string { return strings.Repeat("`", len(code)) })
			start := strings.LastIndex(masked, ". ") + 1
			found = append(found, [2]string{strings.TrimLeft(before[start:], " "), line[at[2]:at[3]]})
		}
	}
	return found
}

// beforeCells maps each reference file a Before | Read table links to the
// Before cell of its row.
func beforeCells(text string) map[string]string {
	link := regexp.MustCompile(`\]\(reference/([^)]+)\)`)
	cells := map[string]string{}
	for line := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		before, _, _ := strings.Cut(strings.TrimPrefix(line, "|"), " | ")
		for _, m := range link.FindAllStringSubmatch(line, -1) {
			cells[m[1]] = strings.TrimSpace(before)
		}
	}
	return cells
}

// proseLines is text's lines by 1-based number, without fenced code and
// with inline code spans blanked, so an example URL in code doesn't count.
func proseLines(text string) map[int]string {
	span := regexp.MustCompile("`[^`]*`")
	lines := map[int]string{}
	inFence := false
	for i, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if !inFence {
			lines[i+1] = span.ReplaceAllString(line, "``")
		}
	}
	return lines
}

// frontmatter is the top-level `key: value` lines between a file's opening
// pair of --- lines. Line-based, not YAML: argument-hint values like
// <a|b> aren't valid YAML scalars.
func frontmatter(text string) (map[string]string, bool) {
	body, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return nil, false
	}
	body, _, ok = strings.Cut(body, "\n---")
	if !ok {
		return nil, false
	}
	fields := map[string]string{}
	for line := range strings.SplitSeq(body, "\n") {
		if key, value, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, " ") {
			fields[key] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return fields, true
}

var (
	// A rule file's section 2, with or without backticks, and "sections 2 and 4".
	ruleSection = regexp.MustCompile("(skills/kit-rules/reference/[a-z]+\\.md)`? sections? ([0-9]+(?:(?:, | and | or )[0-9]+)*)")
	sectionNums = regexp.MustCompile(`[0-9]+`)
	// A repo-root path, not one under ~/.claude or another directory, and not
	// a link target (linkPath reads those).
	rootPath = regexp.MustCompile(`(?:^|[^\w./~(-])((?:rules|skills|agents)/[\w./-]+\.md)\b`)
	// A markdown link target, relative to the file that holds it.
	linkPath = regexp.MustCompile(`\]\(([\w./-]+\.md)\)`)
)

// brokenPointers is every reference in the kit's prose and Go sources to a
// .md file that doesn't exist, or to a rules section with no "## N." heading.
func brokenPointers(t *testing.T) []string {
	t.Helper()
	var sources []string
	for _, dir := range []string{"agents", "skills", "go", "docs", ".claude/skills"} {
		if _, err := os.Stat(filepath.Join(kitRoot, dir)); err != nil {
			t.Error(err)
		}
		_ = filepath.WalkDir(filepath.Join(kitRoot, dir), func(path string, d os.DirEntry, err error) error {
			// An accepted ADR changes only in its status line, so a pointer
			// in one that a later move breaks can't be fixed.
			if err == nil && d.IsDir() && d.Name() == "adr" {
				return filepath.SkipDir
			}
			if err == nil && !d.IsDir() && (strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go")) {
				sources = append(sources, path)
			}
			return nil
		})
	}
	sources = append(sources, filepath.Join(kitRoot, "README.md"), filepath.Join(kitRoot, "CLAUDE.md"), filepath.Join(kitRoot, "CONTRIBUTING.md"))

	headings := map[string]bool{}
	var bad []string
	for _, src := range sources {
		rel, _ := filepath.Rel(kitRoot, src)
		for n, line := range strings.Split(Read(t, src), "\n") {
			at := func(format string, args ...any) {
				bad = append(bad, fmt.Sprintf("%s:%d: ", rel, n+1)+fmt.Sprintf(format, args...))
			}
			for _, m := range rootPath.FindAllStringSubmatch(line, -1) {
				if _, err := os.Stat(filepath.Join(kitRoot, m[1])); err != nil {
					at("%s doesn't exist", m[1])
				}
			}
			for _, m := range linkPath.FindAllStringSubmatch(line, -1) {
				if _, err := os.Stat(filepath.Join(filepath.Dir(src), m[1])); err != nil {
					at("link %s doesn't exist", m[1])
				}
			}
			for _, m := range ruleSection.FindAllStringSubmatch(line, -1) {
				for _, num := range sectionNums.FindAllString(m[2], -1) {
					key := m[1] + "#" + num
					if _, seen := headings[key]; !seen {
						text, err := os.ReadFile(filepath.Join(kitRoot, m[1]))
						headings[key] = err == nil && regexp.MustCompile(`(?m)^## `+num+`\. `).Match(text)
					}
					if !headings[key] {
						at("%s has no section %s", m[1], num)
					}
				}
			}
		}
	}
	return bad
}

func TestSentencePointers(t *testing.T) {
	cases := []struct {
		name, text string
		want       [][2]string
	}{
		{"a period inside a code span", "Use `os.Exit` and `defer`, see practices.md.", [][2]string{{"Use `os.Exit` and `defer`, ", "practices.md"}}},
		{"a sentence on an earlier line", "Set it.\nUse `trap`, as in practices.md.", [][2]string{{"Use `trap`, ", "practices.md"}}},
		{"see inside a word", "We foresee tooling.md growing.", nil},
	}
	for _, c := range cases {
		if got := sentencePointers(c.text); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
