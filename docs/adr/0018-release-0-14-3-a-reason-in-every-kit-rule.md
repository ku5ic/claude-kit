# 18. Release 0.14.3: a reason in every kit rule

Date: 2026-12-20

## Status

Accepted

Amends [9. Release 0.10: the engineer in the loop, the rules as a gated skill, a visible claim checker](0009-release-0-10-the-engineer-in-the-loop-the-rules-as-a-gated-skill-a-visible-claim-checker.md)

Amends [6. Release 0.5: hooks run the gates](0006-release-0-5-hooks-run-the-gates.md)

Amended by [19. Release 0.15: deeper audits that run in parallel, and commits scanned after they land](0019-release-0-15-deeper-audits-that-run-in-parallel-and-commits-scanned-after-they-land.md)

## Context

Sources are the commits on `feat/release-0-14-3-a-reason-in-every-kit-rule`, each named where it's used, and the files they change.

- ADR 9 made each rule one line, a condition then an action, and kept its reasoning in `docs/rules.md`, which the model never loads. By a text search on 2026-12-20, 9 of the 207 rules in `skills/kit-rules/reference/` gave a reason.
- The Claude Code post "Rethinking Claude Code best practices" (claude.dev, 2026-12-16) says to write a kept rule as a normal sentence and to say why, since the reason also tells Claude where the rule doesn't apply. It says so of CLAUDE.md, and the author extended it to the kit's rules.
- From 2026-12-04 to 12-20, main sessions loaded a code pattern skill and then edited a file it covers 31 times. Before that edit they had opened `anti-patterns.md` 27 times, `practices.md` 17, and `upgrades.md` 15 (`docs/rules.md`, `6a312c1a`).

## Decision

- Every kit rule is a plain sentence that gives its reason in 12 words or fewer, the hard rules in `skills/kit-rules/SKILL.md` included. This reverses that part of ADR 9. `docs/rules.md` keeps the evidence behind a reason: the numbers, dates, and incidents.
- A reason is found, never invented. Each came from `docs/rules.md`, an ADR, a commit, an older version of the rule, or the author. Twenty-one had no source, and the author approved a reason for each.
- Every hook that names a skill says that loading it isn't enough, because the rules are in its reference files (`3da90dda`). In a pattern skill, the files every edit needs share the table's first row (`6a312c1a`).
- Every reference file of kit-rules and each `global_skills` skill is read as soon as the skill loads, where slop-patterns and engineering-fundamentals had said to read each before its step. The wording asks for it and no gate checks it.
- `skills-nudge` covers a read only inside the project, and an edit anywhere (`d8f675d2`). This narrows ADR 9, under which any read of a mapped file nudged.
- A prompt nobody typed, such as a subagent's report, keeps the reply target the last typed prompt set (`8e1fe1c6`).
- A chat claim about code, a version, or a result carries its source (`25f52cc`). `claims.only` limits the claim checker to the kinds of text it lists, so it can run on posts alone.
- Replies are short because a wall of text loses the reader's attention, which replaces a small working memory as the reason. `skills/kit-rules/reference/output.md` section 5 asks for sentences with one reading, and every prompt repeats its short form.
- The bash guard reads commands it used to pass because they were spelled another way: a hook manager's off switch (`f790fd5`), more ways to delete everything (`104fe5f`), a download run through `<(...)` (`f723f6e`), a credential named by folder, glob, or variable (`f5cddf5`), and a command that prints a stored token (`63e0f6b`).
- What `find -exec`, `xargs`, or `fd -x` runs is checked too, but it can only block (`87ba6ed`). The author wanted one new prompt, for a credential file `git add -A` would stage (`53ebde6`), and left the other gaps that need a prompt open in `SECURITY.md`.
- `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_SYSTEM` still pass on a commit. Past sessions set them to `/dev/null` to isolate a test repo, so a block would stop ordinary work.
- Scratch files are kept 14 days, down from 30, and `scratch_days` in the overlay changes it. A value below 1 counts as unset, because 0 would empty every scratch folder each day.
- The `/code-review` hook runs the full gate on the whole tree, as `kit run-checks --all` does, at the author's request. This reverses ADR 6's scope for the review gate only. Stop and `kit run-checks` still check what changed since the git base.

## Consequences

- The first session after the upgrade deletes scratch files 14 to 30 days old in every registered project, for everyone who hasn't set `scratch_days`.
- `git add -A`, `git add .`, or `git add <folder>` prompts when it would stage an untracked credential file git doesn't ignore. Ignoring the file stops the prompt.
- The rules take more of every session's and subagent's context. The 16 files of slop-patterns and engineering-fundamentals add 35 KB where both are global.
- A new rule needs a reason someone can trace or the author gives, or it isn't ready to add.
- A review runs every gate whole, so a large repo waits longer. In 0.5.0 a whole run took about 8 minutes in a large frontend repo (PR #10). A gate that would start after the review's 1,050-second budget is skipped.
- Whether the shared row gets `practices.md` and `upgrades.md` read shows only in later sessions, by running the same count again.
