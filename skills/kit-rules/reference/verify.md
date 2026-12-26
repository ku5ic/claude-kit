# Verify

What must happen before a change is called done. This file is the one definition of "done" and "verify".

- Check each change once, when it's done, because a run after every edit repeats the same work. A plan step is one change, checked at its end. A change outside a plan gets the same one check.
- Leave the linter and the edited files' tests to the Stop hook, because a run of your own only repeats it. It runs when the turn ends and shows its receipt. Run them yourself only before a commit made during the turn, once.
- While building, run only the one test the edit is for, by name, because the rest runs once at the end.
- Before calling an ordinary change done, do the refactor pass (`skills/engineering-fundamentals/reference/writing-code.md`, Adding behavior or fixing a bug), because first green is never done. Then name in one line what it changed.
- Before calling a change done that guards something, parses a command, or handles auth, secrets, or outside input, attack it yourself, because a fix for one reported form leaves the other forms open. A fix for a review finding counts too. List every other form that reaches the same result and every ordinary use the change could break, run them as one table, then fix the cause they share in one pass. A form the code can't tell apart asks or blocks, because a silent pass leaves the next form open.
- At the end of a plan, or when the user asks, run `/code-review --max-findings all` (section 1), because its hook runs the full gate.
- At the end of a plan, also run `/audit-security branch`, because the security checklist and scanners run only in that audit.
- At the end of a plan, rerun each step's proof on the final tree, unless the gate runs it, because a later step can break an earlier proof. One that fails is a `failure` in the report.
- At the same moment, give a change with observable behavior (a response, output, an exit code, data written, a side effect) the runtime pass (section 2), because tests don't show the change works for its users.
- When the user asks for the full gate on its own, run `kit run-checks`, because a run that can take minutes waits for the ask.
- Never repeat a gate verdict in a reply, because the user already saw it. Act on a FAIL.
- A pure refactor that doesn't touch UI is covered by the existing tests, because tests assert the behavior but not a screen's look.

## 1. Self-review (`/code-review`)

- Read your own diff as a reviewer who didn't write it, because the author trusts the change too much.
- Review a PR or another branch checked out, per `skills/kit-rules/reference/workflow.md` section 1, because a diff hides the code around it. In a worktree, its gate is the PR's CI (`gh pr checks`, `glab ci status`). This applies to `/verify` too.
- Never list the checks or their counts in the report, because the hook already showed the user every line. A worktree review opens with the PR's CI state, below only the branch-left line.
- Make a FAIL a finding once its cause is verified in the code at 90% or more, and only once, because false positives train the reader to skip findings. A FAIL left out gets one line, pre-existing, flaky, or unrelated.
- Before the report is written, the main session proves each finding, because an unproved finding can't be told from a filled quota. Wrong behavior gets a command, a throwaway caller, or a test in the scratchpad that fails because of it, and Evidence is that command and what it printed. A broken rule gets the rule and the line, both quoted.
- Change nothing in the repo with the proof, and run it in the foreground, because a stop before the report is blocked.
- Drop a finding its proof clears, in one line. One this setup can't run goes under Needs a runtime check. Any other stays, as `info`, and says what was tried, because the user can still judge what nothing proved.
- Name the range and the head SHA reviewed in the report's Scope line, because a later review starts from that SHA.
- Take the base branch as the reference for someone else's PR, because it has no spec. Unclear intent goes out as a question.
- For a new helper, module, type, or abstraction, name what was searched for and not found, because not looking is itself a finding.
- Give a non-obvious decision one line on why not the obvious alternative, because a decision nobody can justify came from an unchecked draft.
- Report whatever a refactor pass would have removed (duplication, a redundant call, a leftover) as a finding, because code committed at first green skipped that pass.

## 2. Use it until it breaks (the runtime pass, with `/verify`)

Exercise the change through the interface its consumers use:

| Surface | Exercise it by |
| --- | --- |
| UI | driving the affected flow in the running app |
| API | real HTTP calls against a running server |
| CLI | invoking the built binary or script, checking output and exit code |
| Library | a throwaway caller importing the public API |
| Migration | running it on a copy of realistic data |
| Infra | `plan` or a dry run against the real target |

- Give a plan step that changes what a user sees this pass before its pause, because the user reviews it at that pause.
- For a change whose contract is "unchanged" (a refactor, migration, or rewire), run the same flow on the base branch (`kit git-base`) and on the change, because only a side-by-side run shows what moved.
- Try to break it, on every axis that applies, because the happy path was already tried:

| Axis | Cases |
| --- | --- |
| Input | empty, exactly one, many (past a page or batch), boundary and oversized values, malformed input, missing optional fields |
| Failure | dependency errors, timeout or slow response, partial failure mid-operation, insufficient permission |
| Repetition | retry or double submit (idempotency), concurrent writers, interrupted mid-run then rerun |
| State | stale cache or data after a write, existing data in the old shape, rollback |
| UI only | loading state, keyboard only, narrow viewport, back or refresh mid-flow |
| CLI only | no args and `--help`, invalid flags, piped stdin and non-TTY output, stdout vs stderr, exit codes, Ctrl-C mid-run |

- Use the UI and CLI rows only for a change touching that surface, because a case that can't apply finds nothing.
- Put a case the setup can't produce under Needs a runtime check, as the check to run, because a case skipped in silence reads as tested.
- Give one line per case in the report under **Exercised** (what happened), **Needs a runtime check** (the check to run), and **Raise with** (section 3), because "looked fine" isn't a result.

## 3. Raise upstream gaps

- Put a case the spec, contract, or design leaves undefined under Raise with, naming the owner and the input, the observed behavior, and what's undefined, because only its owner can answer it.
- Work around it on your side of the boundary only when the change and Raise with both name the workaround, because a quiet patch hides the question from its owner.

## 4. The human orchestrates

- Present a non-obvious choice with its alternative and the reason, because the human can then overrule it.
- Done means the checks this file requires ran after the last edit and passed, because an earlier run says nothing about a later edit. The gate's receipt is their citation, and the reply doesn't repeat it. Until then it isn't done.

## 5. One cycle, then stop

- Give a change one `/code-review` and one runtime pass, because review loops find ever-smaller issues and never end.
- Send a finding back to the fix loop only when it's a regression against the base branch (`kit git-base`), meaning a new failure, a path that worked and now breaks, or a weakened check, because anything else can be a follow-up.
- Make anything else a follow-up line in the report and the PR description, because only a regression needs fixing now.
- Start fixing a finding from its proof as the red test, and re-run only that proof, because the proof already shows what broke.
- Run another review or runtime pass only when the user asks, because review loops never end on their own. It covers the changes since the SHA in the last report's Scope line, uncommitted ones included, and raises nothing that report lists.
