# Rewriting a hit

The method is in the skill's SKILL.md, Rewriting a sentence.

## Worked examples

| Flagged                                                            | Fact behind it              | Rewrite                                                               |
| ------------------------------------------------------------------ | --------------------------- | --------------------------------------------------------------------- |
| "The loader serves as the entry point for config."                 | It is the entry point       | "The loader is where config enters."                                  |
| "Gates rerun on each edit, ensuring consistent results."           | What reruns, and the effect | "Gates rerun on each edit, so a stale pass can't hide a new failure." |
| "Caching plays a crucial role in the gate's performance."          | How much it saves           | "Caching cuts a warm gate run from 40s to 6s."                        |
| "Refactored the parser to improve readability."                    | What changed                | "Split the parser's 300-line switch into one function per node type." |
| "Moved the check to bashguard while preserving existing behavior." | Nothing: the tests say that | "Moved the check to bashguard."                                       |
| "I hope this helps! Let me know if you need anything else."        | None                        | (cut)                                                                 |
| "The gate is strict: nothing lands unchecked."                     | The consequence             | "The gate is strict. Nothing lands unchecked."                        |

## When the hit is wrong

A quoted example, a term of art, or a deliberate quotation: [false-positives.md](false-positives.md). Don't rewrite correct text to satisfy a regexp.
