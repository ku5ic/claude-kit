# Rewriting a hit

1. Read the whole sentence, not the matched words, and find the fact it points at.
2. Found one: write the sentence around that fact. Found none: cut the sentence.
3. Never swap the flagged word for a synonym, which keeps the tell.
4. Reread the paragraph. Cutting one sentence often shows the one beside it was propping it up.

## Worked examples

| Flagged | Fact behind it | Rewrite |
| --- | --- | --- |
| "The loader serves as the entry point for config." | It is the entry point | "The loader is where config enters." |
| "Gates rerun on each edit, ensuring consistent results." | What reruns, and the effect | "Gates rerun on each edit, so a stale pass can't hide a new failure." |
| "Caching plays a crucial role in the gate's performance." | How much it saves | "Caching cuts a warm gate run from 40s to 6s." |
| "Refactored the parser to improve readability." | What changed | "Split the parser's 300-line switch into one function per node type." |
| "Moved the check to bashguard while preserving existing behavior." | Nothing: the tests say that | "Moved the check to bashguard." |
| "I hope this helps! Let me know if you need anything else." | None | (cut) |
| "The gate is strict: nothing lands unchecked." | The consequence | "The gate is strict. Nothing lands unchecked." |

## Don't overcorrect

- Plain verbs read human: wrote, used, moved, tried. So do "is", "has", and an ordinary "very" or "perhaps".
- Good grammar, a formal tone, or a lone "additionally" says nothing about who wrote a text. Leave it.
- A quoted example, a term of art, or a deliberate quotation stays: [false-positives.md](false-positives.md).
