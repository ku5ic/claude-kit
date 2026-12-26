---
name: unslop
description: Find and rewrite AI tells, filler, and hard-to-read parts in a file, a diff, or pasted text, then show what changed. Use when the user asks to unslop, shorten, clean up, or de-AI a piece of text.
argument-hint: <file...|diff|-> [in place]
allowed-tools:
  - Bash(kit slop *)
  - Bash(kit compress *)
  - Bash(kit scratch-dir *)
  - Bash(git diff *)
---

## Procedure

1. Load `slop-patterns`. It says how to rewrite; this skill only says what to run on.

<!-- chat: skip -->

2. Resolve the target from the arguments:
   - Files: each path.
   - `diff`: the files `git diff --name-only` lists, else those `git diff --cached --name-only` lists, with `--cached` on every `git diff -U0` below too. With neither, say there is no diff and stop. `kit slop` scans whole files, so keep only the hits on lines `git diff -U0 <file>` adds, and rewrite nothing else.
   - `-` or no argument: ask for the text, then treat it as one file.
3. Scan: `kit slop <files>`. For pasted text, `kit slop --surface <file|commit|pr|report|chat|ui> -` with the text on stdin, `ui` for UI code; ask which surface when it isn't obvious.
   - For Markdown or plain text, also run `kit compress <file>` on each file, with `--top` for a plan or a report, and `-` for pasted text. It names each packed sentence, long block, long list, and stretch with no heading. For `diff`, keep only what it finds on added lines.
   - With `in place` in the arguments, first copy each file to the scratchpad with `cp`, because step 7 compares the rewrite with the original.

<!-- chat: end -->

<!-- chat: only
In claude.ai chat, the target is the text in the user's message. If there's none, ask for it. Run the scan before judging anything yourself: save the text to a file, then from this skill's folder run `sh scripts/scan.sh <file|commit|pr|report|chat|ui> < <that file>`, with `ui` for UI code, asking which surface when it isn't obvious. Exit 0 means nothing blocks and 1 means hits; both print what they found.

In claude.ai chat, any other exit, or no way to run it, means the scan didn't happen. Your next action is then to read `reference/lexicon.md` in this skill's folder. Take every hit and tier from that file, never from memory, and say in the reply that these are a hand read.
-->

4. Rewrite every tier 1 and 2 hit, and every passage the scan reports as dense, per `slop-patterns` `reference/rewrite.md`. Then read the whole text once for what no regexp sees. Look for sentences that carry nothing, sections that restate others (`slop-patterns` `reference/principles.md`), and every row marked "none, judgment" in `slop-patterns` `reference/content-and-grammar.md`. For UI files, also walk `slop-patterns` `reference/design.md` section 12.
   - Shorten each hard-to-read part to the limits in `skills/kit-rules/reference/output.md` sections 1 and 5. Split a sentence or a list, and cut the words that carry nothing.
   - Keep every fact, meaning each number, path, `file:line`, link, and code span, because the reader can't recover one that's gone. A fact goes only when it's wrong, or when step 5 can't check it.
5. Check the facts. List each factual claim the text makes about code, versions, commands, or another system. Verify each with a tool that reaches the source, or cut it, per `skills/kit-rules/reference/evidence.md` section 1. A rewrite that reads well but states something unchecked is still slop.

<!-- chat: skip -->

6. Write the result:
   - Default: a copy at the path `kit scratch-dir unslop <slug>` prints, one per file.
   - With `in place` in the arguments, edit the file itself.
7. Re-scan the result with `kit slop`, for pasted text with the surface step 3 used: `kit slop --surface <surface> - < <copy>`. A hit left on purpose gets a line in the reply saying why.
   - Run `kit compress` again as step 3 did, and rewrite what it still finds until it says `easy to read`.
   - Run `kit compress <original> <result>`, which lists each fact the result lost. Put each one back, unless step 4 let it go.
   - For each `note:` line it prints, read that word's sentences in both texts, because a lost "not" or "only" changes what a sentence says.

## Output

Per `skills/kit-rules/reference/output.md` section 3, these and nothing else:

- The path of each result, and `git diff --no-index <original> <result>`.
- Hits per tier and packed sentences, before and after.
- A line for each hit left on purpose, saying why.
- A line for each fact left out, saying why, or `No fact left out.`

Arguments: `$ARGUMENTS`

<!-- chat: end -->

<!-- chat: only
In claude.ai chat, scan the result the same way, then compare it with the original by eye, fact by fact. Reply with the rewritten text, the hits before and after per tier, a line for any hit left on purpose, and a line for each fact left out, both saying why. Nothing else.
-->
