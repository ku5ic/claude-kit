package hooks

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
)

// InjectSubagentRules is the SubagentStart hook for the required skills,
// apart from InjectSubagentContext so they get a contextRoom of their own.
// While the rules gate is on, each skill that fits comes in whole, logged
// as loaded by the subagent's agent_id, which the gate reads, so its first
// call isn't denied. Every other one is named: one past contextRoom, where
// Claude Code would cut it, one that can't be read, and all of them while
// the gate is off or with no agent_id to log the load under.
func InjectSubagentRules(h *hook.Hook) error {
	cfg := h.Config()
	if cfg == nil {
		return nil
	}
	required, gated := requiredSkills(cfg), h.RuleEnforced("rules-gate")
	var injected []string
	var bodies string
	context := subagentRules(required, nil, "", gated)
	if gated && h.Payload.String(hook.KeyAgentID) != "" {
		for _, skill := range required {
			body, ok := requiredSkill(h, skill)
			if !ok {
				continue
			}
			with := append(slices.Clone(injected), skill)
			if next := subagentRules(required, with, bodies+body, gated); len(next) <= contextRoom {
				injected, bodies, context = with, bodies+body, next
			}
		}
	}
	for _, skill := range injected {
		h.Log(kitlog.Skills, kitlog.EventInjectedSkill, "skill_file", skill)
	}
	h.AddContext("SubagentStart", strings.TrimRight(context, "\n"))
	return nil
}

// subagentRules names the injected skills and the required ones left to
// load, then gives the injected ones' bodies. One block names both, so
// contextRoom pays for what it says of references once.
func subagentRules(required, injected []string, bodies string, gated bool) string {
	if len(injected) == 0 {
		return stackctx.Context{Required: required}.RequiredBlock(gated)
	}
	text := "This subagent's rules are in these skills, loaded below: " + strings.Join(injected, ", ") + "."
	if rest := slices.DeleteFunc(slices.Clone(required), func(skill string) bool { return slices.Contains(injected, skill) }); len(rest) > 0 {
		text += "\nThe rest are in these skills: " + stackctx.ToLoad(rest, gated)
	}
	return stackctx.RequiredText(text) + bodies
}

// requiredSkill is skill's SKILL.md under the base directory line the Skill
// tool gives it; ok is false when it can't be read.
func requiredSkill(h *hook.Hook, skill string) (string, bool) {
	path, ok := skillFile(h, skill)
	if !ok {
		return "", false
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return fmt.Sprintf("<required-skill name=%q>\nBase directory for this skill: %s\n\n%s\n</required-skill>\n", skill, filepath.Dir(path), strings.TrimSpace(string(body))), true
}
