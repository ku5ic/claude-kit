<img src="assets/claude-kit-mark.svg" alt="" width="40">

# Why the rules say what they say

The rules in `skills/kit-rules/reference/` are written for the model, each a plain sentence with a short reason. This page holds the evidence behind those reasons, meaning the numbers, dates, and incidents, plus the examples and exceptions that were cut from the rules. It's for people. The model never loads it, and a rule never cites it.

A rule a hook already enforces isn't in the rule text. The block message carries it at the moment it matters. Where that happened, the section below names the hook.

Every skill with references lists them in a "Before | Read" table: an action, then the file to read before it. In real sessions before 0.10.0, 40 of 168 pattern-skill loads went on to read a reference, because the old tables listed files by topic and nothing tied a file to a moment. A one-line rule to read the reference that fits the work failed the `ambiguous-ask` eval in 3 of 3 runs. The trigger table in kit-rules passed 3 of 3. The tables still got skipped in the session that wrote them, so 0.10.0 added `reference-gate`, which denied every tool call until each loaded skill's table files were read. It was removed on 2026-11-12. It made every reference load whatever the task, so writing a six-line bash fixture pulled in the pytest, Playwright, and React Testing Library references. Without it, `slop-comment` passed 5 of 5 runs at 0.9.0 and 2 of 3 on 2026-11-12. The skills log still records each reference read, which is how the read rate gets measured now.

A pattern skill's first row links every file an ordinary edit needs. From 2026-12-04 to 12-20, main sessions loaded a code pattern skill and then edited a file it covers 31 times. Before that edit they had opened `anti-patterns.md`, whose row plainly matched, 27 times. `practices.md`, behind a row listing topics, came to 17, and `upgrades.md` to 15. The shared row reads 12 KB at the median, and tooling and topic files keep their own rows, so it doesn't bring back what the gate loaded.

**A reference is opened with the Read tool.** On 2026-12-25 a session read six kit-rules files in two Bash calls. Claude Code showed the first 2 KB of each call and saved the rest to a file, because the author's settings hold `bashOutputMaxChars: 10000`. Part of the git rules stayed unread until the author asked whether they had arrived.

A trial the same day ran one setup prompt in auto mode. Without the rule, Opus 5.6 first opened the references through Bash in 6 of 6 sessions. With it, 5 of 5 opened every one with Read, and nothing was cut. The one session without the rule that had the author's limit got 3 cut outputs, and then read 4 of the files again. Sonnet used Read without the rule, in the one session tried.

**Rules arrive when their work starts.** For a while, every reference of kit-rules and each `global_skills` skill was to be read at the start. Between 2026-12-02 and 12-25, 450 of 468 sessions that loaded slop-patterns opened none of its files, and so did 398 of 403 with engineering-fundamentals. Those counts miss a file read through the shell.

Since 0.15.0 a hook sends the text itself, as a note of at most 3,000 characters, when the work it covers begins. On 2026-12-25 a trial had Sonnet build one small Go feature five times each way. A test was seen to fail before the code in 5 of 5 runs with the notes, in 5 of 5 with the skill loaded at the start, and in none with neither. The linter found 2, 2, and 7 error-handling problems. The slop notes showed no difference there, because no run wrote more than a few tells.

The source note holds the limits on functions and files because Go code in this repo breaks them. From 2026-12-01 to 12-25, `golangci-lint` reported 53 functions with too many branches, 19 files over 500 lines, 7 functions over 50 lines, and 2 places nested too deep. A finding seen in two sessions counts twice.

**A framework's description names its files.** On 2026-12-25 Haiku made a one-line edit in small projects with no manifest the kit reads. With a description of topics, it loaded the Django skill in 5 of 5 runs and the Rails one in 2 of 5. With the topics cut and nothing in their place, that fell to 2 and 1. Naming the framework's files and its language skill brought 15 of 15 and 11 of 15.

**The required skills arrive loaded.** One start hook held kit-rules and slop-patterns, with no room for engineering-fundamentals. From 2026-12-20 to 12-24, the gate refused a call from 185 subagents, and 828 of 884 refusal lines in their transcripts named engineering-fundamentals alone. Since 0.15.0 a second hook brings the rest, and the main session gets the same two at each start and after a compaction.

**A kit agent reads only its own list.** From 2026-12-20 to 12-24, a `kit:auditor` run read a median of 124 KB of rule files, 31% of everything its tools returned. Most of those files cover edits, commits, and replies, which an auditor never makes. Since 0.15.0 each `agents/*.md` names the files its job needs, and the start hook tells a `kit:` agent that its list replaces the "Before | Read" tables. Any other agent goes by the tables, and reads each file before the work its row names. `gatherer`, `researcher`, and `claim-checker` also start without the CLAUDE.md files, because the prompt they get holds what they need.

**The session start names a command for each moment.** On the author's machine, Claude had never started 34 of the 50 commands by itself, in every transcript kept up to 2026-12-24, `/code-impact`, `/code-evaluate`, and `/code-history` among them. On 2026-12-24 three requests that each fit one of those three ran five times with the table in `hooks/commands.md` and five without. With the table, 15 of 15 runs started the right command first, against 10 of 15 without it. Two requests that fit no command started none in either case. A command that posts, or that only the user starts, stays out of the table.

**The same file names a command for a question.** On 2026-12-24 three requests, one each for `kit about`, `kit sessions`, and `ast-grep outline`, ran five times per version of the kit. The command was the first call on the project in none of 15 runs without the second table, and in none of 15 with rows in `tooling.md`. With the table it was in 15 of 15. A request that fits none started none in any version. So the rows were left out.

**Hard rules sit in kit-rules' SKILL.md.** After an automatic compaction Claude Code puts back the start of each invoked skill, up to 5,000 tokens (code.claude.com/docs/en/skills). The rules a session must still follow then get one line each there, naming the section that owns it, and `go/e2e/kit_repo_test.go` holds the file to the 5 KB budget.

## Precedence

**The kit's rules win over defaults.** Before dba9678, nothing in the system prompt put the kit's rules ahead of an output style's or the harness's own instructions. The `kit:precedence` section says the kit wins where they conflict. It sits at the top of a thread, and deep in a session the output style's per-prompt reminder is what lands next to the prompt, so the mod also puts a one-line `kit:` reminder on every prompt (db39bb3). On a Team or Enterprise org, or with managed settings, Claude Code can skip the mod's `prompt.compose` hook, so a prompt carries the section's text once, and again after a compaction (94732ed). In a new session or after `/clear`, that's the first prompt once an interactive session on the machine has recorded the skip, else the first prompt after an answered turn (54e2580).

## Output

**Length.** Concise means a lot of information in few words. Short and missing something is wrong, and so is complete and padded. A wall of text loses the reader's attention, so one idea per line and nothing they already saw. Until 2026-12-20 the reason given was a small working memory. Adults with ADHD do score lower on working memory [on average](https://pubmed.ncbi.nlm.nih.gov/23688211/), but an average says nothing about one reader. In a [2017 study](https://pubmed.ncbi.nlm.nih.gov/28742115/) of 90 students, those with more inattention symptoms let their minds wander more while reading and understood less, and working memory had no effect on either.

**No word target on a reply.** The kit once stated a number of words for each reply, and named a reply that ran past it. A target cut a long reply that's all facts and passed a short packed one (de00c016). On 2026-12-25 the author called a reply of 107 words a perfect example, and the old 40-word target would have flagged it. So 0.15.0 removes the targets. Claude Code's output style decides how long a reply runs, and the kit decides how it's laid out.

**One set of rules for every reader.** On 2026-12-25 the author asked for text that a reader with ADHD, or with too little time, can skim. The rules for that covered reports only. They now cover every text, because a report or a post reaches readers as busy as the author.

They follow the six principles of "Writing for Busy Readers", by Todd Rogers and Jessica Lasky-Fink, as their [checklist](https://writingforbusyreaders.com/wp-content/uploads/2023/10/Writing-for-Busy-Readers-Checklist.pdf) lists them. Two pages about the book hold the findings behind the wording:

- Headings [doubled the clicks](https://nextbigideaclub.com/magazine/writing-busy-readers-communicate-effectively-real-world-bookbite/45483/) on the lower part of a newsletter, and the first paragraphs lost no readers.
- Bold makes people more likely to read the bold part, and [less likely to read the rest](https://news.harvard.edu/gazette/story/2023/10/tips-on-how-to-connect-with-people-who-dont-have-time-to-read). So the rule for reports that allowed one bold phrase per bullet went.
- The same interview says that each extra request makes readers less likely to act on any of them. It also says that readers mostly care less about a text than its writer does.

**Clear sentences.** The author asked for sentences with no second reading. W3C's guidance for people with cognitive and learning disabilities asks for [no clauses inside clauses](https://www.w3.org/TR/coga-usable/), and an [MIT study](https://news.mit.edu/2022/legal-writing-understanding-0307) found them the biggest obstacle in legal text. The passive voice did no harm there, so "name who acts" is about the missing actor. The rest are from style guides: Google's on [one idea per sentence](https://developers.google.com/tech-writing/one/short-sentences), [one term per thing](https://developers.google.com/tech-writing/one/words), [pronouns](https://developers.google.com/style/pronouns), and [conditions first](https://developers.google.com/style/clause-order), and Microsoft's on [words with one meaning](https://learn.microsoft.com/en-us/style-guide/word-choice/use-simple-words-concise-sentences). Bold word starts (Bionic Reading) aren't used, since a [2024 test](https://pubmed.ncbi.nlm.nih.gov/38723450/) of 100 paragraphs found no gain in reading speed.

**No word budget on a file.** The kit once sent back a plan, a report, or a post that ran over a number of words. In the 30 days to 2026-12-24 that sent back 113 subagent reports. 64 came back word for word, and 17 came back at least 5% shorter. Those 17 had lost 24% of their `file:line` places and 16% of their paths.

On 2026-11-16 the author had already doubled the budget for plans. A plan cut to fit leaves out what the engineer following it then has to guess. So 0.15.0 removes the budgets, and nothing holds a text to a length.

**How a text reads.** Word limits cut facts and left texts as dense as before (d7172de4). Since 0.15.0 a hook checks how a plan, a report, or a post reads, whatever its length (590f7e0b). The author named what makes a text hard to get through on 2026-12-24. It was too much detail up front, dense sentences, and too many items.

**Its limits.** On 2026-12-24 a script counted the packed sentences in this repo's plans and reports. The author chose 1 in 5. The 60-word block and the 300 words without a heading came from the plan the author approved, not from a study.

| Sent back past | Plans, of 7 | Reports, of 84 |
| -------------- | ----------- | -------------- |
| 1 in 5         | 3           | 16             |
| 1 in 10        | 7           | 49             |

**The short top.** None of the seven plans in this repo opened with what to decide (cb6e6d7a). Each report template had its own top, so a missing decision or risk didn't show (1d683e64). Four fixed labels let the reader and the check see a gap.

**The limits are rules too.** On 2026-12-24 a plan prompt and a report prompt ran five times each with the limits in the rules and five without. No text written without them passed `kit compress --top`, and all ten written with them did (187da5e8).

That was the second wording. In the first, the 7-item limit stood only in `output.md`, and four of the five report runs never saw it. So kit-rules' SKILL.md names the numbers.

**A rewrite keeps its facts.** The reports cut to a word budget had lost a quarter of their `file:line` places, and nobody was told (5f243d60). So the rewrite of a text that went back is compared with that text, and each missing fact is named (0674825a).

**Relayed output says whose it is, a commit doesn't.** The company page "Taking Responsibility for AI-Generated Content" asks that raw model output passed on be labelled. A commit is the engineer's reviewed work, and the commit guard blocks AI signatures, so the author kept commits unlabelled.

**What always survives.** A tradeoff that flips the decision, a risk that bites later, and a confirmation before an irreversible action are the things a reader can't recover if they're cut. A guess, a label, or a "not run" line doesn't survive: on 2026-11-21 the author asked that nothing unverified reach them, since a flagged or hedged claim hands the checking back to the reader. A check that needs a running system stays under Needs a runtime check, as a check to run.

**A command offered as the next action is run first.** A next action that errors costs the reader the one move they were primed to make.

**Where output goes.** Any tool may write a file. Since 0.10.0, `bash-edits` gives a file a Bash command changed the checks an Edit gets (slop, weaken, imports, tokens, sanitize, format), so `sed -i` no longer skips them; it can only send a failure back after the write, where an Edit's guard stops it before. A written report replaces its own summary because restating it in the terminal doubles the reading. A forked `/code-review` hands its findings to the parent as a task notification the user never sees, so the user was twice asked to decide on findings they never saw (058bf81). Returned findings go to a file first (f646fa5).

**External communication.** Someone else reads it on their time, and they usually know the project better than the writer. A generic reason ("improve readability") says nothing a reviewer can check.

## Evidence

**Check it or don't say it.** Up to 0.9.0 the rule was "check it or label it", with four confidence labels (`verified`, `likely`, `hypothesis`, `unknown`) and a provenance axis. In practice a label became a way to state an unchecked fact while looking careful, and the reader still had to do the check. A fact about the code, a version, or a result is now checked or left out. On 2026-11-21 the author dropped the last labels, since an idea offered as `likely` or `hypothesis` still handed the reader a guess to check. On 2026-11-24 the rule stopped saying a tool had checked the claim: Claude had read a file with a tool, then cited a line number it assumed. The source has to show the claim.

**A chat claim carries its source.** No hook can hold a chat reply before it's on screen, and false claims in chat had got the author into trouble. The author had `verify-claims` off because it ran too often and slowed the session, and on 2026-12-20 chose a source beside each claim instead. Since 2026-12-25 the source goes at the end of its sentence, where the author can see that the claim was checked. The note that says so names what a source looks like. In a trial that day, a note without those words left 9 of 50 table rows with no source over ten answers, and one with them left none of 57. The Stop pass then checks that the cited file, line, or SHA exists, not that it supports the claim.

**Every statement, and its supporting detail.** From the same company page. A reader of a plan or report takes each line as checked, not only the conclusion, so a wrong number or a wrong "already does" list misleads as much as a wrong conclusion.

**A result the user reports is taken as given.** Explaining why it happened, or adding caveats to it, spends the user's time on something they didn't ask about.

**Misuse or defect.** Most "library bugs" are usage errors, so the call site is the first suspect. Reading the dependency's contract (docs, types, source) settles it, memory doesn't. A known defect is often already in the tracker or changelog. Three failed fixes means the diagnosis is wrong; a fourth patch is guessing.

**A test failing after a refactor.** Adjusting the assertion to match the new output silently is the failure mode. A test asserting user-visible output is almost always guarding real behavior.

**Enforced by hooks.** With the strict preset, the claims hook (`go/internal/hooks/claims.go`) sends back unconfirmed claims in a plan, a subagent report, any skill's report in scratch but `/unslop`'s and a written prompt's, or a post. A chat reply then gets only the no-model pass at Stop, on its bare `file:line`, paths, SHAs, and symbols, and is corrected on the next turn (c292b51), which is why the rule itself has to hold for the rest.

## Change

**Minimal is measured against the defect, not against caution.** A one-line fix to a one-line bug is minimal. A one-line fix that papers over a broken abstraction isn't, and that's the reason to state for a bigger change. New features and requested refactors have no defect to be minimal against, hence the scope line.

**Precedent before writing.** A project's own way of solving a problem beats a generic best practice, and a change that ignores it gets reworked in review. An absence of precedent is a finding too. Not a mandate to read the codebase first: a one-line fix needs no check, and a new module, API shape, or file does. A divergence with a stated reason is a decision. One without is a defect.

**The option order** (not needed, already here, stdlib, platform, installed dependency, one line, new code) puts the cheapest maintenance first. CSS over JS and a DB constraint over app code are the platform cases.

**Blast radius.** A one-line change to a widely imported module is a wide change wearing a small diff. Consumers that can't be listed quickly are a risk the reviewer should hear about before the edit.

**Blast radius over time.** Old readers and writers keep running while a new format rolls out, so a one-step change to a stored format breaks whichever side deploys second.

**Dead code.** Version control holds the history, so commented-out code only costs readers. Code that looks pointless often guards a case nobody wrote down, and its history is where that case shows up.

**Preparatory refactors.** A refactor mixed into a behavior change hides the behavior in the diff. Landed first with its tests unchanged, it proves it changed nothing, and the change after it stays small.

**Comments.** If removing a comment wouldn't confuse a future reader, it shouldn't exist. A "why" that needs a paragraph belongs in the commit message. `shortcut:` comments are collected by `/audit-debt`.

**Edit, not a script.** On 2026-12-24 two requests, one with three edits and one with twelve over four files, ran five times each per version of the kit. With no rule, 5 of 10 runs changed the files only with Edit. Three used Python or `sed`, and two rewrote whole files. With a row in `tooling.md` it was 3 of 10, and only one of those runs had seen the row. With a line in `change.md`, in two wordings, it was 15 of 20. Six of the 20 never opened that file, and four of those used a script. With the line also in SKILL.md, which every session starts with, it was 10 of 10.

**Formatting** left the rule because each write is formatted by the project's fixers, or by kit.yml `on_edit` where none claims the file.

**Principles.** KISS, YAGNI, DRY, and SOLID are enforced by the judgment each turns on, not by the acronym. A preference dressed as a principle isn't a finding. DRY's exception (copies with divergent lifecycles) exists because merging them couples things that change for different reasons.

**Never simplified away.** Input validation, data-loss error handling, security controls, and accessibility look like excess to a simplifier and aren't.

## Verify

**Hooks run the gates, Claude runs them on request.** The Stop hook checks a turn's edits, and the `/code-review` hook runs the full gate. Each shows the user a receipt. Claude runs `kit run-checks` only when the user asks for the gate, because a full run can take minutes. Repeating verdicts in a reply only doubles what the user already saw.

**Tests aren't the runtime pass.** Tests prove the asserted paths pass, not that the change works for whoever consumes it. A pure refactor is covered by its tests, except in UI, where tests don't assert the look.

**A FAIL needs 90% confidence to become a finding** because a review full of false positives trains the reader to skip findings.

**Starting it and seeing it respond isn't verification.** The axis table exists because the happy path is the one case that was already tried.

**Upstream gaps.** A case the contract doesn't define belongs to its owner. Patching around it quietly hides the question from the one person who can answer it.

**One cycle, then stop.** Without a stopping rule, review loops find ever-smaller issues and never end. A regression against the base branch is the line between "fix now" and "follow-up".

**A security-sensitive change is attacked before it's done.** On 2026-12-22 a background security review reported on the commit scan and its guards 7 times in one morning, 16 flags in all, and 8 of them were on the fix for the round before. Each fix had closed the form the review named and no other. When the last flag, `uv run --only-group dev --with <pkg>`, was fixed by listing every uv flag and running them as one table, the table also found `-qw <pkg>`, which no review had named. The rule didn't hold. On 2026-12-23 ten reviews of the Bash guard's folder tracking in a row, each of the fix for the round before, brought 38 findings. So every prompt now carries the rule's short form (`go/internal/hooks/replylength.go`).

**A finding is proved before it's reported.** All 34 `/code-review` runs measured before 0.14.2 had a prompt that asked for 5 to 10 findings and ran no verifiers. They reported 271 findings, and none came back empty. Twelve hit the cap of 10, so what was cut came back in a later review, and 23 reread the whole branch. A command that fails because of the bug separates a defect from a filled quota. The main session runs it, because the review's prompt forbids verifiers and none of the last six review forks opened `verify.md`.

**The last plan step** is held by the Stop hook until a review started after the last edit is running or has finished.

## Workflow

**Enforced by hooks.** The bash guard blocks a push to kit.yml `protected_branches`, and asks before a commit that neither the current prompt nor an answer to Claude's question in this turn asks for, an add of a package, `git reset --hard`, and `git clean`. The attribution guard blocks AI signatures and "Generated by" footers in commits, tags, and GitHub posts. The protected-branch line left the rule. The signature line left too and came back in 0.10.0: a commit request then got a proposed message first, which no commit hook sees, and the eval showed proposals carrying Claude Code's default co-author line. A commit request is now the go itself, and the message and diff summary follow the commit. The rest stay, since the guard doesn't cover every case the rule lists.

**One form for a commit, and for a test repo's.** On 2026-12-24 the author asked why each commit's command looked different, and why commits kept asking. The asks came from test repos, whose commits pass unasked only in the form the guard can follow, and only subagents were told that form. A request that needs a throwaway repo ran five times without the lines, and every run made a guard ask. With the lines in `workflow.md` alone, no run opened that file. With them in SKILL.md too, and the test repo's command written out, 5 of 5 runs used it and no commit asked.

**One form for a push, named in the question.** On 2026-12-26 the author approved two pushes and got the guard's prompt for both. The guard never read the answers. It now does, for one plain form, and a question that asks only "Commit this?" doesn't cover the push that follows it.

**Mutating commands in their own call.** A failure earlier in a chain can mask whether the mutation ran. Each segment of a chain is still checked by the guard.

**Plans change on the engineer's word.** Plan mode is for discussion. A plan edited on every passing idea drifts from what was agreed, and the plan-changes hook holds a changed plan until its changes are posted in chat and answered. A change list printed at the submit came with the dialog already open, so the engineer had to approve or reject before reading it. An edit outside plan mode has no dialog, so the rule asks for the same post on every edit. An answer to a question about the plan is the engineer's word too: left out of the plan file, it makes the plan stale, and the step-pause review sheet flags each file the plan doesn't name (`lookReasons` in `go/internal/hooks/reviewsheet.go`).

**A step states its proof.** In Anthropic's [harness post](https://www.anthropic.com/research/harness-design-long-running-apps), the generator and evaluator agreed on what "done" looked like for each chunk of work before any code was written. A `## Steps` checklist said what to build and not how anyone would know it's right, so plan-critic now judges the proof with the rest of the plan. A step is ready only once its proof passed. In three sessions of the 2026-11-26 retro, a step was called ready or ticked while its proof still ran, failed, or never ran. One was ticked in the same command as the commit the user asked for.

**Claude starts procedure skills itself.** They exist to make the work faster, and until 2026-11-26 each could start only from a typed command, so Claude worked an audit or review by hand from its file, or asked the user to type it. A skill that posts, merges, or files still stops for the user's yes.

**Procedure skills assume nothing and do their own prerequisites.** A skill that names one stack, host, or vendor fails silently everywhere else, so it detects them and takes specifics from the pattern skills. A skill that answers "run `/code-visual` first" sends the user off to type a second command for output it could build itself (`/code-tour` did, before 0.12.0). The exception is input the user has to vet, such as a draft to post.

**Questions are batched.** A question in the middle of a step interrupts work the engineer thought was running. Batching at plan time and at pauses, with a recommended option, turns each answer into a quick decision that's recorded and never asked again.

**The reason comes from the engineer.** A reason the model invents reads plausible and may be wrong, and it ends up in commit messages and PR descriptions under the engineer's name.

**Ask or proceed.** A question answered with an edit surprises the user. A request with two readings acted on with a guess wastes the edit half the time. A vague goal counts as ambiguous even with an obvious bug in the code, because the bug is one of the options, not the answer.

**What was held back comes first.** A reply that opens with what was done reads as all of it done. During the 0.14.0 work a commit request was half done, with the proof runs unfinished, and the reply didn't say why.

**Review findings are claims.** A reviewer can be wrong, and an applied wrong finding is a regression with a reviewer's name on it.

**A review or runtime pass stops at its report.** Fixes applied before the report exists leave the engineer judging findings that are already in the tree, and the report then describes code that changed under it. On 2026-11-20 a step's six findings were fixed before their report and before the engineer chose any.

## Subagents

**Spawning costs.** Each agent has its own request budget, and its report is a handoff that loses detail. Doing the work directly is cheaper unless the task needs isolation or parallelism.

**The model fits the task.** An agent with no `model:` inherits the session's, so every kit agent's file sets its own. An agent can't pick a model for itself. The session that starts it can, and [the call's model beats the file's](https://code.claude.com/docs/en/sub-agents), so a harder task names a stronger one there. In the 0.10.0 skill rewrite, template work ran on Opus at over 100k tokens per agent. Diff review went to Opus too, as "judgment": four `/simplify` cleanup reviewers ran on it at about 80k tokens each, and Claude Code's usage panel named general-purpose subagents as the top cost. A diff review checks code against a brief, which Sonnet does; a plan or design critique weighs choices nobody has made yet, which is where Opus earns its price.

**A skill's independent parts run at once.** Each angle or item gets its own agent, the way `/simplify` runs its four angles, instead of one agent going through them in turn. A target of one or two short files runs unsplit: on a 45-line file on 2026-12-07, eight `/code-deep-review` agents spent 450,523 subagent tokens against 82,986 for the Design agent alone, with the other passes in the main session, while on a four-file package the unsplit passes missed most of the test-coverage gaps the split ones found. One rule decides the split at run time, so no skill keeps a table of its parts. Section 4 of `skills/kit-rules/reference/subagents.md` names a model, an effort, and the usual agent per kind of task, because the costs above came from agents inheriting the session's. The Design pass of `/code-deep-review` is the exception to Sonnet on a diff: it runs on Opus for every target, by the author's choice on 2026-11-25. The number that may run at once is read from the environment, not assumed. A machine set to 6 refused every brief past the sixth and Claude resent each one, in three sessions of the 2026-11-26 retro.

**An agent's report describes intent.** It says what the agent meant to do, not necessarily what it did, so edits get a diff and findings get a spot check before anything rests on them. Two agents disagreeing means neither is correct until traced.

## Tooling

**CLI first.** One deterministic CLI call uses fewer tokens than reading files and reasoning, and its answer doesn't drift.

**A missing tool skips a step, not the task.** Most of the kit's tools aren't preinstalled ([dependencies](dependencies.md)). A skill that stopped on the first one missing gave the user nothing, so the step goes, the report names it, and the rest still runs.

**A rule is tried against no rule.** Superpowers ran each wording five times beside runs with none. One "don't restate the brief" rule did worse than no rule. Agents retyped 4.4 values with that rule, 3.6 with nothing, and 3.0 with a plain list of what to write ([study](https://github.com/obra/superpowers/blob/main/docs/superpowers/specs/2026-06-10-positive-instruction-redesign-design.md)). On 2026-12-24 the author chose the same trial for a kit rule or a procedure skill. It isn't the release eval that 0.11 dropped, since it tests one change and saves every reply.

**References are outside the read budget.** A skill's SKILL.md is a table of pointers, and the rules live in the references it links. A model that applies the budget rules to them reads the table, skips the rules, and follows the skill in name only.

**Bare `kit`.** Permission allows are written against the bare command, so a pathful or wrapped call misses them and prompts.

**Never the project root.** A stray file pollutes `git status`, risks being committed, and lands in every clone. The bash guard asks before a write into the current directory, and the download guard keeps `curl` and `wget` output out of the project tree. Throwaway files go to the session's scratchpad, so scratch holds only the reports and drafts a person reads.

## Slop

**Where tells come from.** A model drifts toward the statistical average, and preference tuning pushes it toward prose nobody objects to. The specific, rare fact gets swapped for a generic claim that sounds important, so the text is less specific and more inflated at once. That one pattern sits under most tells, which is why slop-patterns says to hunt it and not the words.

**Why single words don't block.** Each model generation has its own overused words. A word that marks 2024 output is ordinary by 2026, and people pick up model vocabulary too. So the lexicon counts era words only as a cluster (tier 3, density only). Structural patterns, such as the empty "-ing" clause, the importance claim, and the copula swap, last across generations, so they're tier 2 and block.

**A new phrase is tried on human text.** On 2026-12-25 the lexicon gained ten blocking rules, and five got wider (8b7f53bf). Each ran over 2,687,174 words of Git, Go, and Python docs and comments from 2021. The bar was 1 hit in 100,000 words. The most frequent rule, `not-only`, hit 0.45 times.

**Waste words count only together.** People write "in order to" and "basically" too, so one is no tell. The check needs 3 of them, at 1 in 100 words. It flags 13 of 2,289 human documents from 2021 (8b7f53bf).

**The blocking list sat in SKILL.md.** In the 30 days to 2026-12-02, slop-patterns loaded 458 times and was injected into 669 subagents, while its reference files were read 46 times, and the slop guard blocked 163 writes, 108 of them from subagents. The SKILL.md then named no tell, so the tier 1 and 2 rules moved into it, 40 rows of equal weight.

**Only the habits Claude breaks sit there now.** The guard log from 2026-11-22 to 2026-12-25 holds 1,471 hits on a named rule. A joining colon, AI vocabulary, and bold inside a sentence make up 93% of them, and the last two weren't in the list. 28 of the 40 rows never came up. The rows since cut came up once before the list existed, and 16 times after it, so the list wasn't what kept them rare. A block's message carries the fix, and `go/e2e/kit_repo_test.go` checks that every blocking rule has one.
