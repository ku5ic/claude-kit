# 17. Release 0.14.2: review findings proved before they're reported

Date: 2026-12-11

## Status

Accepted

Amends [13. Release 0.13: kit rules outrank harness defaults, and the guards' holes closed](0013-release-0-13-kit-rules-outrank-harness-defaults-and-the-guards-holes-closed.md)

Amended by [19. Release 0.15: deeper audits that run in parallel, and commits scanned after they land](0019-release-0-15-deeper-audits-that-run-in-parallel-and-commits-scanned-after-they-land.md)

## Context

Sources are the commits on `feat/release-0-14-2-reviews-that-settle-and-rules-at-subagent-start`, each named where it's used, and the files they change.

- All 34 `/code-review` runs measured before this release had a prompt that asked for 5 to 10 findings and ran no verifiers. They reported 271 findings, and none came back empty. Twelve hit the cap of 10, and 23 reread the whole branch (`docs/rules.md`).
- The review's own prompt forbids verifiers, and none of the last six review forks opened `skills/kit-rules/reference/verify.md`, so a rule there reaches only the main session (`7c72a873`, `docs/rules.md`).

## Decision

- The main session proves each review finding before it writes the report. Wrong behavior takes a command, a scratch caller, or a scratch test that fails because of it, and a broken rule takes the rule and the line, both quoted. The proof changes nothing in the repo and runs in the foreground. A finding its proof clears is dropped in one line, one the setup can't run goes under Needs a runtime check, and any other stays as `info` (`skills/kit-rules/reference/verify.md`, `c24dcd06`).
- At the end of a plan, Claude runs `/code-review --max-findings all`, and reruns each step's proof the gate doesn't run (`c24dcd06`).
- A fix starts from its finding's proof as the red test. A later review covers only the changes since the SHA in the last report's Scope line, uncommitted ones included, and raises nothing that report lists (`c24dcd06`).
- When a review with no `--fix` finishes, the prompt hook adds a line asking for proof. After a finished review, the plan-done block opens with the reply for edits that are only its fixes (`7c72a873`).
- The line on facts, `<required-skills>`, and `<suggested-skills>` tell Claude what to do (`go/internal/hooks/replylength.go`, `go/internal/stackctx/stackctx.go`). This narrows ADR 13, under which the nudges state facts.
- `<required-skills>` asks for every kit-rules reference up front, and for another required skill's only when its table says to (`go/internal/stackctx/stackctx.go`). This narrows ADR 9, which asked for every reference of each.
- With `slop-patterns` in `global_skills`, every prompt tells Claude to check its reply against that skill before sending it (`go/internal/hooks/replylength.go`).
- Prettier leaves tables unpadded in the Markdown Claude loads: `CLAUDE.md`, `agents/`, and `skills/` (`.prettierrc.json`).

## Consequences

- A finding nothing proved shows as `info`, whatever severity the review gave it.
- A defect the first review missed stays missed until a user asks for a review of those lines.
- The hook's line appears only where the review's notification arrives as a prompt (`go/internal/hooks/reviewreport.go`).
- Claude Code's hook docs say text framed as system commands can trigger Claude's prompt-injection defenses, which shows the user the text instead (code.claude.com/docs/en/hooks).
