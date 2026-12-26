---
name: report-format
description: Report format for audits, reviews, and dependency runs: sections, finding shape, severity rubric, and runtime checks. Load before writing one.
user-invocable: false
---

# Markdown report format

Consistent format for findings reports: audits, reviews, dependency runs, and any other structured list of problems found. A skill that defines its own report template (`investigate`, the `code-*` skills) owns its sections, and Readability below applies to those too.

## Required sections

```markdown
# <Report type>: <target>

Generated: <ISO timestamp> Scope: <file, component, or module> Stack: <the language lines kit detect-stack prints, if applicable>

## TL;DR

- **Result:** <health word>. <what the run found, in one sentence>
- **Decide:** <what to act on first, with its location, then anything else the reader must decide>
- **Risks:** <what goes wrong if nothing changes, and a runtime check still to run>
- **Numbers:** <counts by severity, e.g. "2 failures, 3 warnings">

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

- The TL;DR comes first and holds everything the reader must act on, because many readers stop there. Its four labels, Result, Decide, Risks, and Numbers, stay in that order in every report, and a part with nothing to say holds `none`, because a gap then shows. A part with several points lists them under its label.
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
- If a section after the TL;DR would be empty, omit it. Do not leave placeholder text.
- No emoji. ASCII decoration: `skills/kit-rules/reference/change.md` section 5.
- Where a report goes: `skills/kit-rules/reference/output.md` section 3.
- Does not govern `write-*` or `pr-*` output (commit messages, release notes, stakeholder summaries, PR descriptions, review comments); those have their own formats per `skills/kit-rules/reference/output.md`.

## Run

An `audit-*` skill whose own Run section points here runs in this order, in the main session. An agent given one part skips this section, and `/audit-all` has its own order.

1. Resolve the target: the arguments, or what the skill's Run section names. When the skill requires a target and has none, ask for one, because an auditor can't ask. Resolve a linked ticket or doc as `skills/investigate` step 0 describes.
2. Work the skill's procedure on the target per `skills/kit-rules/reference/subagents.md` section 4.
3. Write the report in this format, to the path the skill names.
4. Follow Runtime checks below, then reply per `skills/kit-rules/reference/output.md` section 3.

## Earlier report

Before an `audit-*` run reads its target, split or not, it reads the newest earlier report of the same kind and target in `kit scratch-dir`, and the `rejected.md` in that report's raw folder. A finding rejected there already has its answer. `/audit-verify` skips this section.

1. A rejected finding stays out only while git tracks every file its entry names and none of them changed: `git ls-files --error-unmatch -- <files> && git diff --quiet <commit> -- <files>` exits 0. Any other exit means the finding is judged again, because the line that disproved it may be gone.
2. Each agent gets the findings that stay out, as ones not to raise. An unsplit run leaves them out itself.
3. Copy each entry that stays out into this run's `rejected.md`, its commit unchanged, because the next run reads only the newest report.

## Refute

Before it writes the report, a split `audit-*` run sends its failures and warnings to be disproved, because the agent that raised a finding is the last to doubt it. An info finding, an unsplit run, and `/audit-verify` skip this. A run under `/audit-all` counts as split. `/audit-skills` has its own version.

1. Split the merged findings into as few groups as hold 8 at most, those on the same files together, one `kit:refuter` per group. Each gets its findings with their evidence, the target, and what the audit says not to report: its Not a finding section, `/audit-doc-drift`'s Scope rules, or `/audit-slop`'s step 6. It gets nothing about how sure anyone was.
2. Save each reply to `refute-<n>.md` in the raw folder, because the refuter has no Write tool. `agents/refuter.md` defines its answers.
3. Check what each `broken` one rests on yourself, the quoted line or the command's output. If it disproves the finding, the finding goes to `rejected.md`. Otherwise it stands, and so does an `unsettled` one. Lower a severity only when the lines it quotes show the harm can't happen today.
4. `rejected.md`, in the raw folder, also takes a finding your own trace disproves, and one the user turns down. An entry has the finding's problem, its `file:line`, what disproved it, and the commit it was checked at. What disproved it is a `file:line`, the user's reason, or a command with what it printed and every file its result depends on. When a file the entry names had uncommitted changes, or you can't name every file a command's result depends on, the entry says `uncommitted` in place of the commit, so the next run judges the finding again. The Scope line gives how many this run rejected and how many it carried over, and links the file. With neither, there's no file.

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
- When files are left, a `## Not read` section after Findings lists them, each with the reason. Past 7, a table gives each directory with its count and reason, and the full list goes in the raw folder.

## Health word

The TL;DR's Result opens with one of:

- `clean` (no findings)
- `minor` (only info)
- `moderate` (warnings, no failures)
- `serious` (failures present)
- `broken` (multiple critical failures, work should pause)
