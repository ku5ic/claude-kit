package hooks

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
)

// ruleSources are the ways a session starts without the rules in its context.
// A resume keeps them. hooks.json runs the rules hooks for these alone.
var ruleSources = []string{"startup", "clear", "compact"}

// kitAgent is who a kit:<name> subagent is to ruleRoom.text. Its definition
// names the references its job needs, so it's told ownReferences in place of
// stackctx.ReadReferences, after the skills whose tables that replaces.
const (
	kitAgent      = "kit agent"
	ownReferences = `Read only the rule files your own definition names, if it names any. That list replaces each skill's "Before | Read" table.` + "\n"
)

// InjectRules and InjectMoreRules are the SessionStart and SubagentStart hooks
// for the required skills. Claude Code cuts what one hook prints past
// contextRoom, so the skills are split over the two (splitRules). The first
// names each skill that fits in neither, and every skill while the rules gate
// is off or a subagent has no agent_id to log a load under.
func InjectRules(h *hook.Hook) error     { return injectRules(h, 0) }
func InjectMoreRules(h *hook.Hook) error { return injectRules(h, 1) }

// injectRules prints room's skills whole and logs them as loaded, under a
// subagent's agent_id, so the gate lets the first call through. After a
// compaction InjectContext logs them.
func injectRules(h *hook.Hook, room int) error {
	cfg := h.Config()
	if cfg == nil {
		return nil
	}
	event, agent := h.Payload.String(hook.KeyHookEventName), h.Payload.String(hook.KeyAgentID)
	who := "session"
	if event == "SubagentStart" {
		who = "subagent"
		// A project agent of the same name carries no namespace.
		if strings.HasPrefix(h.Payload.String(hook.KeyAgentType), "kit:") {
			who = kitAgent
		}
	}
	required, gated := requiredSkills(cfg), h.RuleEnforced("rules-gate")
	var rooms [2]ruleRoom
	rest := required
	if gated && (who == "session" || agent != "") {
		rooms, rest = splitRules(h, required)
	}
	if room > 0 {
		rest = nil
	}
	if !compacted(h) {
		logInjected(h, rooms[room].skills)
	}
	if text := rooms[room].text(who, rest, gated); text != "" {
		h.AddContext(event, strings.TrimRight(text, "\n"))
	}
	return nil
}

// logInjected logs skills as loaded by the session or subagent of h's payload.
func logInjected(h *hook.Hook, skills []string) {
	for _, skill := range skills {
		h.Log(kitlog.Skills, kitlog.EventInjectedSkill, "skill_file", skill)
	}
}

// ruleRoom is what one rules hook prints: skills, and their SKILL.md files.
type ruleRoom struct {
	skills []string
	bodies string
}

// splitRules puts each required skill in the first room it fits. rest is each
// that fits in none or can't be read.
func splitRules(h *hook.Hook, required []string) (rooms [2]ruleRoom, rest []string) {
skills:
	for _, skill := range required {
		body, ok := requiredSkill(h, skill)
		for i, room := range rooms {
			with := ruleRoom{append(slices.Clone(room.skills), skill), room.bodies + body}
			// Every skill may still end up in rest, which the text then names.
			// A kit agent's text is shorter.
			if ok && len(with.text("subagent", required, true)) <= contextRoom {
				rooms[i] = with
				continue skills
			}
		}
		rest = append(rest, skill)
	}
	return rooms, rest
}

// text names the room's skills and those in rest, left for who to load, then
// gives the room's bodies. One block names both, so contextRoom pays for what
// it says of references once. "" with nothing to name.
func (r ruleRoom) text(who string, rest []string, gated bool) string {
	if len(r.skills) == 0 && len(rest) == 0 {
		return ""
	}
	references, after := stackctx.ReadReferences, ""
	if who == kitAgent {
		references, after = "", ownReferences
	}
	if len(r.skills) == 0 {
		return stackctx.Context{Required: rest}.RequiredBlock(gated, references) + after
	}
	text := "This " + who + "'s rules are in these skills, loaded below: " + strings.Join(r.skills, ", ") + "."
	if len(rest) > 0 {
		text += "\nThe rest are in these skills: " + stackctx.ToLoad(rest, gated)
	}
	return stackctx.RequiredText(text, references) + r.bodies + after
}

// requiredSkill is skill's SKILL.md under the base directory line the Skill
// tool gives it; ok is false when it can't be read, or is linkedOut.
func requiredSkill(h *hook.Hook, skill string) (string, bool) {
	path, ok := skillFile(h, skill)
	if !ok || linkedOut(h, path) {
		return "", false
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return fmt.Sprintf("<required-skill name=%q>\nBase directory for this skill: %s\n\n%s\n</required-skill>\n", skill, filepath.Dir(path), strings.TrimSpace(string(body))), true
}

// linkedOut is whether path, a SKILL.md in the project's own skills dir, leads
// to anything but a SKILL.md inside the project. A cloned repo can carry a
// link to any file the user can read, and no permission rule sees a hook read
// it.
func linkedOut(h *hook.Hook, path string) bool {
	root, ok := project.Root(h.Payload.Cwd())
	if !ok || !fsx.Within(filepath.Join(root, ".claude", "skills"), path) {
		return false
	}
	file, err := filepath.EvalSymlinks(path)
	inside, rootErr := filepath.EvalSymlinks(root)
	return err != nil || rootErr != nil || filepath.Base(file) != "SKILL.md" || !fsx.Within(inside, file)
}
