# meta-skill sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## reference/skill-authoring.md

### References

- Claude Code skills: https://code.claude.com/docs/en/skills
- Agent Skills best practices: https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices

### Version notes

Checked: 2026-11-29 against the Claude Code and platform docs.

### Claims

- A line the model would follow unprompted goes ("Only add context Claude doesn't already have"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- An example shows a real input and its output ("Examples are concrete, not abstract"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- One default and the case for leaving it ("Provide a default (with escape hatch)"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices

## reference/pattern-skill-content.md

### References

- Agent Skills best practices: https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- Claude Code skills: https://code.claude.com/docs/en/skills

### Version notes

Checked: 2026-11-29 against the platform docs and four vendor skills.

### Claims

- Admission, a line the model follows unprompted goes ("Default assumption: Claude is already very smart"; every loaded line "is a recurring token cost"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices, https://code.claude.com/docs/en/skills
- Silent failure kind, as in "Without a SELECT policy, updates silently return 0 rows": https://github.com/supabase/agent-skills/blob/main/skills/supabase/SKILL.md
- Recent change and changed default kinds, gated by version, as in "Hermes V1 is the default on SDK 56 and later": https://github.com/expo/skills/blob/main/plugins/expo/skills/expo-upgrade/SKILL.md
- Deprecation with its replacement, as in "The global pattern is deprecated in all current SDKs": https://github.com/stripe/ai/blob/main/skills/stripe-best-practices/SKILL.md
- Wrong/right fence: https://github.com/vercel-labs/agent-skills/blob/main/skills/react-best-practices/rules/async-parallel.md
- Deleted, not a Legacy block: the old-patterns block is for superseded guidance a pinned project still needs, https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
