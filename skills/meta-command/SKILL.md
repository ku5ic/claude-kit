---
name: meta-command
description: Write a new command for the kit, such as a write, code, audit, pr, or meta one, from what it must do to every file wired in and a trial run. A pattern skill for a stack is meta-skill
argument-hint: "<what the command should do, or its name>"
allowed-tools:
  - Bash(git log *)
  - Bash(git show *)
  - Bash(git status *)
  - Bash(kit sessions *)
  - Bash(kit scratch-dir *)
  - Bash(kit slop *)
---

# /meta-command

Write a command the kit doesn't have yet: a skill the user types, or Claude starts, that follows the same steps each time.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before | Read |
| --- | --- |
| Step 1 | `skills/meta-skill/SKILL.md`, Procedure step 4 and Rules |
| Step 5, writing the files | [reference/command-shape.md](reference/command-shape.md), `skills/meta-skill/reference/skill-authoring.md`, `skills/meta-prompt/reference/prompt-practice.md` |
| Step 6, wiring it in | [reference/wiring.md](reference/wiring.md) |
| Step 8, the trial | `skills/meta-improve/reference/proposals.md`, Try it |

## Procedure

### Before writing

1. Scope. The command is: $ARGUMENTS. Blank, ask. Work in the kit's source checkout, found as `skills/meta-skill/SKILL.md` step 4 finds it. A stack's pattern skill goes to `/meta-skill`, so say so and run that one.
2. Look for the command that already does it. Read the description of every skill, and the full SKILL.md of any that comes close. When one covers most of the job, propose extending that one, and stop for the answer, because two commands for one job drift apart.
3. Read the two commands closest in kind, whole, with their `reference/` files. They show the family's sections, tone, and output. Then find how the job went without the command, with `kit sessions <pattern>` and the reports in `kit scratch-dir`. What went wrong there is what the command has to prevent.
4. Ask what steps 2 and 3 left open, in one AskUserQuestion call: what the command starts from, what it hands back, and what it must never do. Then research the practice it runs, when people outside the kit have written about it. Send one `kit:researcher`, and check each quote you'll rely on against its page.

### Writing and wiring

5. Write every file in one go: SKILL.md, each `reference/` file it links, and the sources file [reference/wiring.md](reference/wiring.md) names when step 4 used sources. A SKILL.md whose links lead nowhere isn't usable, so never stop between them.
6. Wire it in by [reference/wiring.md](reference/wiring.md), every row. Some rows no test catches.

### Checking

7. Run `go test -count=1 ./...` in `go/`, because the skill files sit outside the Go module and a cached pass hides a broken one. Then `bin/kit bundle chat --check`, and `bin/kit slop` on each new file. Fix each failure.
8. Try it. Say what the trial can cost at most, and wait for the yes. The prompt tempts the failure step 3 found. When the runs without the command do as well, tell the user before anything is committed, because a command nobody needs still costs every session its description.

## Reply

- The new skill's path, and the row in [reference/wiring.md](reference/wiring.md) each other changed file belongs to.
- The trial's counts, with the command and without.
- Each rule in it that has no source.

## Rules

- A rule another file owns is linked, never copied. The project's CLAUDE.md names the owners.
- The command assumes no language, framework, code host, or vendor (`skills/kit-rules/reference/workflow.md` section 3).
- What a command keeps in `reference/`, and when it pins a model or an effort, is in `skills/meta-skill/SKILL.md`, Rules.
