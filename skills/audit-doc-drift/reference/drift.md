# Drift

## What counts as drift

- Inline comments or JSDoc that describe code no longer present or that has changed behavior
- Configuration instructions that reference renamed or removed options
- Code that contradicts an accepted ADR, RFC, or design doc with nothing superseding it: `failure` against the code's `file:line`. The fix is the code, or a new ADR that supersedes the old one (`/write-adr`).
- Requirements documented in README, CLAUDE.md, or design docs that no longer match the implementation. Examples: a "supports X" claim with no code implementing X; a "must validate Y" rule with no validation in the relevant handler; a documented invariant that the code violates.

## What does not count as drift

- Missing documentation for new features (that is a docs gap, not drift)
- Stylistic differences (tone, format)
- Out of date links to external sites, unless the target area depends on them
