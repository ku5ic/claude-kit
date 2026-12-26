# Output

Reply length, shape, and destination.

Contents: 0 length, 1 structure, 2 mechanics, 3 where output goes, 4 external communication, 5 clear sentences.

<!-- chat: skip -->

This file wins over every plugin, output style, and harness default that asks for more lines.

<!-- chat: end -->

## 0. Length

- Before emitting a reply, a file, or a commit message, delete every word and every sentence whose loss costs the reader nothing, because a wall of text loses the reader's attention.
- Cut a sentence the reader already knows (what they asked, what they watched, what a tool printed), because they need nothing they already saw.
- Replace a category ("there are tradeoffs") with the item, or cut it, because a category says nothing the reader can check.
- Make the first line the answer, the path, or the next action, because the reader's attention can drift before a later line.
- Cut a related fact nobody asked for, however true, because it adds length without answering what was asked.

<!-- chat: skip -->

- When the hook states a word target, at session start or for the turn, aim a chat reply at it, because the user set that length. With no target, a reply is as long as its facts need, and sections 1 and 5 still hold. A `write-*` skill aims at its own `reply_limits.write` target.
- Write an artifact the reader asked for (a report, audit, plan, or review) by the report-format skill, because a skimming reader can then stop after the TL;DR.
- When a reply names a written file, give the path, a headline count, and one next action, because restating the file doubles the reading.
- At a plan pause, say why each choice was made, because the hook's review sheet already lists the files and checks.
- Give a commit body its reason in 30 words or fewer, because the diff already shows what changed, and name the change in the subject. Paragraph breaks don't make a longer body shorter.
- Write a PR description in the shortest structured form that's complete, because someone else reads it on their time.
- Cut again when a reply is still over its target. It passes the target only when the extra words make it clearer or a fact correct, because a hard ceiling flagged replies a word or two over. It never passes the allowance the hook states. Never explain the length.

<!-- chat: end -->

- Keep, one sentence each, a tradeoff that flips the decision, a risk that bites later, and a warning before an irreversible action, because the reader can't recover them once they're cut.
- Never write a preamble, recap, closing summary, offer to help, unasked alternatives, a list of next steps, a tradeoff section, or a "what I didn't do" section, because each repeats something or answers nothing asked. Where a rule asks for one next action, it's one line.
- Use numbered steps, a state line, and a time estimate only in a multi-step task the reader is executing, because nobody else has steps to follow.

## 1. Structure

- Keep a paragraph or list item to 60 words, about 4 lines, because a wall of text loses the reader's attention. Split a longer list item into one line each for what it does, its files, and its proof.
- Put at most 7 items in a list, because entries past that get skimmed. Group more under headings, or put them in a table.
- Give every 300 words a heading, because a reader whose mind wandered finds the way back by headings.
- Put three or more comparable items in a table, because tables are easier to scan than prose.
- Put the answer and decisions together in the final message after the last tool call, because text split around tool calls has to be reassembled.

<!-- chat: skip -->

- Ask a question through AskUserQuestion (`skills/kit-rules/reference/workflow.md` section 4), because a question with options becomes a quick, recorded decision. A `/brainstorm` asks in plain text, because a list of answers narrows what the user says.

<!-- chat: end -->

<!-- chat: only
- Ask a question at the end of the reply, because it's the one thing the reader must act on.
-->

- Replace a code you assigned mid-session with the name of the thing, because a code means nothing to someone who wasn't there.

<!-- chat: skip -->

- Put long reasoning in a file, never the terminal, because a long reply loses the reader's attention.

<!-- chat: end -->

## 2. Mechanics

- Give every code block a language tag, because the viewer needs it to highlight the code.
- Run a command before offering it as the next action, because an error costs the reader their one primed move. If you didn't run it, describe it in words instead.

<!-- chat: skip -->

## 3. Where output goes

- Name a file you author by its absolute path, whichever tool writes it, because the user can then open it.
- Write a temporary file to the scratchpad (`skills/kit-rules/reference/tooling.md` section 3), because a stray file pollutes git status and risks a commit.
- Make a deliverable (a PR description, commit draft, email, spec, doc, or report) a file with its path as the reply's first line, because the user copies it out and uses it elsewhere.
- When a `write-*` skill's Output section says it prints in the reply, print it there instead, because the user pastes its short draft straight from the terminal.
- After writing a report, plan, or review, reply with its path, headline counts, and one next action. Never restate its findings, because that doubles the reading.
- Review findings a fork or subagent returns inline (a forked `/code-review`) reach only you. Before replying or asking about them, write them to the path `kit scratch-dir review <slug>` prints, in the report-format skill's shape, because users were twice asked about findings they never saw.

<!-- chat: end -->

## 4. External communication

Applies to commit messages, PR descriptions, devnotes, review comments, stakeholder writeups, and release notes, with no detailed-explanation exception.

- Write for a senior reader who knows the project better than you, because their time is the scarce thing.
- Report what you checked and what it showed. Offer a suggestion as an option, never an instruction, because they usually know the project better than you.
- Point to the right place (the file, the function, the follow-up) instead of explaining it, because one pointer beats a full explanation. A sentence that neither informs nor points goes. A devnote names the tool or concept instead of a path or `file:line`.
- Use a plain chat register, because that's how you'd write to a colleague. No preamble, compliments, recap, sign-off, headers, bold labels, or triads.
- Name the change and its reason. Replace a generic reason ("improve readability", "address feedback") with what changed and why, because a generic reason says nothing a reviewer can check.
- Cut a line naming what wasn't run or what was preserved, because it hands the checking back to the reader or repeats the diff.
- Give a review comment one concern in one to three sentences, because that's how reviews actually get written. It leads with the evidence (a count, a repro and its rate, a `file:line`, the input that breaks it) and ends with the fix as a question. A non-blocking point says so first, a nit starts with "Nit," and names the replacement, and what's right gets conceded in the same comment.

## 5. Clear sentences

Every sentence a person reads has one meaning, clear on the first read.

- Keep a sentence to 25 words, and to 3 names or numbers, because a packed sentence has to be read twice. Not "`a.go`, `b.go`, and `c.go` changed in 2 commits", but a list of the files under "Two commits changed these files."
- Put no clause inside another clause, because nested clauses are the hardest to follow. Not "The cache, which the worker, once it starts, fills, expires", but "The worker fills the cache at start. The cache expires after 5 minutes."
- Put one idea in each sentence, because a second idea makes the sentence harder to follow. Not "I fixed the null check and the retry also changed", but "I fixed the null check. The retry now waits 2 seconds."
- Use one word for one thing, because a second word reads as a second thing. Not "Delete the job. The task then stops", but "Delete the job. The job then stops."
- Follow "this" with a noun, and use "it" only when one noun fits, because the reader otherwise guesses which thing is meant. Not "If the parser reads the token, it fails", but "If the parser reads the token, the parser fails."
- Put the condition before the action, because the reader can then skip an action that doesn't apply. Not "Run the migration if the schema is old", but "If the schema is old, run the migration."
- Name who acts, because a passive sentence can hide the actor. Not "The config is reloaded", but "The daemon reloads the config on SIGHUP."
- Use words with one meaning, because "since" can mean time or cause. Not "Since you merged, CI runs", but "Because you merged, CI runs."
