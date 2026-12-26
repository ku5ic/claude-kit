---
name: audit-flags
description: Feature flag audit, stale flags, flags code and the flag service disagree on, missing owners or expiry, and the dead branches behind them
argument-hint: "<path, or nothing for the repo>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit detect-stack)
  - Bash(kit scratch-dir *)
---

# /audit-flags

Audit a codebase's feature flags against its flag service: which are stale, which the code and the service disagree on, which have no owner or expiry, and what code each removal would delete.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before | Read |
| --- | --- |
| Finding the flag references | [reference/sdk-detection.md](reference/sdk-detection.md) |
| Judging staleness and removal | [reference/flag-practice.md](reference/flag-practice.md) |

## Run

Load the report-format skill and follow its Run section. With no target, take the repo.

## Procedure

1. The flag SDK comes from the manifests `kit detect-stack` names, else the project's own flag helper found with `rg`. None, say so and stop.
2. The flag service's connector, per `skills/kit-rules/reference/tooling.md` section 4. None, the audit is code-only, and the report says which checks that skipped.
3. Each code reference per [reference/sdk-detection.md](reference/sdk-detection.md), with its key, `file:line`, default, and type. Keys built at runtime go in their own list.
4. The service's flags, compared with the code both ways, with each flag's kind, age, owner, expiry, and the variations it serves. With no service, or none that reports an age, a flag's age is the date of the first commit that added its key: `git log --reverse --format=%as -S'<key>' | head -1`.
5. Each flag classed by kind and judged against that kind's lifetime per [reference/flag-practice.md](reference/flag-practice.md).
6. For each stale or always-on flag, each reference read, naming the dead branch, its `file:line`, the literal the condition becomes, and the tests and overrides that go with it.

## Not a finding

- A flag of a permanent kind, such as a kill switch or a permission toggle, for its age or for always being on.
- A flag inside its kind's lifetime with an owner and an expiry.
- A key built at runtime that the service lists as unused, since the code may still read it. It goes in the runtime-key list.
- The flag service's stale marker alone. The code decides whether anything still reads the flag.

## Report

Write to the path `kit scratch-dir flags <scope-slug>` prints. Findings sort by severity, then by how far past its lifetime a flag is, then by references touched. Each cites the service's field and value or the `file:line`.

## Reply

The report path and the count per finding class.

## Stop

Change no flag in the service, and run no cleanup tool.

Arguments: `$ARGUMENTS`
