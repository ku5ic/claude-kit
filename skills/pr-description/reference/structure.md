# Body structure

## If step 1 found a project PR template

Reproduce the template verbatim and fill it in. This branch is mandatory and exclusive:

- Every heading in the template appears in the output, spelled and ordered exactly as the template spells and orders it.
- No heading is added. Not `## Summary`, not `## Notes for reviewer`, not anything from the default structure below; that structure does not exist on this branch.
- No heading is removed. A section with nothing to say gets `N/A` or the template's own placeholder, never deletion.
- Non-heading template scaffolding (checklists, HTML comments, instructional italics, blockquotes) is preserved as-is. Tick a checkbox only when the diff establishes it; otherwise leave it unticked.
- The Rules in SKILL.md govern the prose you write _inside_ a section. They never govern which sections exist.
- Risk-map lines from step 6 go in the section closest to reviewer notes, never under a new heading.

## Only if step 1 found no template

Use this default structure:

```markdown
## Summary

<Why this change, now. Lead with motivation or context the diff itself can't convey; do not restate what changed. One short paragraph, no bullet list.>

## Changes

<Grouped by concern, not by file. Concise bullets. Focus on intent, not mechanics.>

## Accessibility

<Only if markup, interaction, or visual change present. Otherwise omit.>

## Testing

<Only manual verification the reviewer cannot already see from the diff or the test files themselves - e.g. env-dependent behavior, a step that needs prod-like data. If the tests in the diff already cover it, omit this section.>

## Risk

<One bullet per file step 6 qualified: `path` - N consumers (S source, T test), and "no test imports it" when T is 0. Omit when nothing qualifies.>

## Notes for reviewer

<Tradeoffs made, intentional omissions, deferred work, uncertainty. Omit if empty.>
```
