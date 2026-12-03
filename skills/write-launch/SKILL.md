---
name: write-launch
description: Launch copy for the user's own project, from its README and code. An announcement post, landing page copy, or the facts for a Show HN the user writes themself
argument-hint: "<post | landing | show-hn> [what's launching: the project, a release, or a feature]"
allowed-tools:
  - Bash(git status *)
  - Bash(git log *)
  - Bash(git describe *)
  - Bash(git branch --show-current)
  - Bash(git rev-parse *)
  - Bash(kit slop *)
---

# /write-launch

Launch copy that says what the project is, who it's for, and one thing it does that a reader can check, backed by the project's own README and code.

<!-- chat: only
In claude.ai chat, the arguments are the user's message and the material is what they pasted. Nothing can be run: if the README, manifest, or commit log this needs isn't in the conversation, ask for it.
-->

Loading this skill isn't enough. Before the step a row names, read its file.

| Before                   | Read                                                           |
| ------------------------ | -------------------------------------------------------------- |
| Step 1                   | `skills/slop-patterns/SKILL.md` and the rows it names for docs |
| Writing any of the kinds | [reference/launch-practice.md](reference/launch-practice.md)   |
| Copy that goes into a UI | `skills/slop-patterns/reference/design.md`                     |
| Step 5, writing the kind | [reference/kinds.md](reference/kinds.md)                       |

## Procedure

<!-- chat: skip -->

1. Kind: the first word of $ARGUMENTS, `post`, `landing`, or `show-hn`. Missing, ask with AskUserQuestion, `post` first. The rest names what's launching; blank means the project itself.

<!-- chat: end -->

<!-- chat: only
1. Kind: `post`, `landing`, or `show-hn`, from the user's message. Missing, ask, `post` first. Blank on what's launching means the project itself.
-->

2. Facts. Read the README, the manifest (name, version, license), and the docs it links.

<!-- chat: skip -->

For a release, read the commits since the last tag: `git describe --tags --abbrev=0`, then `git log --oneline --no-merges <tag>..HEAD`. With no tag, `git log --oneline --no-merges` over the full history.

<!-- chat: end -->

Every line of the output traces to these or to the user's message (`skills/kit-rules/reference/evidence.md` section 1). A user count, benchmark, quote, or comparison nothing backs stays out.

3. Pitch: one sentence on what it is, who it's for, and what it replaces or saves them. Can't write it from the facts, ask.
4. Proof: one thing a reader can check. A command and its real output, when the project defines the command and it changes nothing; otherwise a number the repo shows. Never invent output.
5. Write the kind in its shape, per [reference/kinds.md](reference/kinds.md).

<!-- chat: skip -->

6. Scan: `kit slop <path>`. Rewrite each hit by slop-patterns.

## Output file

Write to the path `kit scratch-dir launch <kind>-<slug>` prints.

<!-- chat: end -->

## Rules

- No superlatives. A competitor gets named only when the user names it and the difference is checkable.
- A fact the sources don't back gets a question, never a filler.
- Copy only. The page's look comes from the project's own design tokens.
- Never post, submit, or publish anything.

<!-- chat: skip -->

Arguments: `$ARGUMENTS`

<!-- chat: end -->
