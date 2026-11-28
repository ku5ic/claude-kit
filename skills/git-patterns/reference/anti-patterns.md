# Anti-patterns

Severity rubric: `skills/report-format`.

- Force-pushing to a shared branch: `failure`. Follow `skills/kit-rules/reference/workflow.md` section 1.
- A committed secret: `failure`. Rotate it, per security-patterns' `reference/secrets.md`; `git rm` leaves it in history.
- Merging `main` into a feature branch again and again to stay current: `warning`. Run `git rebase main` on the feature branch.
- Squashing a merge commit into a feature commit: `warning`. Rebase onto `main` first, without `--rebase-merges`, then squash.
- Committing with `--no-verify`: `warning`. Use it only when you know which hook blocks you and why skipping it is safe this once.
- `git reset --hard` as a routine undo: `warning`. Use `git reset --soft HEAD~1`, which keeps the changes staged.
- A new repo with no `.gitignore` patterns for secret files: `info`. Add patterns such as `.env` and `*.key` before any other work.
