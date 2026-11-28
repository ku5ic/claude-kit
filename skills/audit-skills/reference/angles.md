# Angles

Each auditor takes one, over every file of its targets, and reports nothing that belongs to another.

## Prompt

Call the Skill tool with `skill` set to `claude-api` and `args` set to `prompt-audit` and the targets' paths, and follow its guide on those paths. It asks for a report and a diff. Its findings are candidates for The bar, and its diff becomes each one's Fix. Nothing is applied. When that skill isn't there, stop and return this line for the user to type, one per target, so its report can be read: `/doctor prompt-audit <path>`.

## Names

Every path, section, skill, agent, command, subcommand, flag, and tool a target names exists and does what the target says it does.

## Contradictions

Two instructions that can't both be followed: inside a target, or between a target and a project rule it cites or falls under. A step no tool in its frontmatter can do.

## Gaps

What a target leaves out, shown by its own text:

- A thing its description or a heading promises, and no line delivers.
- An input its arguments, steps, or tables admit (none, several, one that isn't there, a failed step), with no instruction for it.
- A step that needs a fact, a file, or a tool no earlier step provides.
- A reference file no row links, and a row whose file doesn't hold what the row says.

## Ownership

A rule or fact a target states that another file owns:

- The same rule or fact in a target and in another skill, agent, reference, or rule file, where one doesn't link to the other. The owner is the file the project's CLAUDE.md names for the topic, else the pattern skill for that stack or tool, else the file that cites the rule's primary source.
- A stack's or tool's own knowledge (a library's syntax, a CLI's flags, a spec's rules) written into a procedure skill or its `reference/`, when a pattern skill holds it, or two or more targets need it.

Its Source is the owner's text, quoted. Its Case is the two texts disagreeing, quoted, or a named change to the owner the copy misses. Its Fix moves the text to the owner, or cuts it, and leaves a link to the owner in each place it was.

## Placement

Material in a procedure skill's SKILL.md that `skills/meta-skill/SKILL.md` places in `reference/`. A pattern skill, and the procedure the steps walk through, are no finding. Each finding concerns where the block sits, not how long it is.

Its Source is that line of `skills/meta-skill/SKILL.md`, quoted. Its Case names the block's lines and the steps that load it without reading it. Its Fix moves the block to `reference/<area>.md`, adds a Before | Read row for the step that reads it, and repoints every line, in the target and in other files, that cites the block by section name.

## Guidance

Each rule in `practice.md` and the two files SKILL.md's Before | Read table names. A page that contradicts one of those two files is one finding against that file, its Fix `/meta-refresh <skill>`, never a finding against each target.
