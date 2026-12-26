---
name: audit-debt
description: Technical debt inside a target's modules, ranked by severity, with a remediation path
argument-hint: "<file, directory, area name, or a link to an external tracker/doc>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit code-graph *)
  - Bash(kit scratch-dir *)
---

# /audit-debt

Surface technical debt inside the target's modules, with severity and remediation path. Coupling, layering, and cycles between modules are `/audit-arch`.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before             | Read                                               |
| ------------------ | -------------------------------------------------- |
| Step 8, evaluating | [reference/categories.md](reference/categories.md) |

## Run

With no target in the arguments, ask for one first, since the auditor can't ask. Resolve a linked ticket or doc as `skills/investigate` step 0 describes, then work this file's procedure on the resolved arguments per `skills/kit-rules/reference/subagents.md` section 4, and write the report yourself. Then run the report-format skill's Runtime checks yourself, and reply per `skills/kit-rules/reference/output.md` section 3.

## Procedure

1. Stack is in the `<repo-context>` block from the `SubagentStart` hook.
2. Load the patterns skill for the detected stack (react-patterns, django-patterns, etc.) for the anti-pattern reference.
3. Read the target.
   1. A file is read whole. For a directory, run `kit code-graph files <path> > <raw>/files.tsv`, sorted by score, complexity times commits over 12 months. `<raw>` is the report's path without `.md`.
   2. Read every code and ui file when together they hold 10,000 lines or fewer. Past that, read from the top down, at least 15 files and until the files read hold half of the total score, because debt costs most where hard code keeps changing. Without `scc` the score is empty, so rank by commits.
   3. Past 10,000 lines, also read each code or ui file with 3 or more fixes, each one over the file size in `skills/engineering-fundamentals/reference/metric-thresholds.md`, and the files that start the code or define its routes.
4. Copied code, when `jscpd` is installed: `jscpd --reporters json --output <raw> --silent --no-tips <project root>`, which writes `jscpd-report.json`. Keep each clone with a copy in the target, and read both copies before it's a finding. Past 20 clones, read the ones in the files with the highest scores, and give the total in the report.
5. Dead code: run the dead code tool `kit run-checks --plan` lists for the project, on the whole project, when it only reads the code. `knip` imports the project's config files, so it goes under "Needs a runtime check". With none listed, and JavaScript, TypeScript, or Python in the target, run `jscpd --dead-code --reporters json --output <raw> --silent --no-tips <project root>`, which writes `basta-report.json`. A hit is a finding only when `rg` finds no other mention of the name and no framework loads the file, because a file loaded by name looks unused. Without `jscpd`, the Scope line says which of the two scans didn't run.
6. A file's commits and fixes in `files.tsv` set its priority. `git log --oneline -20 -- <file>` says what kept breaking.
7. Collect deliberate shortcuts: `rg -n 'shortcut:' <target>`. Each is a finding in its own right. Its stated ceiling is the problem and its upgrade path is the remediation. A shortcut in a high-churn file, or one whose ceiling the code already exceeds, ranks higher.
8. Evaluate across the categories in [reference/categories.md](reference/categories.md). Skip categories with no findings. Do not pad.

## Not a finding

- A `shortcut:` comment whose ceiling the code hasn't reached and whose file barely changes. It stays `info` at most.
- Two copies with different lifecycles, per `skills/kit-rules/reference/change.md` section 8.
- A metric threshold breached in a file nobody changes, with no fixes in `files.tsv`.

## Severity anchors

- `failure`: the debt is causing harm now, such as a swallowed error on a payment path, or a core path with no test that broke in the last 20 commits.
- `warning`: it will cost the next change here, such as a 900-line file in the top churn, or duplicated logic already edited in one copy only.
- `info`: worth knowing, with no cost yet.

## Output per finding

- What it is, with `file:line`
- Evidence: what was checked and what it showed (a row of `files.tsv`, a clone in `jscpd-report.json`, the quoted line)
- Why it matters: scale, maintainability, correctness, security, performance, or operability
- Severity: per the report-format skill's rubric; `failure` here means an active liability, not a future risk
- Fix: the concrete first step, and its effort: small (hours), medium (days), or large (weeks)

## Output file

Load the report-format skill and use its format. Write to the path `kit scratch-dir debt <target-slug>` prints.

Sort findings by severity, then by effort (smallest first within each severity) so the quick wins are visible at the top.
