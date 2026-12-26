package config

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// ruleRows are the /config rows that only switch a rule, written out by hand:
// a safety rule never belongs here.
var ruleRows = map[string]string{
	"plan_critic":        "plan-critic",
	"plan_done":          "plan-done",
	"plan_changes":       "plan-changes",
	"citations":          "citations",
	"review_pick":        "review-pick",
	"ai_tells":           "slop",
	"chat_ai_tells":      "chat-slop",
	"ai_attribution":     "ai-attribution",
	"skills_nudge":       "skills-nudge",
	"ui_undefined_token": "ui-undefined-token",
	"adr_nudge":          "adr-nudge",
	"scratch_rotate":     "scratch-rotate",
}

// A new rule here is a guard anyone can switch off from /config, so this list
// is written out by hand.
func TestRowsSwitchNoOtherRule(t *testing.T) {
	want := append(slices.Sorted(maps.Values(ruleRows)), "claims", "skills-gate", "weaken")
	slices.Sort(want)
	var got []string
	for _, choices := range Rows {
		for _, choice := range choices {
			if choice.Rule != "" && !slices.Contains(got, choice.Rule) {
				got = append(got, choice.Rule)
			}
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("rows switch %q, want %q", got, want)
	}
}

// rowPaths is optionPaths with row key declared and set to value, a JSON
// one, over the overlay.
func rowPaths(t *testing.T, base, light, overlay, key, value string) Paths {
	t.Helper()
	p := optionPaths(t, base, light, fmt.Sprintf(`{"pluginConfigs": {"kit@market": {"options": {%q: %s}}}}`, key, value))
	write(t, filepath.Dir(p.Manifest), "plugin.json", fmt.Sprintf(`{"name": "kit", "userConfig": {%q: {"default": "default"}}}`, key))
	if overlay != "" {
		write(t, p.Root, "claude-kit.local.yml", overlay)
	}
	return p
}

func TestARowSwitchesItsRuleWhateverSetItBefore(t *testing.T) {
	const lists = "disabled_rules: [rules-gate]\nshadow_rules: [mv-home]\n"
	for key, rule := range ruleRows {
		for start, tc := range map[string]struct{ base, light, overlay string }{
			"nothing set":              {lists, "", ""},
			"a preset disables it":     {lists, "disabled_rules: [" + rule + "]\n", "preset: light\n"},
			"the overlay disables it":  {lists, "", "disabled_rules: [" + rule + "]\n"},
			"both disable it":          {lists, "disabled_rules: [" + rule + "]\n", "preset: light\ndisabled_rules: [" + rule + "]\n"},
			"the overlay shadows it":   {lists, "", "shadow_rules: [" + rule + "]\n"},
			"kit.yml holds no list":    {"log_max_lines: 5\n", "", "disabled_rules: [rules-gate]\nshadow_rules: [mv-home]\n"},
			"the overlay's list empty": {lists, "", "disabled_rules:\nshadow_rules:\n"},
		} {
			for _, choice := range []string{"on", "off"} {
				t.Run(key+" "+choice+", "+start, func(t *testing.T) {
					cfg := loadClean(t, rowPaths(t, tc.base, tc.light, tc.overlay, key, `"`+choice+`"`))
					if got := slices.Contains(cfg.DisabledRules, rule); got != (choice == "off") {
						t.Errorf("disabled_rules = %q", cfg.DisabledRules)
					}
					if choice == "on" && slices.Contains(cfg.ShadowRules, rule) {
						t.Errorf("shadow_rules = %q", cfg.ShadowRules)
					}
					if start != "the overlay's list empty" && (!slices.Contains(cfg.DisabledRules, "rules-gate") || !slices.Contains(cfg.ShadowRules, "mv-home")) {
						t.Errorf("another rule's entry went: disabled_rules = %q, shadow_rules = %q", cfg.DisabledRules, cfg.ShadowRules)
					}
				})
			}
		}
	}
}

func TestARowAlreadyInForceAddsNoSecondEntry(t *testing.T) {
	cfg := loadClean(t, rowPaths(t, "disabled_rules: []\n", "", "disabled_rules: [plan-critic]\n", "plan_critic", `"off"`))
	if !slices.Equal(cfg.DisabledRules, []string{"plan-critic"}) {
		t.Errorf("disabled_rules = %q, want plan-critic once", cfg.DisabledRules)
	}
}

func TestARowSetsItsTrueOrFalseKey(t *testing.T) {
	for _, tc := range []struct {
		key, choice, overlay                string
		skills, typography, block, disabled bool
	}{
		{key: "guard_skills", choice: "on", skills: true},
		{key: "guard_skills", choice: "on", overlay: "guard_skills: false\ndisabled_rules: [skills-gate]\n", skills: true},
		{key: "guard_skills", choice: "off", overlay: "guard_skills: true\n"},
		{key: "guard_skills", choice: "off"},
		{key: "sanitize_typography", choice: "on", typography: true},
		{key: "sanitize_typography", choice: "off", overlay: "sanitize_typography: true\n"},
		{key: "check_weakening", choice: "block", block: true},
		{key: "check_weakening", choice: "block", overlay: "disabled_rules: [weaken]\n", block: true},
		{key: "check_weakening", choice: "ask", overlay: "weakened_checks: {block: true}\n"},
		{key: "check_weakening", choice: "ask", overlay: "shadow_rules: [weaken]\n"},
		{key: "check_weakening", choice: "off", disabled: true},
	} {
		t.Run(tc.key+" "+tc.choice+" over "+tc.overlay, func(t *testing.T) {
			cfg := loadClean(t, rowPaths(t, "disabled_rules: []\nweakened_checks:\n  block: false\n  skip: ['*.md']\n", "", tc.overlay, tc.key, `"`+tc.choice+`"`))
			if cfg.GuardSkills != tc.skills || cfg.SanitizeTypography != tc.typography || cfg.WeakenedChecks.Block != tc.block {
				t.Errorf("guard_skills=%t sanitize_typography=%t block=%t", cfg.GuardSkills, cfg.SanitizeTypography, cfg.WeakenedChecks.Block)
			}
			if got := len(cfg.DisabledRules) > 0; got != tc.disabled || len(cfg.ShadowRules) > 0 {
				t.Errorf("disabled_rules = %q, shadow_rules = %q", cfg.DisabledRules, cfg.ShadowRules)
			}
			if !slices.Equal(cfg.WeakenedChecks.Skip, []string{"*.md"}) {
				t.Errorf("weakened_checks.skip = %q, want kit.yml's", cfg.WeakenedChecks.Skip)
			}
		})
	}
}

// The claims rows start from what the preset and the overlay check, and each
// moves only its own kinds.
func TestClaimsRowsAddToWhatIsCheckedNow(t *testing.T) {
	const strict = "claims:\n  timeout: 240\n"
	for _, tc := range []struct {
		name, light, overlay, options, want string
		timeout                             int
	}{
		{"off, one on", "", "", `{"claims_post": "on"}`, "post", 240},
		{"off, reports on", "", "", `{"claims_report": "on"}`, "report scratch", 240},
		{"off, two on", "", "", `{"claims_plan": "on", "claims_chat": "on"}`, "plan chat", 240},
		{"off, one off", "", "", `{"claims_post": "off"}`, "", 0},
		{"off, one on and one off", "", "", `{"claims_plan": "on", "claims_post": "off"}`, "plan", 240},
		{"strict, one off", strict, "preset: light\n", `{"claims_plan": "off"}`, "report scratch post chat", 240},
		{"strict, one on", strict, "preset: light\n", `{"claims_plan": "on"}`, "plan report scratch post chat", 240},
		{"strict, all off", strict, "preset: light\n", `{"claims_plan": "off", "claims_report": "off", "claims_post": "off", "claims_chat": "off"}`, "", 0},
		{"posts only, plans on", "", "claims: {timeout: 60, only: [post]}\n", `{"claims_plan": "on"}`, "plan post", 60},
		{"posts only, posts off", "", "claims: {timeout: 60, only: [post]}\n", `{"claims_post": "off"}`, "", 0},
		{"posts only, plans on and posts off", "", "claims: {timeout: 60, only: [post]}\n", `{"claims_plan": "on", "claims_post": "off"}`, "plan", 60},
		{"posts listed with the checker off, plans on", "", "claims: {only: [post]}\n", `{"claims_plan": "on"}`, "plan", 240},
		{"the rule disabled, one on", "", strict + "disabled_rules: [claims, mv-home]\n", `{"claims_plan": "on"}`, "plan", 240},
		{"the rule disabled, one off", "", strict + "disabled_rules: [claims, mv-home]\n", `{"claims_plan": "off"}`, "", 0},
		{"the rule shadowed, one on", "", strict + "shadow_rules: [claims]\n", `{"claims_plan": "on", "claims_chat": "off"}`, "plan report scratch post", 240},
		{"no budget, one on", "", "claims: {timeout: 60, budget_usd: 0}\n", `{"claims_plan": "on"}`, "", 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := optionPaths(t, "claims:\n  model: haiku\n  timeout: 0\n  budget_usd: 1\n  only: []\ndisabled_rules: []\nshadow_rules: []\n", tc.light,
				`{"pluginConfigs": {"kit@market": {"options": `+tc.options+`}}}`)
			write(t, filepath.Dir(p.Manifest), "plugin.json", `{"name": "kit", "userConfig": {"claims_plan": {"default": "default"}, "claims_report": {"default": "default"}, "claims_post": {"default": "default"}, "claims_chat": {"default": "default"}}}`)
			write(t, p.Root, "claude-kit.local.yml", tc.overlay)
			cfg := loadClean(t, p)
			var checked []string
			for _, kind := range []string{"plan", "report", "scratch", "post", "chat"} {
				if cfg.Claims.Checks(kind) && !cfg.Claims.Off() && !slices.Contains(cfg.DisabledRules, "claims") {
					checked = append(checked, kind)
				}
			}
			if got := strings.Join(checked, " "); got != tc.want {
				t.Errorf("checks %q, want %q; claims = %+v", got, tc.want, cfg.Claims)
			}
			if cfg.Claims.Timeout != tc.timeout || cfg.Claims.Model != "haiku" {
				t.Errorf("timeout = %d, model = %q, want %d and kit.yml's haiku", cfg.Claims.Timeout, cfg.Claims.Model, tc.timeout)
			}
			if strings.Contains(tc.options, `"on"`) && slices.Contains(cfg.ShadowRules, "claims") {
				t.Errorf("shadow_rules = %q", cfg.ShadowRules)
			}
			if strings.Contains(tc.overlay, "mv-home") && !slices.Contains(cfg.DisabledRules, "mv-home") {
				t.Errorf("another rule's entry went: disabled_rules = %q", cfg.DisabledRules)
			}
		})
	}
}

// A value typed into settings.json by hand warns and changes nothing.
func TestAnUnknownRowValueWarns(t *testing.T) {
	for _, value := range []string{`"maybe"`, `false`, `""`, `["off"]`} {
		t.Run(value, func(t *testing.T) {
			p := rowPaths(t, "disabled_rules: []\nstep_pause: step\n", "", "step_pause: plan\n", "plan_critic", value)
			cfg, warnings, err := Load(p)
			if err != nil {
				t.Fatal(err)
			}
			if len(warnings) != 1 || warnings[0].File != p.Settings || !strings.Contains(warnings[0].Err.Error(), "plan_critic") || !strings.Contains(warnings[0].Err.Error(), "off, on") {
				t.Errorf("warnings = %v, want one on settings.json naming plan_critic and its choices", warnings)
			}
			if len(cfg.DisabledRules) > 0 || cfg.StepPause != "plan" {
				t.Errorf("disabled_rules = %q, step_pause = %q, want the overlay's settings alone", cfg.DisabledRules, cfg.StepPause)
			}
		})
	}
}

func TestMergedNamesSettingsForARow(t *testing.T) {
	merged, err := Merged(rowPaths(t, "disabled_rules: []\n", "", "disabled_rules: [mv-home]\n", "plan_critic", `"off"`))
	if err != nil {
		t.Fatal(err)
	}
	out, err := yaml.Marshal(merged)
	if err != nil {
		t.Fatal(err)
	}
	if want := "disabled_rules: [mv-home, plan-critic] # kit.yml, claude-kit.local.yml, settings.json\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
