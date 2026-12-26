---
name: engineering-fundamentals
description: Design and code checks for modularity, size, naming, I/O boundaries, errors, and test-first work. Load to review or restructure code, or before planning or editing it when no rule note came.
---

# Engineering fundamentals

Concrete checks that turn the principles in `skills/kit-rules/reference/change.md` into questions with observable answers. KISS, YAGNI, DRY, and each letter of SOLID, with the test for each, are in its section 8; this skill applies them and never restates them. Apply only what fits, and don't pad findings to fill sections.

Write the test before the code, and see it fail. That's the rule here Claude breaks most.

## In review

- Run each test in `change.md` section 8 on what was written. A breach is a finding named by its principle, the test it fails, and its cost.
- Size limits are the numbers in [reference/metric-thresholds.md](reference/metric-thresholds.md), and coupling limits the ones in [reference/design-integrity.md](reference/design-integrity.md), and no others. One breach is rarely a defect on its own. Several in one place are one finding, such as a 60-line function with 9 branches in a 700-line file.
- A complexity reading from the project's own linter counts beside them. Its limit sits above the branch limit, because it adds one for each and/or operator too.
- A bug fix whose test passes against the code before the fix is a `warning`.

## Lookups

Loading this skill isn't enough. Before the step a row names, read its file, unless a rule note already brought its text.

| Before | Read |
| --- | --- |
| Adding behavior, fixing a bug, or naming anything | [reference/writing-code.md](reference/writing-code.md) |
| Writing code that takes outside input, calls a network, file, or process, waits on a lock, changes shared state, or handles an error | [reference/boundaries.md](reference/boundaries.md) |
| Planning non-trivial work from a request or a ticket | [reference/requirements-clarity.md](reference/requirements-clarity.md) |
| Planning a change, reviewing a design, or judging how modules depend on each other | [reference/design-integrity.md](reference/design-integrity.md) |
| Judging whether a function or file is too big | [reference/metric-thresholds.md](reference/metric-thresholds.md) |
| Restructuring code that grew, spread, or repeats | [reference/design-patterns.md](reference/design-patterns.md) |
| Reviewing whether a change is right | [reference/verification-and-validation.md](reference/verification-and-validation.md) |
