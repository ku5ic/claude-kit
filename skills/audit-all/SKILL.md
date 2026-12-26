---
name: audit-all
description: Several audits of one target at once, in parallel, each with its own report, plus an index that joins them
argument-hint: "[audit names, such as perf security] <file, directory, branch, or none for the whole repo>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit code-graph *)
  - Bash(kit detect-stack)
  - Bash(kit git-base *)
  - Bash(kit scratch-dir *)
---

# /audit-all

Runs several `/audit-*` skills over one target in parallel. Each audit keeps its own procedure and its own report. This file only picks the audits, shares what they collect, and runs their agents from one queue.

## Pick the audits

1. Split the arguments into audit names, with or without `audit-`, and the target. If a name matches no audit, say so and stop. No target is the whole repo. `branch` is the changed files `skills/audit-security/SKILL.md`, Target, names, and an audit with no branch target of its own gets those files.
2. `<index>` is the path `kit scratch-dir audit-all <target-slug>` prints, and `<raw>` is that path without `.md`. Create `<raw>`, then run `kit code-graph files <directory> > <raw>/files.tsv`.
3. An audit applies when the target holds the rows its table line names. With names given, run those, and say in the index when one finds nothing it applies to.
4. With no names, ask once with AskUserQuestion, every time. Each group is one multi-select question whose options are the audits that apply, each with the files it would read. A group where one audit applies gets a second option, "None of these". A group where none applies is left out.

| Group | Audit | Applies when `files.tsv` has |
| --- | --- | --- |
| Code | arch | code or ui rows in two directories or more |
| Code | debt | code or ui rows |
| Code | perf | code, ui, or template rows |
| Code | tests | test rows |
| Risk | security | any row |
| Risk | ci | ci rows under `.github/`, or named `action.yml`, `action.yaml`, `.gitlab-ci.yml`, or `.gitlab-ci.yaml`, because `/audit-ci` covers no other CI system |
| Risk | infra | infra rows |
| Risk | flags | a flag SDK or helper, by `skills/audit-flags/SKILL.md` step 1 |
| UI and docs | a11y | ui or template rows |
| UI and docs | tokens | style or ui rows |
| UI and docs | doc-drift | doc rows |
| UI and docs | slop | doc rows |

Readiness, skills, and verify take their own input, so each runs only when named.

## Run them

1. Read each chosen audit's SKILL.md. Its procedure decides its parts, its checks, and its report. Run `kit scratch-dir <kind> <target-slug>` for each one's report path, and create its raw folder.
2. Overlaps run once, in the audit that owns them:
   - Security's step 9 runs the infra and CI audits. Leave out the one that's running on its own here, and keep the other.
   - Next to security, debt leaves out its Security debt category.
   - Readiness starts once arch's report is written, and links it.
3. Collect once, into `<raw>`, what two or more of the audits need: the stack, the import graph, the git log, a scanner's output. Every agent gets those paths.
4. Run the report-format skill's Earlier report for each audit, then split it into parts per `skills/kit-rules/reference/subagents.md` section 4. When the target's code and ui rows hold 3,000 lines or fewer, each audit is one part named `whole` instead, because three audits of a 2,500-line repo split by category took 15 agents.
5. Write every part to `<raw>/queue.tsv`: audit, part, state (`queued`, `running`, `done`, `failed`), and the path of its candidates file, in its own audit's raw folder, or `<raw>` for audit `all`. Start agents from the top until the limit in section 4 is reached, and start the next as each one returns, changing its state both times. A start the limit refuses goes back to `queued`. After a compaction, resume from this file.
6. With every part done, run the report-format skill's Refute once over all the audits' failures and warnings together, through the same queue, as parts `refute-<n>` of audit `all`. Name each finding's audit, so the agent can read what that audit says not to report. A rejected finding goes to its own audit's `rejected.md`.
7. Write the reports one audit at a time, each by its own skill and the report-format skill. Then write the index.
8. Run the report-format skill's Runtime checks once, for every report together.

## Index

At `<index>`, in the report-format skill's shape, with these narrowings:

- The Scope line names the audits run, the ones left out and why, and any part that failed.
- The TL;DR's Result opens with the worst health word of the reports, and its Decide says what to act on first across all of them.
- A table in place of Findings, one row per audit: its report as a link, its health word, its failures, warnings, and infos, and its read and total counts.
- `## Found by more than one` lists each problem two reports share, with a link to both. The problem stays in both reports.

## Reply

The index's path, the counts per audit, and one next action.

Arguments: `$ARGUMENTS`
