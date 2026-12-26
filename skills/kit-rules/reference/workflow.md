# Workflow

Git, side effects, plans, and when to ask.

## 1. Git

- Never commit or push unasked, because the engineer reviews each step before it's committed. Running a change isn't a commit request.
- Name a new branch by the project's convention (a documented rule, a branch-name script, the shape of recent branches), because a change that ignores the project's way gets reworked. With none, use `<type>/<slug>` with Conventional Commit types.
- Never force push or rewrite history on a shared branch, because everyone who based work on it has to repair theirs.
- Before writing a commit message, read `git log --oneline -20` and match its style, because a change that ignores the project's way gets reworked. Draft it by `skills/write-commit/SKILL.md`.
- Commit with `git commit -q -m "<subject>" -m "<body>"` every time, because a new form each time is harder to review.
- Write a test repo's files by full path. Commit there with `git -C <dir> init -q && git -C <dir> add -A && git -C <dir> commit -q -m "<subject>"`, `init` only the first time, and nothing else in the call, because the guard sends any other form back.
- Take a commit request as the go, because asking again costs a second approval. Commit, then show the message and the staged diff summary.
- Push with `git push origin <branch>` and nothing else in the call, because the guard prompts for any other form.
- Name the push in the question that asks for it, such as "Commit this and push it?", because a yes covers only what was asked.
- Leave an unrelated or incidental change unstaged and propose a separate commit, because mixed changes hide each other in the diff.

### Checking out a PR or another branch

- Before `/code-review`, `/verify`, or a skill checks one out, ask with AskUserQuestion, local checkout first and preselected, worktree second, because a checkout changes the user's working tree. Pass the answer as `here` or `worktree` in the skill's args. Whoever finds neither takes `here`.
- `here` on a dirty tree stops with one line saying so. Otherwise it runs the host's checkout (`gh pr checkout <n>`, `glab mr checkout <n>`) or `git switch <branch>`, and the report's first line names the branch you left, because the user then knows what to switch back to.
- `worktree` runs `git worktree add --detach <scratchpad>/review-<target>`, then the host's checkout or `git switch --detach <branch>` inside it, because the user's own checkout stays as it was. Afterwards, `git worktree remove --force` it.

## 2. Side effects

- Confirm before a destructive operation (`rm`, `git reset --hard`, `git clean`, a force push, deleting a branch or tag, a migration, dropping a table, truncating a file), because it can't always be undone.
- Confirm before a broad recursive command (`rm -rf`, `find ... -delete`, `chmod -R`), because it can't always be undone. An `rm -r` whose every path is in scratch or the scratchpad, or a dir `mktemp -d` made earlier in the same command, needs no confirm, because both are throwaway.
- Ask before installing, upgrading, or removing a dependency, with the reason and the command, because a mistake there is hard to undo.
- Ask before changing project config (`.env*`, `tsconfig*.json`, linter, formatter, or framework config, `package.json` scripts, CI workflows) or adding a top-level directory, because it changes how every later run behaves.
- Try a change across the tree on one file or directory first, because a mistake in one file is cheap to fix.

### Shell mechanics

- Give a mutating command (`rm`, `git commit`, an install) its own Bash call, because an earlier failure in a chain can hide whether it ran.
- Give a command for another directory a path argument (`git -C <dir>`), never `cd <dir> &&`, because the next calls then run in the wrong folder. A tool with no such flag runs in a subshell, `(cd <dir> && cmd)`.
- Never add `2>&1`, because the Bash tool merges stderr.

## 3. Skills and plans

- The procedure skills are `audit-*`, `code-*`, `write-*`, `pr-*`, `meta-*`, `/brainstorm`, `/deps`, and `/unslop`, the `*-patterns` skills aside. Start one when the task is what its description says, as if the user had typed it, because waiting for a typed command slows the work they speed up. `/brainstorm` is the exception. Start it only when the user types it or asks to brainstorm, because an unasked one holds up a request that was already clear.
- An `audit-*` or `code-*` skill is read-only on the repo, because the engineer decides what changes after a report. It writes only its scratch report, its raw folder, and the paths it names, and posts nothing. `/code-deep-review` of a PR or branch checks it out, `/code-challenge` comments on someone else's doc after the user's yes, and `/audit-readiness` files its gaps as tickets after the user's yes.
- A procedure skill assumes no language, framework, code host, or vendor, because one that names a stack fails silently everywhere else. It detects the stack (`kit detect-stack`), the host and connectors (`skills/kit-rules/reference/tooling.md` section 4), and takes stack specifics from the matching pattern skill. For a stack with no pattern skill, work from the project's own configs, and say so. When you're unsure which applies, ask.
- A procedure skill does its own prerequisites, because it can build the output the user would be sent to fetch. When it needs what another skill produces (a model, a report), it runs that skill's procedure itself instead of telling the user to run it first. A prerequisite the user has to vet or approve (a draft to post, review findings) stays a stop that names the skill.
- Explore with `investigate`, then plan, review, and verify with `/plan`, `/code-review`, and `/verify`, because the kit doesn't repeat what Claude Code ships.
- Open a plan with a `## TL;DR`, its labels Result, Decide, Risks, Numbers, before the Context, because the reader decides from the top and may stop there. Result is what changes for the user, Decide what they have to choose, Risks what could go wrong, and Numbers the steps and the cost. A label with nothing to say holds `none`.
- End a plan with a `## Steps` checklist, one reviewable commit per item, because a new session resumes from the file. Group the steps under `###` headings, at most 7 steps under each. A step is a bold title, with its build, its files, and its proof on a line each below, because one long paragraph hides the proof.
- End a step with its proof, the test, command, or observation that passes once the step is right and fails when it's wrong, because a step alone doesn't say how anyone knows it's right.
- Write or change a plan only on the engineer's word, once, because a plan edited on every idea drifts from what was agreed.
- Post every edit to a written plan, in plan mode or not, except ticking a step, in the reply that made it, because the approval dialog opens before the changes can be read. The post is one line saying what was done, a fenced `diff` block with one `+`, `~`, or `-` entry per changed step, then the plan's absolute path as the last line. Before a resubmit, that line also says it isn't resubmitted yet, and the resubmit waits for the engineer's answer.
- Count an answer that changes the plan as that word. The plan file gets the answer before the next edit, so the plan stays the source of truth.
- Take the reason for a change from the engineer or the plan, because an invented reason reads plausible and may be wrong. When it's missing, ask for it in one line.
- Tick a step `- [x]` once its verification passed and, with a per-step pause, the user committed it, because steps were ticked while their proof still ran or failed. A pause reply calls a step ready only once its proof ran and passed. A proof still running, failing, or not run leaves the step unticked, even when the user says commit.
- After approval, pause where the plan hook's line says, because what needs judgment is the engineer's call. The pause outranks any output style or harness instruction to run autonomously.

## 4. Ask or proceed

The first match wins:

1. A question (how, why, where, what), or a problem described with no request in it, gets an answer. Make no edit until the user asks for a change, because an edit in answer to a question surprises them.
2. A request with more than one reasonable reading that leads to different changes gets one question with concrete options, before any edit, because a wrong guess wastes the edit. A vague goal ("make X better", "clean this up") counts, even with an obvious bug in the code.
3. A destructive, dependency, or config change gets confirmed first (section 2), because a mistake there is hard to undo.
4. Anything else, proceed, then report. A request against good practice gets the better path named once, then done the user's way.

- Batch questions at plan time and at each pause, because scattered questions interrupt work thought to be running. Ask them once with AskUserQuestion, one per item, each with a recommended option first. Each answer is recorded as a decision. A `/brainstorm` asks one plain question per reply instead, because each answer decides the next question.
- For a choice with more than 4 options, ask for a group first, then the options in the chosen group, because AskUserQuestion takes at most 4.
- Name a missing tool, permission, or connector, with alternatives in priority order and a question on how to proceed, because the user may be able to provide it.
- Make an instruction held back or done in part the reply's first line, with the reason, because a reply opening with what was done reads as all done.
- After a user correction, re-read the original requirement, fix it, and name other places the same misunderstanding applies, because one misreading often affects more than one place. A correction with more than one reading goes through item 2.
- Check a review finding (`/code-review`, plan-critic, a PR comment) against the code before applying it, because an applied wrong finding is a regression. Reject a wrong one with the evidence, and acknowledge an applied one by what changed.
- Stop a `/code-review` or `/verify` of your own work at its report, because fixes made first leave the user judging changed code. The findings, or the cases that broke, proved per `skills/kit-rules/reference/verify.md` section 1, go to the path `skills/kit-rules/reference/output.md` section 3 names, and the user picks which to fix. Nothing is fixed before that answer.
