# Rules files

- A rule without `paths` loads at session start. A rule with `paths` loads when Claude reads, writes, or edits a matching file.
- Keep each instruction file under 200 lines; a longer one costs context and lowers adherence.
- Write each line as something checkable ("handlers live in `src/api/handlers/`"), never "keep files organized".
- Two conflicting instructions get resolved arbitrarily. Before writing a line, check the project's CLAUDE.md files and other rules for one it contradicts.

## Template

```markdown
---
paths:
  - "<glob covering where this convention applies>"
---

# Conventions: <area>

Written by /meta-conventions on <YYYY-MM-DD>. `/audit-doc-drift` re-checks the citations.

- <Convention, stated as an instruction>. Seen at `<path>:<line>`, `<path>:<line>`[; asked for in review: <comment link>, <comment link>].
```
