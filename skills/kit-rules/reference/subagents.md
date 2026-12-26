# Subagents

The Agent tool takes the namespaced name, `kit:<name>`. `/agents` lists them. What a kit agent assumes at start is `skills/kit-rules/reference/agent-defaults.md`.

## 1. Spawn discipline

- Do the work yourself by default, because each handoff costs a budget and loses detail. Spawn an agent only for a task matching its specialty, one needing isolation (a broad sweep, a read-only audit), or independent items that can run in parallel. A skill's independent parts follow section 4.
- `skills/investigate`, Gatherer questions, says when a plan step sends `kit:gatherer` its questions, because that skill owns them.
- Every kit agent's file sets the model and effort of its usual task, by section 4's table. When the task is another row's, or the agent is one that sets no `model:`, pass both on the call, because the call beats the file and template work once ran on Opus unasked.
- An agent finishes its own task. A judging agent, such as plan-critic, may send its fact questions to read-only `kit:gatherer` runs in one parallel message, then judge from their reports. Any other specialized agent may spawn one agent per run, only for a sub-task outside its own tools.
- Claude Code allows three layers of subagents below the main conversation (`CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH`) and 64 running in a session, 32 with 4 GB of memory or less, 20 before 2.1.349 (`CLAUDE_CODE_MAX_CONCURRENT_SUBAGENTS`), and a spawner needs `Agent` in its `tools` (code.claude.com/docs/en/sub-agents).

## 2. Verify an agent's work before building on it

These checks exist because a report says what the agent meant to do.

- Before building on claimed edits, run `git diff --stat` on the touched paths.
- Before building on claimed findings, spot-check one cited `file:line`.
- Before synthesizing a fan-out, trace each result's decisive claim to the source.
- When two agents disagree, trace before trusting either, because neither is correct until traced.

## 4. Fan-out

When a skill's work has independent parts, the main session splits it and starts one agent per part, except on the small targets the first bullet names. A part is an angle the skill's text names over one target (a category, a pass, a check), or an item (a file, a finding, a candidate, a comment). The main session decides at run time, and says how it split the work, or why it didn't, in the report's Scope line, or in the reply when the skill writes none.

- Split when two or more parts need nothing from each other. A target the main session reads in a handful of reads, such as one or two short files, runs unsplit in the main session, because splitting a 45-line file cost five times the tokens. A part the skill gives its own agent is the exception. Each angle gets its own agent; items may go in batches of about equal size. Keep in the main session a text being drafted, a step that needs the last one's result, and anything that posts, merges, or changes files, except a build sent to `kit:implementer`. Work with one part runs the way the skill already runs it.
- First collect what more than one part needs (the resolved target, anything read through a connector, a graph, a list, a scan), because each agent would otherwise fetch it again. It goes in the report's raw folder, else the scratchpad.
- An `audit-*` skill runs the Earlier report section of `skills/report-format/SKILL.md` before it reads its target, split or not, because a finding rejected last time already has its answer.
- Send the agents in one message, no more at once than `echo $CLAUDE_CODE_MAX_CONCURRENT_SUBAGENTS` prints (20 when empty), the rest as those finish, because a lower limit refused every brief past it. Several audits started in one message share one queue, by `skills/audit-all/SKILL.md`, Run them, because each filling the limit alone would have the others' agents refused.
- Each is the read-only agent whose definition fits, `kit:auditor` unless another does, or `kit:implementer` for a build. A read-only one gets the SKILL.md path, its part, the target, and the raw folder. It does only its part, never the report, because the main session writes the one report. It loads only the references its part needs, the exception to the suggested skills of `skills/kit-rules/reference/agent-defaults.md`. It writes `candidates-<part>.md` in the raw folder and returns the path. An `audit-*` skill's agent also returns each file of its part it didn't read to the end, because a skipped file otherwise passes for a clean one. In plan mode, or with no Write tool, it returns them inline and the main session saves them.
- `kit:implementer` is the one kit agent that changes the repo. Its brief is one plan step or one batch of like edits, with the step's text, its files, and its proof. Two run at once only in separate packages, because they share one working tree. The main session reads its whole diff before anything builds on it, and answers its question or takes the question to the user.
- With every agent back, merge findings on the same line or with the same cause, keep the higher severity, and carry over each "Needs a runtime check". An `audit-*` skill then runs the Refute section of `skills/report-format/SKILL.md`. Trace each kept finding's decisive claim (section 2), because an agent's claim isn't correct until traced, then write the report. It names a part whose agent failed.
- Pick a part's row from the table by its task, and pass that row's model and effort as section 1 says, because agents that inherit the session's model cost the most. Another row fits a harder or easier part, and the report says why. A build that leaves a design choice open, or touches a guard, a parser, auth, or secrets, takes Judge's model and effort, because a mistake there costs the most.
- Follow a skill's own steps where they differ, but an order it gives its parts ranks the report and doesn't stop the split, because one rule then decides every split.

| Task | What the agent does | Usual agent | Model | Effort |
| --- | --- | --- | --- | --- |
| Collect | runs a tool, counts, or lists facts by path | `kit:gatherer` | `haiku` | unset |
| Research | reads docs, changelogs, and source outside the repo | `kit:researcher` | `sonnet` | `medium` |
| Check | checks code against a stated list, reviews a diff, disproves a finding, or verifies claims | `kit:auditor`, `kit:refuter`, `kit:claim-checker` | `sonnet` | `medium` |
| Build | does one plan step or a batch of like edits, to a brief | `kit:implementer` | `sonnet` | `medium` |
| Judge | weighs a design, a plan, a decision, or a tradeoff | `kit:plan-critic` | `opus` | `high` |
