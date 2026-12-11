# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| commitlint 21.3 with `@commitlint/config-conventional` | 13 rules: an empty type or subject, a type outside `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`, `revert`, `style`, `test`, a header over 100 characters, a subject ending in `.` fail; a missing blank line before the body or footer warns. Merge, revert, `fixup!`, and `squash!` commits are ignored | None | A `commit-msg` hook, and `commitlint --from <base> --to <head>` in CI |
| gitleaks 8.30 | Its built-in rules, such as `aws-access-token`, `github-pat`, and `private-key`; `gitleaks git` scans every commit's diff | None | `gitleaks git` in CI; `gitleaks git --staged` in a `pre-commit` hook |
| git's own checks | A push that isn't a fast-forward is refused unless forced | `rebase.missingCommitsCheck=error`, `push.useForceIfIncludes=true` | `git config` |
