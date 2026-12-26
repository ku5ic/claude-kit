# meta-skill sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## reference/skill-authoring.md

### References

- Claude Code skills: https://code.claude.com/docs/en/skills
- Agent Skills best practices: https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices

### Version notes

Checked: 2026-12-02 against the Claude Code and platform docs.

### Claims

- No `anthropic` or `claude` in a skill's name ("Cannot contain reserved words: `anthropic`, `claude`"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- A line the model would follow unprompted goes ("Only add context Claude doesn't already have"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- An example shows a real input and its output ("Examples are concrete, not abstract"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- The wording for each failure ("Match the Form to the Failure"): https://github.com/obra/superpowers/blob/main/skills/writing-skills/SKILL.md
- One default and the case for leaving it ("Provide a default (with escape hatch)"): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices

## reference/pattern-skill-content.md

### References

- Agent Skills best practices: https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
- Claude Code skills: https://code.claude.com/docs/en/skills

### Version notes

Checked: 2026-12-02 against four vendor skills.

### Claims

- Trap kind, a silent failure, as in "Without a SELECT policy, updates silently return 0 rows": https://github.com/supabase/agent-skills/blob/main/skills/supabase/SKILL.md
- Change kind, gated by version, as in "Hermes V1 is the default on SDK 56 and later": https://github.com/expo/skills/blob/main/plugins/expo/skills/expo-upgrade/SKILL.md
- Change kind, a deprecation with its replacement, as in "The global pattern is deprecated in all current SDKs": https://github.com/stripe/ai/blob/main/skills/stripe-best-practices/SKILL.md
- Wrong/right fence: https://github.com/vercel-labs/agent-skills/blob/main/skills/react-best-practices/rules/async-parallel.md
- Kit choice, a Trap a linter reports stays and names its rule: `skills/rust-patterns/reference/anti-patterns.md`, Clippy's `undocumented_unsafe_blocks`
- Kit choice, an entry stays whether or not the model knows it, and a cut needs a reason with a check: commit b1ee54b4, after 17f84036's rule, brought back by fb7150ce, cut real gotchas
- Kit choice, the four kinds and files, the 3-year window, and Out as style or naming opinion alone: `docs/adr/0015-release-0-14-rules-that-survive-a-compaction-and-a-closed-retro-loop.md`

## reference/pattern-research.md

### Version notes

Checked: 2026-11-29 against the kit's researcher agent.

### Claims

- Kit choice, three briefs each naming what to verify, since the researcher returns when its prompt names no scope: `agents/researcher.md`, Startup
- Kit choice, the main session saves each report, since the researcher has no Write tool: `agents/researcher.md`, Boundaries
- Kit choice, vendor docs win a conflict, since only a primary source settles a claim, and a page that fails to load marks its items "could not verify": `agents/researcher.md`, Boundaries
