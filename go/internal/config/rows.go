package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// RowChoice is what one choice of a /config row does. With Off, Rule joins
// disabled_rules and the claims checker skips Kinds. Without, Rule leaves
// disabled_rules and shadow_rules, and the checker reads Kinds too. Key, a
// path to a true or false key, is set to Value.
type RowChoice struct {
	Rule  string
	Off   bool
	Key   []string
	Value bool
	Kinds []string
}

// claimsTimeout is the claims.timeout a row sets when it turns the checker
// on, in seconds, the strict preset's.
const claimsTimeout = 240

// Rows are the /config rows that switch a rule or a key no top-level picker
// holds, by option key and choice. A safety rule never gets one. No key here
// is a kit.yml key holding a mapping, which a choice would write over.
// Exported for the test that holds plugin.json's rows to them.
var Rows = map[string]map[string]RowChoice{
	"plan_critic":        ruleRow("plan-critic"),
	"plan_done":          ruleRow("plan-done"),
	"plan_changes":       ruleRow("plan-changes"),
	"citations":          ruleRow("citations"),
	"review_pick":        ruleRow("review-pick"),
	"ai_tells":           ruleRow("slop"),
	"chat_ai_tells":      ruleRow("chat-slop"),
	"ai_attribution":     ruleRow("ai-attribution"),
	"skills_nudge":       ruleRow("skills-nudge"),
	"ui_undefined_token": ruleRow("ui-undefined-token"),
	"adr_nudge":          ruleRow("adr-nudge"),
	"scratch_rotate":     ruleRow("scratch-rotate"),
	"claims_plan":        claimsRow(KindPlan),
	"claims_report":      claimsRow(KindReport, KindScratch),
	"claims_post":        claimsRow(KindPost),
	"claims_chat":        claimsRow(KindChat),
	"guard_skills": {
		"on":  {Rule: "skills-gate", Key: []string{"guard_skills"}, Value: true},
		"off": {Key: []string{"guard_skills"}},
	},
	"sanitize_typography": {
		"on":  {Key: []string{"sanitize_typography"}, Value: true},
		"off": {Key: []string{"sanitize_typography"}},
	},
	"check_weakening": {
		"ask":   {Rule: "weaken", Key: []string{"weakened_checks", "block"}},
		"block": {Rule: "weaken", Key: []string{"weakened_checks", "block"}, Value: true},
		"off":   {Rule: "weaken", Off: true},
	},
}

// ruleRow is a row that only turns rule on or off.
func ruleRow(rule string) map[string]RowChoice {
	return map[string]RowChoice{"on": {Rule: rule}, "off": {Rule: rule, Off: true}}
}

// claimsRow is a row that has kinds of text checked for claims or not.
func claimsRow(kinds ...string) map[string]RowChoice {
	return map[string]RowChoice{"on": {Rule: "claims", Kinds: kinds}, "off": {Off: true, Kinds: kinds}}
}

// rowChoice is what value picks in the row called key, an error naming the
// choices when it picks none.
func rowChoice(key string, value any) (RowChoice, error) {
	name, _ := value.(string)
	choice, ok := Rows[key][name]
	if !ok {
		return RowChoice{}, fmt.Errorf("%s: %v isn't one of %s, so the row changes nothing", key, value, strings.Join(slices.Sorted(maps.Keys(Rows[key])), ", "))
	}
	return choice, nil
}

// apply adds c to layer, the /config layer that merges over merged. A list
// gets only the item that changes it, so mergeNode never removes nothing and
// no rule is listed twice.
func (c RowChoice) apply(layer map[string]any, merged *yaml.Node) {
	if c.Rule != "" {
		for _, key := range []string{"disabled_rules", "shadow_rules"} {
			listed := listHolds(merged, key, c.Rule)
			switch {
			case !c.Off && listed:
				addItem(layer, key, "!"+c.Rule)
			case c.Off && !listed && key == "disabled_rules":
				addItem(layer, key, c.Rule)
			}
		}
	}
	if len(c.Key) > 0 {
		last := len(c.Key) - 1
		for _, name := range c.Key[:last] {
			inner, _ := layer[name].(map[string]any)
			if inner == nil {
				inner = map[string]any{}
				layer[name] = inner
			}
			layer = inner
		}
		layer[c.Key[last]] = c.Value
	}
}

// applyClaims adds to layer the claims settings that check the kinds merged
// checks now, with each of choices' Kinds added or taken out. With none left
// the timeout is 0, since an empty only would check every kind.
func applyClaims(layer map[string]any, merged *yaml.Node, choices []RowChoice) error {
	var now Claims
	if node := mappingValue(merged, "claims"); node != nil {
		if err := node.Decode(&now); err != nil {
			return fmt.Errorf("claims: %w", err)
		}
	}
	on := map[string]bool{}
	for _, kind := range ClaimKinds {
		on[kind] = !now.Off() && !listHolds(merged, "disabled_rules", "claims") && now.Checks(kind)
	}
	for _, choice := range choices {
		for _, kind := range choice.Kinds {
			on[kind] = !choice.Off
		}
	}
	claims := map[string]any{}
	layer["claims"] = claims
	if !slices.ContainsFunc(ClaimKinds, func(kind string) bool { return on[kind] }) {
		claims["timeout"] = 0
		return nil
	}
	if now.Timeout <= 0 {
		claims["timeout"] = claimsTimeout
	}
	for _, kind := range ClaimKinds {
		switch listed := slices.Contains(now.Only, kind); {
		case on[kind] && !listed:
			addItem(claims, "only", kind)
		case !on[kind] && listed:
			addItem(claims, "only", "!"+kind)
		}
	}
	return nil
}

// addItem appends item to layer's list called key, once.
func addItem(layer map[string]any, key, item string) {
	if items, _ := layer[key].([]string); !slices.Contains(items, item) {
		layer[key] = append(items, item)
	}
}

// listHolds is whether merged's list called key holds item.
func listHolds(merged *yaml.Node, key, item string) bool {
	list := mappingValue(merged, key)
	return list != nil && slices.ContainsFunc(list.Content, func(n *yaml.Node) bool { return n.Value == item })
}
