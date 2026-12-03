---
name: slop-patterns
description: How to rewrite text a slop guard flagged, and how to keep AI tells and empty filler out of prose, commit messages, PR text, code comments, docs, chat replies, and UI. Load when a guard flags AI tells, or before drafting a commit message, PR text, a README, docs, or a landing page.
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

## Rewriting a sentence

1. Read the whole sentence, not the matched words.
2. Find the fact it points at.
3. Found one: write the sentence around that fact.
4. Found none: the sentence was filler. Cut it.
5. Never swap the flagged word for a synonym, which keeps the tell and only dodges the regexp.

Then reread the paragraph. Cutting one sentence often shows the one beside it was propping it up. Worked examples: [reference/rewrite.md](reference/rewrite.md).

## What blocks

<!-- chat: skip -->

These are the tier 1 and 2 rules in `kit.d/slop.yml` `slop:`, which block a write, a commit, and a subagent report. The lexicon owns each match and wins where this table differs.

<!-- chat: end -->

<!-- chat: only
In claude.ai chat, no guard runs. The word lists and tiers are in `reference/lexicon.md` in the unslop skill.
-->

| Rule                  | Blocks                                                               | Write instead                                   |
| --------------------- | -------------------------------------------------------------------- | ----------------------------------------------- |
| `stock-opener`        | `Certainly!`, `Great question`                                       | The answer as the first line                    |
| `offer-more`          | `Let me know if you`, `Happy to help`, `Would you like me to`        | End at the last sentence that informs           |
| `hope-helps`          | `I hope this helps`                                                  | Cut it                                          |
| `absolutely-right`    | `You're absolutely right`                                            | What changes because they're right              |
| `in-conclusion`       | A line opening `In conclusion`, `In summary`, `Overall,`             | Cut the recap                                   |
| `as-an-ai`            | `As an AI model`                                                     | Cut it                                          |
| `commit-opener`       | A commit line opening `This commit`, `Here is`, `Let me`             | What changed                                    |
| `citation-leak`       | `oaicite`, `turn0search0` markup                                     | Remove it                                       |
| `ai-utm`              | `utm_source=chatgpt.com` in a link                                   | Strip the parameter                             |
| `placeholder`         | `[Your Name]`, `2026-XX-XX`, `INSERT_VALUE`                          | The real value, or cut                          |
| `copula`              | `serves as a`, `stands as the`, `functions as an`                    | `is`                                            |
| `boasts`              | `boasts`                                                             | `has`                                           |
| `not-only`            | `not only ... but also`                                              | Both facts plainly, or the one that matters     |
| `not-x-but-y`         | `it's not X, it's Y`                                                 | What it is                                      |
| `ing-tail`            | `, ensuring ...`, `, highlighting ...`, `, reflecting ...`           | The consequence as its own sentence, or nothing |
| `significance`        | `plays a key role`, `a testament to`, `evolving landscape`           | The concrete effect, or cut                     |
| `navigating`          | `navigating the complexities`                                        | The actual problem and what handles it          |
| `vague-connection`    | `was associated with`                                                | The relation: wrote, owns, calls, broke         |
| `despite-challenges`  | `despite its ... challenges`                                         | The specific problem                            |
| `worth-noting`        | `it's worth noting`, `it's important to note`                        | The point                                       |
| `corrective-framing`  | `should not be confused with`, `does not by itself establish`        | The claim, stated directly                      |
| `joining-colon`       | Three lowercase words, a colon, then a clause that ends the sentence | Two sentences, or a comma                       |
| `generic-reason`      | `improve readability`, `for maintainability`                         | What changed and why it matters                 |
| `addressed-feedback`  | `addressed review feedback`                                          | What the feedback changed                       |
| `streamlined`         | `streamlined`                                                        | What was removed or merged                      |
| `ui-placeholder`      | `lorem ipsum`, `Feature one`                                         | The real content                                |
| `ui-emoji-label`      | An emoji inside a heading, button, link, or list item                | The words alone                                 |
| `ui-default-gradient` | `from-purple-500 ... to-blue-500`                                    | The project's token colors, or no gradient      |
| `ui-gradient-text`    | `bg-clip-text` with `text-transparent`                               | Solid text in a token color                     |
| `ui-marketing`        | `supercharge`, `world-class`, `the future of`, `Oops!`               | What it does, or what went wrong and the fix    |

The joining colon is fine in code, paths, key-value pairs, times, ratios, and a list's introduction.

## More

Loading this skill isn't enough for these. Before the step a row names, read its file.

| Before                                               | Read                                                                 |
| ---------------------------------------------------- | -------------------------------------------------------------------- |
| Rewriting prose a scan or guard flagged              | [reference/content-and-grammar.md](reference/content-and-grammar.md) |
| Writing a commit message, PR text, or a review reply | [reference/commits-and-prs.md](reference/commits-and-prs.md)         |
| Writing a code comment or docstring                  | [reference/code-comments.md](reference/code-comments.md)             |
| Writing a README or docs page                        | [reference/docs-and-readme.md](reference/docs-and-readme.md)         |
| Writing a chat reply or a subagent report            | [reference/chat.md](reference/chat.md)                               |
| Writing UI, its CSS, or copy in it                   | [reference/design.md](reference/design.md)                           |
| Acting on a hit that looks wrong                     | [reference/false-positives.md](reference/false-positives.md)         |
| Undoing a rewrite because it reads stiff             | [reference/human-signals.md](reference/human-signals.md)             |
| Judging slop no rule catches, or a tier              | [reference/principles.md](reference/principles.md)                   |

Length and shape belong to `skills/kit-rules/reference/output.md`; comment rules to `skills/kit-rules/reference/change.md` section 5.
