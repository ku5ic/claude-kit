# Writing code

## Adding behavior or fixing a bug

Test first, one behavior at a time. A pure refactor has no red step, since the existing tests guard it.

1. **Red.** Write the smallest test for the next behavior, before the code, and run it. It has to fail on its assertion. A failure from setup, an import, or a compile error proves nothing yet. For a bug, this test is the reproduction.
2. **Green.** Write the least code that makes it pass, and run that one test. No cleanup yet.
3. **Refactor.** Required, since first green is never done. Re-read what green added against `skills/kit-rules/reference/change.md` sections 4, 8, 9, and 10. Improve its shape with the tests unchanged. They run once, when the change is done. Say what the pass changed, or why nothing needed to.
4. Then the next behavior.

<!-- chat: skip -->

A change no test can reach gets the runtime pass instead (`skills/kit-rules/reference/verify.md` section 2). How to design the test itself is `test-patterns`.

<!-- chat: end -->

## Names and values

- A name says what, not how: "validate payment batch", never "process items".
- One term names one concept across the codebase, because a second word reads as a second thing.
- A literal beyond `0`, `1`, `-1`, `""`, or an obvious enum gets a named constant.
- Two stores of the same data kept in sync are one too many. Keep one source of truth.
