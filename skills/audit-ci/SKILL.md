---
name: audit-ci
description: Hardening review of GitHub Actions workflows, composite actions, and GitLab CI files
argument-hint: "<workflow, action.yml, or .gitlab-ci.yml, or none for every one in the repo>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit scratch-dir *)
---

# /audit-ci

Hardening review of CI files: workflows under `.github/workflows`, each `action.yml` or `action.yaml`, and `.gitlab-ci.yml` with the files it includes from the repo.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before | Read |
| --- | --- |
| Checking a GitHub workflow or action, step 3 | [reference/workflow-hardening.md](reference/workflow-hardening.md) |
| Checking a GitLab CI file, step 4 | [reference/gitlab-ci.md](reference/gitlab-ci.md) |

## Run

Resolve a linked ticket or doc as `skills/investigate` step 0 describes, then work this file's procedure on the resolved arguments per `skills/kit-rules/reference/subagents.md` section 4, and write the report yourself. Then run the report-format skill's Runtime checks yourself, and reply per `skills/kit-rules/reference/output.md` section 3.

## Prerequisites

- With none of those files, stop and say so. For another CI system, such as `Jenkinsfile`, name it in the report as not covered.

## Procedure

1. Run `actionlint` on the target workflows. Each error is a finding.
2. For GitHub files, when `zizmor` is installed: `zizmor --offline --format json <target, or . for the repo> > <raw>/zizmor.json`. `<raw>` is the report's path without `.md`. It exits above 10 when it finds something. Each hit is a candidate, so read its line before it's a finding, and rate one step 3 doesn't cover by the report-format rubric. The Scope line names whichever of the two tools is missing.
3. Read each GitHub workflow and action, and check:
   - **Pinning**: a `uses:` of an action outside the repo pinned to a branch (`@main`) is a `warning`.
   - **Permissions**: a top-level or per-job `permissions:` block granting only what the jobs use. None at all means the token's default scope, a `warning`.
   - **Untrusted triggers**: `pull_request_target` or `workflow_run` that checks out or runs the PR's code is a `failure`.
   - **Injection**: `${{ github.event.* }}`, `${{ github.head_ref }}`, or another attacker-set value interpolated into `run:` is a `failure`. The fix passes it through `env:`. In an `action.yml`, `${{ inputs.* }}` in `run:` is the same finding when a caller passes an attacker-set value, and a `warning` when none does yet.
   - **Secrets**: a secret echoed, written to a file or artifact, or passed to a step that runs PR code.
   - **Self-hosted runners** on a workflow that public PRs can trigger.
4. Read each GitLab CI file and check it against [reference/gitlab-ci.md](reference/gitlab-ci.md).
5. Infra files the jobs deploy are `/audit-infra`'s job.

## Not a finding

- An event value interpolated into `run:` that an attacker can't shape: a SHA, a number, or a boolean, such as `github.event.pull_request.base.sha`. Passing it through `env:` is still cleaner, as `info`.
- A local action (`uses: ./...`), which the repo itself pins.
- An action pinned to a version tag (`@v4`), so a `zizmor` `unpinned-uses` hit on one is dropped.
- `$VAR` in a GitLab `script:` that no `eval` or second shell parses.

## Output per finding

- The workflow and job, with `file:line`
- Evidence: the actionlint line or the `zizmor` hit, and the quoted YAML
- Severity: per the report-format skill's rubric, or as steps 3 and 4 set it
- Fix: the replacement YAML

## Output file

Load the report-format skill and use its format. Write to the path `kit scratch-dir ci <target-slug>` prints.

Arguments: `$ARGUMENTS`
