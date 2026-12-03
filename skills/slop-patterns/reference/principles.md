# Principles

## Tells and slop

A tell is evidence a model wrote the text. Slop is a verdict on the text, that the reader paid more attention than it returned. A text can carry tells and still be useful, or be free of tells and still be empty.

When people label text as slop, the strongest predictors of the label are whether it's relevant to the reader's purpose, how dense it is, and its tone. Vocabulary is a small part of tone, and a model given only word features predicted the label worse than one given only syntax.

Working definition here: slop is effort moved from the writer to the reader.

Most tells are one pattern, a specific fact swapped for a generic claim that sounds important. Hunt that, not the words.

## Tiers

| Tier | What                                                                     |
| ---- | ------------------------------------------------------------------------ |
| 1    | Unambiguous: chat filler in a file, leaked citation markup, placeholders |
| 2    | Structural constructions                                                 |
| 3    | Era vocabulary and soft markers, counted per 100 prose words             |

<!-- chat: skip -->

Which tiers block, and the density threshold, are `kit.d/slop.yml` `slop:`.

<!-- chat: end -->

<!-- chat: only
In claude.ai chat, which tiers count and the density threshold are in `reference/lexicon.md` in the unslop skill.
-->
