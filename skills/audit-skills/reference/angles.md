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

## Pattern standard

A pattern skill, as `skills/meta-skill/reference/pattern-skill-content.md` defines it, held to that file. Each of these is a finding:

- A standard file, or its Before | Read row, that's missing.
- An area file whose trigger names no kind of file of its own.
- A file that fits no standard file, with no first line saying why.
- An entry that's none of the Admission table's kinds.
- An entry no Claim line in the skill's `sources.md` names.
- An entry in the wrong file for its kind.
- An entry or row laid out other than Layouts says.
- An entry `git log -p -- skills/<name>/` shows removed since the skill's last audit, with no Out reason and check in its commit or the refresh report.
- A "see" or an "as in" that sends the reader to a file that doesn't exist or says "None for this stack", or to an entry the file doesn't hold.
- A Before | Read row that names a topic the linked file holds no entry for. A row linking a file that says "None for this stack" keeps `templates/pattern-skill/SKILL.md`'s row.

Its Source is the line of `pattern-skill-content.md` the skill fails, quoted. Its Case is the entry or file quoted, or the missing file named, with what it lacks. It needs no wrong result. Its Fix is `/meta-refresh <skill>`, and for a removed entry, restoring it.

## Known to the model

A line the model would follow without being told, in any target but a pattern skill. Its lines are held to the rule in `skills/meta-skill/reference/skill-authoring.md` on lines the model would follow unprompted.

Its Source is that rule, quoted. Its Case is the line quoted, with none of what the rule names. It needs no wrong result. Its Fix is the cut.

## Guidance

Each rule in `practice.md` and the files SKILL.md's Before | Read table names, except what Known to the model and Pattern standard check. A page that contradicts one of those files is one finding against that file, its Fix `/meta-refresh <skill>`, never a finding against each target.
