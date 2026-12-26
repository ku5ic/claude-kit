---
name: audit-security
description: Security review of a tree or a branch's changes, before they reach a PR
argument-hint: "<file, directory, area name, branch, or a link to an external tracker/doc>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit git-base *)
  - Bash(kit blast-radius *)
  - Bash(kit detect-stack)
  - Bash(kit scratch-dir *)
---

# /audit-security

Security review of a file, a directory, the whole repo, or `branch`, which is the commits since the base plus the uncommitted changes. `/code-deep-review`'s Security pass runs this procedure too.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before | Read |
| --- | --- |
| Running the scans, steps 2 to 5 | [reference/scanners.md](reference/scanners.md) |
| Checking authorization, step 8 | [reference/authorization.md](reference/authorization.md) |

## Run

With no target in the arguments, ask for one first, since the auditor can't ask. Resolve a linked ticket or doc as `skills/investigate` step 0 describes, then work this file's procedure on the resolved arguments per `skills/kit-rules/reference/subagents.md` section 4, and write the report yourself. Then run the report-format skill's Runtime checks yourself, and reply per `skills/kit-rules/reference/output.md` section 3.

## Target

- A file, a directory, or the repo covers every tracked file under it.
- `branch` takes `<base>` from `kit git-base`. The changed files are `git diff --name-only <base>...HEAD` plus the files `git status --porcelain` lists. The review covers the changed lines and the code they call or are called from, found with `kit blast-radius <file>`, never the whole files.

## Procedure

1. Run `kit detect-stack`. Load security-patterns, every stack pattern skill it names, and logging-patterns when the target logs. Read every reference each one's table names.
2. Secrets in the tree: `gitleaks dir --no-banner --redact <path>`, on the target, or on each changed file still in the tree for `branch`.
3. Secrets in history:
   - The repo: `trufflehog git file://. --no-verification --no-update`.
   - `branch`: `gitleaks git --no-banner --redact --log-opts="<base>..HEAD"`, and `trufflehog git file://. --since-commit <base> --branch HEAD --no-verification --no-update`.
4. Rule scan, when `semgrep` is installed: `semgrep scan --config p/default --config p/owasp-top-ten <target>`. For `branch`, add `--baseline-commit <base>` when the tree has no unstaged changes. Without `semgrep`, the report names the gap.
5. Dependencies, for the repo, or for `branch` when a manifest or lockfile changed:
   - `osv-scanner scan source -r .`, or for `branch` `-L` with each changed lockfile. Without it, the ecosystem's audit from security-patterns `tooling.md`. With neither, the report names the gap.
   - A missing lockfile, and an install script the project lets run, are checked against security-patterns `practices.md`.
   - A finding names `/deps` as the step that fixes it.
6. Read the code that takes outside input: routes, handlers, views, serializers, CLI arguments, uploads, files, queue messages, and model output, and anything that builds SQL, a shell command, HTML, a URL, a path, or a regex from it. Find them with `ast-grep` for the framework's route and handler shapes, and with `rg` where `ast-grep` can't parse the language.
7. Check each one against every Trap and Practice the loaded skills hold that applies to it. The LLM and agent entries apply wherever the target calls a model or runs an agent.
8. Authorization: write `<raw>/endpoints.tsv`, one row per endpoint with the lines that limit who can call it and whose data it touches, per [reference/authorization.md](reference/authorization.md). `<raw>` is the report's path without `.md`. A mutating or per-user endpoint with `none` in either column is a finding. For any other `none`, the row's `reason` says why it's fine.
9. Infra and CI: when the target holds files `/audit-infra`'s table names, or CI files `/audit-ci` covers, run `/audit-infra`'s and `/audit-ci`'s procedures on them as parts, and merge their findings into this report.

## Not a finding

- A credential-shaped string the code never uses as one, such as a documented placeholder or a test fixture's dummy key. Name it as `info` so the user can confirm, never as a leak.
- Interpolation a framework escapes by default, unless the code turns escaping off with the framework's raw-output escape hatch.
- A scanner hit the code doesn't confirm, per [reference/scanners.md](reference/scanners.md). It gets one line in the report.

## Output per finding

- What it is, with `file:line`
- Evidence: the tool output line, or the quoted code and the input that reaches it
- Severity: the security-patterns rubric
- Fix: the concrete first step

A gitleaks or trufflehog hit is reported redacted, never with the secret.

## Output file

Load the report-format skill and use its format. Write to the path `kit scratch-dir security <target-slug>` prints. The Scope line names the target, for `branch` its base, and how many endpoints `endpoints.tsv` holds and how many have a `none`.

Arguments: `$ARGUMENTS`
