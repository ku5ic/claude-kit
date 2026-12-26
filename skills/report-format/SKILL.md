---
name: report-format
description: Report format for audits, reviews, and dependency runs: sections, finding shape, severity rubric, and runtime checks. Load before writing one.
user-invocable: false
---

# Markdown report format

Consistent format for findings reports: audits, reviews, dependency runs, and any other structured list of problems found. A skill that defines its own report template (`investigate`, the `code-*` skills) owns its sections; Readability and the file-naming, path-printing, and ASCII rules below apply to those too.

## Required sections

```markdown
# <Report type>: <target>

Generated: <ISO timestamp> Scope: <file, component, or module> Stack: <the language lines kit detect-stack prints, if applicable>

## TL;DR

- **<Health word>.** <counts by severity, e.g. "2 failures, 3 warnings">
- <the one thing to act on first, with its location>
- <one bullet for each further thing the reader must act on: a risk, or a runtime check to run>

---

## Findings

### <severity>: <the problem in a few words>

<One sentence: what's wrong, at `file:line` or the region.>

- **Evidence:** <the `file:line` read or the command run, in backticks, then what it showed: a count, a repro and its rate, a quoted line>
- **Why it matters:** <one sentence>
- **Fix:** <code snippet or concrete instruction>
- **Refs:** <WCAG criterion, CVE, doc link, etc., if relevant>

### <Next finding>

...

---

## Needs a runtime check

<Each check that needs a running system, user testing, or an external tool, named as the check to run. Omit section if empty.>

## Out of scope

<Things noticed but not part of the task. Omit if empty.>
```

A finding's parts: its severity and problem (the heading), its location (the first sentence), Evidence, Why it matters, Fix, and Refs.

## Readability

The reader skims and may stop after the TL;DR. This section holds for every report, including a skill's own template.

- The TL;DR comes first and holds everything the reader must act on, unless a skill's template sets its own bullet count.
- One idea per bullet, at most two lines. A paragraph follows `skills/kit-rules/reference/output.md` section 1.
- A heading says what's in the section ("Cache misses on every request"), never a label like "Issue 1".
- `---` between top-level sections.
- Bold only the key phrase, at most once per bullet.
- A table cell holds a value or a short phrase, never a sentence.
- Every file, PR, and doc named is an inline link or a `file:line`. No reference-style link definitions.
- Each section puts its most important item first.
- Raw material (logs, full lists, fetched JSON) goes in a sibling folder named after the report without `.md`, linked, never inlined.

## Rules

- Severity is one of `failure` (a defect or violation that should not ship), `warning` (a smell that compounds with other findings), `info` (a hardening opportunity or note, not a defect). Nothing else. A consumer may narrow a level's meaning for its domain, never add one.
- Sort findings by severity, failures first.
- If a section would be empty, omit it. Do not leave placeholder text.
- No emoji. ASCII decoration: `skills/kit-rules/reference/change.md` section 5.
- Where a report goes: `skills/kit-rules/reference/output.md` section 3.
- Does not govern `write-*` or `pr-*` output (commit messages, release notes, stakeholder summaries, PR descriptions, review comments); those have their own formats per `skills/kit-rules/reference/output.md`.

## Refute

Before it writes the report, a split `audit-*` run sends its failures and warnings to be disproved, because the agent that raised a finding is the last to doubt it. An info finding, an unsplit run, and `/audit-verify` skip this. A run under `/audit-all` counts as split. `/audit-skills` has its own version.

1. Split the merged findings into as few groups as hold 8 at most, those on the same files together, one read-only agent per group (`kit:auditor`, model `sonnet`, effort `medium`). Each gets its findings with their evidence, the target, and the audit's Not a finding section. It gets nothing about how sure anyone was.
2. Tell it to try to show each finding wrong: read the cited code, its callers, and what would make the case impossible. It answers `stands`, with a lower severity when the finding is true but rated too high, `broken` with the quoted `file:line` that disproves the finding, or `unsettled` with what it couldn't check.
3. Read the quoted line of each `broken` one yourself. If the line disproves the finding, the finding goes to `rejected.md`. Otherwise it stands, and so does an `unsettled` one. Lower a severity only when the lines it quotes show the harm can't happen today. A finding your own trace disproves later goes there too.
4. `rejected.md`, in the raw folder, has one entry per finding: its problem, its `file:line`, what disproved it or the user's reason, and the commit it was checked at. The Scope line gives how many were rejected, and links the file. With none rejected, there's no file.

## Runtime checks

An `audit-*` skill runs these after its report, in the main session, since an auditor can't ask. A report with nothing under "Needs a runtime check" skips them.

An audit run at plan end, or as a part of another audit, skips them too and leaves each check listed, because the user didn't start that run and its report already names every check. `/audit-all` runs them once, for all its reports.

1. Name the command that runs each item: the project's own first (a test task, its axe or Storybook a11y run, a benchmark script), then the one the audit's references or the stack's pattern skill name.
2. Offer only a check that reads: `tofu plan`, axe on a page already running, `actionlint`, a benchmark on this machine. Never an `apply`, an install, a config change, a deploy, or load on a shared target.
3. Ask once with AskUserQuestion (`skills/kit-rules/reference/workflow.md` section 4), one option per check, each with its command and what it touches: a server it starts, a file it writes such as `.terraform/`, the database a query runs against. For several reports, each audit is one multi-select question. Past 4 audits, or 4 checks in one, ask which audits first, then their checks.
4. Run each approved check. One that ran becomes a finding, or joins one, with its command and output as Evidence, and leaves "Needs a runtime check". One not approved stays there.

## Coverage

An `audit-*` report, `/audit-verify`'s aside, says what it read, because a clean report on a half-read target looks like a full one.

- The total is the files of the target that the audit's checks apply to, from `kit code-graph files <directory>`, or from the audit's own list when it makes one. Generated files don't count.
- A file counts as read when it was read to the end. A scanner's pass over it isn't a read.
- The Scope line ends with `Read: <n> of <total> files`.
- When files are left, a `## Not read` section after Findings lists them, each with the reason. Past 20, it gives each directory with its count, and the full list goes in the raw folder.

## Health word

The TL;DR's first bullet opens with one of:

- `clean` (no findings)
- `minor` (only info)
- `moderate` (warnings, no failures)
- `serious` (failures present)
- `broken` (multiple critical failures, work should pause)

## Anti-patterns

- `failure`: a report body in the reply instead of its file (`skills/kit-rules/reference/output.md` section 3).
- `failure`: omitting the `## TL;DR` section, or the `## Findings` section when findings exist, in a report this format governs.
- `warning`: inventing severity levels outside `failure`, `warning`, `info`, e.g. `critical`, `high`, `medium`, `low`, `error`. The rubric has three levels; anything else breaks downstream tooling that parses reports.
- `warning`: leaving placeholder text in empty sections (e.g. `<none>`, `N/A`) rather than omitting the section.
- `info`: not sorting findings by severity (failures first, then warnings, then info).
