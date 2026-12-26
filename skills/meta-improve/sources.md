# meta-improve sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## reference/sorting.md

### References

- agent-self-improvement, sections 3 and 4 (MIT): https://github.com/sephriot/agent-self-improvement/blob/main/skills/agent-self-improvement/SKILL.md
- backpass, the synthesis prompt (MIT): https://github.com/kunchenguid/backpass/blob/main/src/prompts/synthesis.md

### Claims

- agent-self-improvement has the four classes and the order remove, refine, relocate, add.
- backpass, hard rule 3, says an ignored rule is never removed for being ignored.

### Version notes

Checked: 2026-12-02 against both repos' main branches.

## reference/proposals.md

### References

- agent-self-improvement, section 5 (MIT): https://github.com/sephriot/agent-self-improvement/blob/main/skills/agent-self-improvement/SKILL.md
- backpass, the synthesis prompt and README (MIT): https://github.com/kunchenguid/backpass
- superpowers, writing-skills (MIT): https://github.com/obra/superpowers/blob/main/skills/writing-skills/SKILL.md

### Claims

- backpass asks for two distinct sessions and a verbatim quote per change, and keeps a rejected change rejected until a later run has strictly more sessions behind it.
- superpowers runs a new wording five or more times beside runs with none, reads every flagged match, and drops a wording whose control already behaves: https://github.com/obra/superpowers/blob/main/skills/writing-skills/SKILL.md
- agent-self-improvement has `wc -w` before and after, a follow-up about two weeks out with the same filter, and the rule that a window with no exposure establishes nothing.

### Version notes

Checked: 2026-12-02 against the first two repos' main branches, and 2026-12-24 against superpowers 7.1.0 and Claude Code 2.1.358's `claude --help`.
