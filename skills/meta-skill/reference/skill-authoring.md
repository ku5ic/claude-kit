# Skill authoring

- The description says what the skill does and when it applies, in the third person, key use case first. The listing cuts it at 1,536 characters.
- No `<` or `>` in a description, since they show as entities. Use square brackets.
- The name is lowercase letters, digits, and hyphens, at most 64 characters. A skill the chat bundle uploads to claude.ai also can't have `anthropic` or `claude` in its name.
- SKILL.md stays under 500 lines. Reference files link straight from SKILL.md, one level deep.
- A reference file over 100 lines opens with a table of contents, a line starting `Contents:` within its first 10 lines.
- After a compaction, a re-attached skill keeps only its first 5,000 tokens. What must hold goes first.
- One term per concept throughout.
- Superseded guidance goes in a collapsed Legacy block, never a date-conditional sentence. A pattern skill's changes follow [pattern-skill-content.md](pattern-skill-content.md) instead.
- A line the model would follow unprompted goes, unless it names a path, a command, a step order, a stop, an output shape, a threshold, or a project rule. A pattern skill's entries follow [pattern-skill-content.md](pattern-skill-content.md) instead.
- The wording fits the failure it's for:

  | The failure | Wording that works | Wording that doesn't |
  | --- | --- | --- |
  | Knows the rule and skips it | A flat rule with its reason, and the excuse it answers | "Prefer", "consider" |
  | The output has the wrong shape | What the output holds, part by part, in order | A list of what to leave out |
  | A required part is missing | A slot for it in the template | A reminder beside the template |
  | The behavior depends on a case | A condition anyone can check ("if the file exists") | A rule with exceptions after it |

- An example shows a real input and its output, never a placeholder for one.
- Where several tools or approaches work, the skill names one default and the case for leaving it.
