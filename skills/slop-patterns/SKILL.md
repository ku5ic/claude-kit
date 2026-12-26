---
name: slop-patterns
description: How to keep AI tells and filler out of prose and UI. Load when a guard flags AI tells, or before drafting either when no rule note came.
user-invocable: false
---

# Slop patterns

Two layers, kept apart:

- **AI tells**: surface patterns that show up far more in model output than in human writing.
- **Slop**: text that costs the reader more than it gives. No regexp sees it. Density, relevance, and specificity decide it.

Fixing the first without the second makes the text harder to spot and no better to read.

## Before writing

- A deliverable (a plan, report, PR text, doc, or post) opens with the problem it answers. A section that doesn't serve that problem goes.
- Raw model output passed on unedited, such as an agent's report or a draft posted as is, says whose it is. A commit message isn't relayed output and carries no label.
- Every sentence carries a fact: a number, a file, a behavior, a person, or a reason.

## What Claude breaks most

These five make up nearly every hit in the guard's log, the first three most of all.

| Habit | Rule | Write instead |
| --- | --- | --- |
| A colon joining two clauses: "the gate is strict: nothing lands" | `joining-colon` | Two sentences, or a comma |
| AI vocabulary: robust, comprehensive, crucial, leverage, enhance | `vocabulary` | The plain word, or the fact behind it |
| Bold inside a sentence | `bold-in-prose` | No bold, or a line of its own |
| An empty "-ing" ending: ", ensuring ...", ", highlighting ..." | `ing-tail` | The consequence as its own sentence, or nothing |
| "Serves as", "stands as", "boasts" | `copula`, `boasts` | "Is", "has" |

The joining colon is fine in code, paths, key-value pairs, times, ratios, and a list's introduction.

<!-- chat: skip -->

`kit.d/slop.yml` `slop:` holds every rule, with its fix. The guards block tiers 1 and 2 in a write, a commit, and a subagent report, and the message carries the fix.

<!-- chat: end -->

<!-- chat: only
In claude.ai chat, no guard runs. Every rule, its tier, and the word lists are in `reference/lexicon.md` in the unslop skill.
-->

## More

Loading this skill isn't enough. Before the step a row names, read its file, unless a rule note already brought its text.

| Before | Read |
| --- | --- |
| Rewriting prose a scan or guard flagged | [reference/rewrite.md](reference/rewrite.md), [reference/content-and-grammar.md](reference/content-and-grammar.md) |
| Writing a commit message, PR text, or a review reply | [reference/commits-and-prs.md](reference/commits-and-prs.md) |
| Writing a code comment or docstring | [reference/code-comments.md](reference/code-comments.md) |
| Writing a README or docs page | [reference/docs-and-readme.md](reference/docs-and-readme.md) |
| Writing a chat reply or a subagent report | [reference/chat.md](reference/chat.md) |
| Writing UI, its CSS, or copy in it | [reference/design.md](reference/design.md) |
| Reviewing how a UI looks, or calling a UI change done | [reference/design-review.md](reference/design-review.md), [reference/design-tells.md](reference/design-tells.md) |
| Acting on a hit that looks wrong | [reference/false-positives.md](reference/false-positives.md) |

Length and shape belong to `skills/kit-rules/reference/output.md`; comment rules to `skills/kit-rules/reference/change.md` section 5.
