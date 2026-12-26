# 19. Release 0.14.4: commits scanned after they land, and a security audit before every PR

Date: 2026-12-22

## Status

Accepted

Amends [2. Release 0.1: a Go binary of hooks around Claude Code's built-ins](0002-release-0-1-a-go-binary-of-hooks-around-claude-code-s-built-ins.md)

Amends [17. Release 0.14.2: review findings proved before they're reported](0017-release-0-14-2-review-findings-proved-before-they-re-reported.md)

## Context

Sources are the commits on `fix/scan-what-a-commit-stages`, each named where it's used, and the author's decisions while planning the security audit.

- The commit guard scanned for secrets before the command ran, so it had to predict what a commit would hold. `git add && git commit`, `commit -am`, a later `git add`, and a commit made below the repo's top each slipped past it (`c0d51cb4`, `0daee0f0`, `6b156b71`).
- `SECURITY.md` listed tools that print a stored credential, deletes the code host can't undo, and uninstalling the plugin as open gaps (`8f4b2c76`). Package runners such as `npx` and `uvx` fetched and ran any package unchecked (`99a6ca01`).
- `/audit-security` took only a file, a directory, or the repo, checked five topics, and left a diff to Claude Code's built-in `/security-review` (`04712e44`). ADR 2 has the kit's skills cover only what no built-in does, so no kit check ran on a branch before its PR.
- security-patterns had no cross-language rule for command injection, traversal, deserialization, XXE, ReDoS, weak randomness, or code that calls a model (`a6445005`).
- The author asked for the audit to run before any change reaches a PR, and to cover every security risk an engineer answers for.

## Decision

- The commit guard scans every commit a command made, after it lands, found through the reflog (`c7fa5571`), merges and resolved rebases included (`c6e05dd7`, `4e52ff8f`).
- The bash guard blocks commands that print a stored credential, and asks before a code host delete, before switching the kit off (`8f4b2c76`), and before a runner fetches a package the project doesn't install (`99a6ca01`). Three follow-ups closed spellings that got past these guards (`a7984e02`, `4795ef7f`, `fa3d0921`).
- The import check covers Rust and Dart from their manifests, and Python and Ruby against the registry (`c597f996`, `6eee0969`).
- `/audit-security branch` reviews the commits since the base and the uncommitted changes. It runs semgrep and a CVE scan when installed, and folds in the infra and CI audits (`04712e44`). The kit now owns security review of a branch, which amends ADR 2's rule that the kit's skills cover only what no built-in does. `/code-deep-review`'s Security pass runs the same procedure.
- Every plan ends with `/audit-security branch` beside `/code-review` (`2e30f0c1`), which amends ADR 17's plan end. The rule is prose in `skills/kit-rules/reference/verify.md`, not a hook, because the author wanted no new block. That departs from ADR 2's "hooks over prose". An audit run at plan end lists its runtime checks without asking.
- security-patterns covers the sinks above and six LLM and agent risks, cites the OWASP Top 10 for LLM Applications 2026, and its rules no longer name a language's APIs (`a6445005`). `semgrep` and `osv-scanner` join `kit.yml`'s tools list (`f5b80a6f`).

## Consequences

- A secret in a commit is caught however the command staged it. The scan runs after the commit, so the secret is already in local history when the block fires.
- Commands that print tokens are blocked, and deletes on the code host prompt, even in a session that meant to run them.
- Every plan's end runs one more audit, after `/code-review`.
- Nothing enforces the plan-end audit. A session that skips it is caught only by review.
- `kit doctor` reports semgrep and osv-scanner as missing on every machine without them.
