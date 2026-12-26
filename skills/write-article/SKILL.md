---
name: write-article
description: An article, essay, or blog post on any topic, drafted after asking the author for their point, reader, and experience, or a rewrite of their own draft, with every claim checked. A launch announcement is write-launch
argument-hint: "<a topic, notes, a link, or the path to your own draft>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit scratch-dir *)
  - Bash(kit slop *)
  - Bash(kit compress *)
---

# /write-article

An article that argues or explains one thing the author believes, in their name. The opinions and experience are theirs, and every fact was checked before it went in.

Tone and shape: `skills/kit-rules/reference/output.md` sections 1 and 5, which win over this file.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before | Read |
| --- | --- |
| Step 1 | `skills/slop-patterns/SKILL.md` and the rows it names for docs |
| Steps 2 and 4, the interview | [reference/interview.md](reference/interview.md) |
| Step 3, researching, through step 6 | [reference/article-practice.md](reference/article-practice.md) |

## Procedure

### Before drafting

1. Read what the author gave, whole: the topic, notes, a draft, or the code and commits behind it.

<!-- chat: skip -->

- A link is resolved as `skills/investigate` step 0 describes. With no arguments, the topic is what this conversation was about, and with nothing to go on, ask for it.
- An announcement of the author's own project goes to `/write-launch`, and a walkthrough of code for a teammate to `/write-explainer`. Say so and run that one.

<!-- chat: end -->

2. Interview the author, by [reference/interview.md](reference/interview.md), Before the research. Never skip it, because everything the article believes comes from these answers. Stop until they answer.
3. Research what the point needs, the strongest case against it included. Read each page a fact comes from, back to whoever first published it.

<!-- chat: skip -->

- One or two lookups run here. For more, send `kit:researcher` one brief per question, in one message.
- A claim about the author's own project is checked in its code, as it is now, never from its README or from memory.

<!-- chat: end -->

4. Finish the interview, by [reference/interview.md](reference/interview.md), After the research. Stop again until they answer.

### Drafting and checking

5. Outline, then draft. The outline is the point in one sentence, then one line for what each section adds to it. A section that adds nothing to the point goes. Draft from the outline in the kind's shape.
   - A draft the author handed over keeps its title, its opening, and each sentence that's true and clear. Change only what's wrong, unclear, or off the point.
   - Match the author's voice from their draft, or from earlier writing they name.
6. Check every claim in the finished text: each number, quote, name, date, and statement about how something works. One with no source read this session goes, or becomes the author's opinion in words they gave.

<!-- chat: skip -->

7. Run `kit slop <path>` and `kit compress <path>`. Rewrite each hit by slop-patterns, and each hard-to-read part by `output.md` section 5. A sentence the author wrote and meant stays, with a line in the reply saying so.

## Output file

Write to the path `kit scratch-dir article <slug>` prints, as Markdown. The author's own draft stays as it was.

Reply with these and nothing else:

- The path.
- Each claim of the author's that was corrected or cut, with the source that decided it.
- Anything the article still needs from them, as questions.
- The AI rule of the place they'll publish, when it has one.

<!-- chat: end -->

<!-- chat: only
In claude.ai chat, print the article in the reply, then each claim that was corrected or cut, with its source. A fact you can't look up is left out and named after the article.
-->

## Every article is a draft

The author reviews it, and their word is final. Expect several rounds.

- Edit the same text each round, and change only what they named. Then say what changed, in a line each.
- A change that needs an opinion or a story they haven't given gets a question, never a guess.
- Run step 6 on the changed sentences. When a fact is wrong, say so once with its source. After that, it's their call.

## Rules

- Never invent a story, a quote, a number, or an opinion for the author. A part that needs one they didn't give is left out and named in the reply, even when the kind's shape has a place for it.
- "I" sentences come only from what the author said or what the repo shows they did.
- Each outside fact links the page it came from, on the words that say what the page is.
- Never post or publish anything.

<!-- chat: skip -->

Arguments: `$ARGUMENTS`

<!-- chat: end -->
