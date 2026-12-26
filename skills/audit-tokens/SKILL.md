---
name: audit-tokens
description: Design token audit, hard-coded values a token covers, unused, undefined, and duplicate tokens, and token color contrast
argument-hint: "<path, or nothing for the project root>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit contrast *)
  - Bash(kit tokens *)
---

# /audit-tokens

Audit how a codebase uses its design tokens.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before | Read |
| --- | --- |
| Finding the token sources | [reference/token-files.md](reference/token-files.md) |
| Running the checks | [reference/audit-checks.md](reference/audit-checks.md) |

## Run

Load the report-format skill and follow its Run section. With no target, take the project root.

## Procedure

1. Stack is in the `<repo-context>` block. Load the pattern skill for each UI stack in it (tailwind-patterns for `@theme`).
2. Run `kit tokens <root> > <raw>/tokens.tsv` on the project root, even for a smaller target, because a token is often set outside it. `<raw>` is the report's raw folder. The columns are kind, token, value, theme, where, uses, and see. Then find the sources the command doesn't read per [reference/token-files.md](reference/token-files.md), and add their tokens by hand. Generated outputs aren't sources.
3. Run the five checks in [reference/audit-checks.md](reference/audit-checks.md), hard-coded, unused, undefined, duplicate, and contrast.
4. Contrast comes from `kit contrast <fg> <bg>` only, never hand arithmetic. The thresholds are the wcag-audit skill's.

## Not a finding

- Two tokens that mean different things and only happen to share a value.
- A value written out where the token that holds it is meant for another use.
- An unused or undefined token that a dependency reads or sets, once the package shows it.
- A value in a generated file, or in the token source itself.

## Output file

Write to the path `kit scratch-dir tokens <target-slug>` prints. Each finding carries `file:line`, the value or token, and the token that should have been used.

## Rules

- A token or value the checks can't resolve is `unverified`, never a pass.

Arguments: `$ARGUMENTS`
