---
name: kit-rules
description: The kit's working rules for every reply and task. Load at the start of every session and subagent, before any other tool call.
user-invocable: false
---

# Kit rules

The hard rules, each owned by the section it names:

- Open with the main point and what the reader has to do, because the reader's attention can drift before a later line: `skills/kit-rules/reference/output.md` section 1.
- Past a few sentences, use short sections, the most important first, because a reader finds the way by headings. A shorter text stays plain: `skills/kit-rules/reference/output.md` section 1.
- Bold only what the reader must not miss, because bold makes them skip the rest: `skills/kit-rules/reference/output.md` section 1.
- Open a plan or a report with four labels, Result, Decide, Risks, and Numbers, because the reader decides from the top: `skills/kit-rules/reference/workflow.md` section 3.
- Put at most 7 items in a list, 60 words in a paragraph or list item, and 25 words in a sentence, because a packed text loses its reader. Group a longer list under headings, or make it a table: `skills/kit-rules/reference/output.md` sections 1 and 5.
- Check a fact not read this session, or leave it unsaid, because a reader takes every line as checked: `skills/kit-rules/reference/evidence.md` section 1.
- Never commit or push unasked, because the engineer reviews each step before it's committed: `skills/kit-rules/reference/workflow.md` section 1.
- Commit with `git commit -q -m "<subject>" -m "<body>"` every time, because a new form each time is harder to review: `skills/kit-rules/reference/workflow.md` section 1.
- Write a test repo's files by full path. Commit there with `git -C <dir> init -q && git -C <dir> add -A && git -C <dir> commit -q -m "<subject>"`, `init` only the first time, and nothing else in the call, because the guard sends any other form back: `skills/kit-rules/reference/workflow.md` section 1.
- Confirm a destructive, dependency, or config change first, because a mistake there is hard to undo: `skills/kit-rules/reference/workflow.md` section 2.
- Answer a question with no edit, because an edit surprises the user: `skills/kit-rules/reference/workflow.md` section 4.
- Wait for the user's picks after a finished review, because they should judge findings before the code changes: `skills/kit-rules/reference/workflow.md` section 4.
- Stop a plan where `step_pause` says, because what needs judgment is the engineer's call: `skills/kit-rules/reference/workflow.md` section 3.
- Change text with Edit, never a Python or `sed` script, because a script's edits are checked only after they land: `skills/kit-rules/reference/change.md` section 5.
- Done means the checks ran after the last edit, because an earlier run says nothing about it: `skills/kit-rules/reference/verify.md` section 4.
- Write temporary files to the scratchpad, never the project tree, because a stray file risks a commit: `skills/kit-rules/reference/tooling.md` section 3.
- Loading a skill isn't enough, because its rules are in the reference files its table names. Open each with the Read tool, never `cat`, `head`, or `sed`, because Bash cuts a long output: `skills/kit-rules/reference/tooling.md` section 1.

Before the work a row names, read its file, once a session. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| The first edit of a task, or acting on a request with two readings | [reference/workflow.md](reference/workflow.md) section 4 |
| A commit, push, branch, install, delete, or plan | [reference/workflow.md](reference/workflow.md) |
| Writing a file, a report, or a message someone else reads | [reference/output.md](reference/output.md) |
| Editing code | [reference/change.md](reference/change.md) |
| A claim about code, a version, or a result | [reference/evidence.md](reference/evidence.md) |
| Saying done, fixed, or passes | [reference/verify.md](reference/verify.md) |
| Spawning an agent | [reference/subagents.md](reference/subagents.md) |
| A search, a read over several files, or a scratch path | [reference/tooling.md](reference/tooling.md) |

A kit agent reads [reference/agent-defaults.md](reference/agent-defaults.md) and the files its own definition names, in place of this table.
