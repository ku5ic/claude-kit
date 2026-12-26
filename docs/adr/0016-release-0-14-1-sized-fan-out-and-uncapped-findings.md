# 16. Release 0.14.1: sized fan-out and uncapped findings

Date: 2026-12-07

## Status

Accepted

Amends [15. Release 0.14: rules that survive a compaction, and a closed retro loop](0015-release-0-14-rules-that-survive-a-compaction-and-a-closed-retro-loop.md)

Amended by [19. Release 0.15: deeper audits that run in parallel, and commits scanned after they land](0019-release-0-15-deeper-audits-that-run-in-parallel-and-commits-scanned-after-they-land.md)

## Context

Sources are the commits on `feat/release-0-14-1-sized-fan-out-and-uncapped-findings`, each named where it's used.

- Under ADR 15, `skills/kit-rules/reference/subagents.md` section 4 split a skill's work whenever its parts were independent. On a 45-line file, eight `/code-deep-review` agents spent 450,523 subagent tokens, against 82,986 for the Design agent alone with the other passes in the main session. On a four-file package, the unsplit passes missed most of the test-coverage gaps the split ones found (`e11390e4`).
- `/code-challenge` kept 3 to 7 blocking findings. On a plan seeded with nine defects, it packed them into seven findings, and uncapped it reported one finding per defect (`f698001`).
- The report format asked a TL;DR to hold everything the reader must act on, in at most 3 bullets (`79cac57`).
- `skills/meta-skill/reference/skill-authoring.md` asks for a Contents line on a reference file over 100 lines. Nothing checked it, and two files had none (`1fd49c3`).

## Decision

- A target the main session reads in a handful of reads, such as one or two short files, runs unsplit, except a part the skill gives its own agent. Anything larger splits as before (`e11390e4`). This replaces ADR 15's split of any skill's independent parts, and ADR 15's other decisions stand.
- `/code-challenge` reports every blocking finding that survives its filter, most severe first, and none when the change is sound (`f698001`).
- A report's TL;DR has no bullet ceiling: one bullet for each thing the reader must act on, unless a skill's template sets its own count (`79cac57`).
- `TestKitRepo` fails a reference file in `skills/` or `.claude/skills/` that runs past 100 lines with no line starting `Contents` in its first 10 (`1fd49c3`).

## Consequences

- On one or two short files, `/code-deep-review` runs every pass but Design in the main session; Design keeps its own Opus agent on every target (`docs/rules.md`).
- A challenge of a weak plan can report more than seven blocking findings.
- The commit-body, `code-history`, and `code-visual` word and bullet ceilings stay as they are.
