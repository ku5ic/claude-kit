# Report shape

```markdown
# <project>: visual tour

Root: <root>. Window: <since> to <date>. Raw data in `<raw folder>`. Model: `<arch>/`, <reused | updated: what changed | created>.

## TL;DR

- **Result:** <what this project is>
- **Decide:** <the one part to understand first>
- **Risks:** <where the risk sits>
- **Numbers:** <files>, <language mix>

---

## Context and containers

---

## Shape

---

## Dependencies

---

## Hotspots

---

## Change coupling

---

## Main flow

---

## Activity

---

## Tricky parts

- <non-obvious behavior, file:line, what breaks if you miss it>

---

## Who to ask

- **<dir>**: <author> ([@<handle>](<profile URL>)), <commits> commits
```

Each diagram section is the provenance line for a C4 view, the diagram, its table if the diagram has one, then three labelled parts:

- **Takeaway**: one line, what to conclude, never what the chart shows.
- **Why**: 2 to 4 sentences on why the code is shaped this way or keeps changing, from the code and commit subjects read in Collect step 8. Cite `file:line` or a short commit hash.
- **Watch out**: 1 to 3 bullets on the trap: what bites someone changing this part, and where.

Activity takes only a Takeaway. Tricky parts holds 3 to 6 findings from the reading that fit no diagram: an ordering dependency, a workaround, an implicit contract, a flag that gates a whole area.

## Writing rules

- Explain what, why, and the trap. A why comes from code, a commit message or a PR, and one inferred is cut, per `skills/kit-rules/reference/evidence.md` section 1.
- Readability follows `skills/kit-rules/reference/output.md` section 1 and the report-format skill's Readability section. The Takeaway lines alone should tell the story.
- Prose and data files (Markdown, JSON, YAML) score 0 complexity and never rank as hotspots. When the busiest area is mostly those, say so in TL;DR.
- A skipped diagram (no clear flow, a single-module repo) gets one line saying why, not a placeholder.
