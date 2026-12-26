<img src="assets/claude-kit-mark.svg" alt="" width="40">

# Checks before "done"

The kit enforces your project's own rules, not its own list of tools. It reads what your project already runs, and asks gap-fill only about what those configs leave open.

When Claude finishes a turn, the Stop hook runs the checks your git hooks would run on a commit (pre-commit, lint-staged, lefthook) on just the files it edited, in parallel. For each file and check kind those hooks don't cover, the file-scoped form of the full gate's check of that kind runs too. A failure sends Claude back to fix it or report it.

- **Changed lines only.** A linter blocks on findings in lines Claude changed, so old warnings don't trap it.
- **Old failures pass.** A failing check whose every failure line also shows when it runs on the git base passes, marked "fails on the git base too".
- **Your commands, your flags.** Every command is one your project states; `kit explain stop <file>` shows which claim a file and the exact command. Only `go test` differs here: it runs without `-race` and with `-count=1`, because the race detector and saving results for reuse can each take minutes. The full gate runs it as you wrote it.
- **Hands off your files.** A Stop check that changes files fails, is never run again until `kit gates reset`, and `kit gates reset --restore` puts the files back. It can't put back a file that a filter in the repo's own config covers, such as one that encrypts, because the kit keeps no copy of its text.

For the whole project, `kit run-checks` runs every quality gate, in every subproject. The `/code-review` hook runs it for you, and Claude runs it when you ask for the gate:

- **CI first:** the check steps of GitHub Actions and GitLab CI, and the tasks they run. `kit.yml` `gate_discovery` says which jobs and steps are never read.
- **Then each kind CI leaves out:** lint, typecheck, format-check, test, dead code, and security, from turbo and nx, task runners (`package.json` scripts, Makefile, justfile, and more), and pre-commit; last, a check the project states only by a tool's config or its language's manifest (`go.mod` states `go vet`).
- **Aggregates:** a `ci` script that chains `lint && test` runs each gate once, not twice.
- **Overlaps:** a check whose run another check of the same kind, in the same directory, already does is skipped as `covered by` it, and runs after all when that check doesn't.
- **Side kinds and reach:** a kind counts as enforced when a check's run does it on the way, such as `go test` type-checking, or when a root check names the subproject it checks, such as a test of a copy of `mods/`.
- **What changed only:** on a branch, a gate with an affected form runs it, and a lint or format check runs on the changed files git doesn't ignore; the rest run whole. `--all` runs every gate on the whole tree, and so does the `/code-review` hook.
- **Dead code:** dead-code findings block only on lines changed against the base branch.

`kit run-checks --plan` shows what would run, where each comes from, and why, without running it.

`/code-review` ends by running it, and ticking a plan's last step without a review blocks the stop until one runs: `skills/kit-rules/reference/verify.md`.

## Across a compaction

Before Claude Code compacts a session, the `PreCompact` hook asks its summary to keep three things: the active plan's path and its first open step, the last Stop run's counts and check names with the path of its full report, and the files the session edited. The session start after it repeats them. What a check printed stays out, because the summary keeps the note word for word. A note past Claude Code's 10,000-character limit loses the file list first, then the check names, and the plan line only when it alone doesn't fit.

## Project-first tools

Every tool the kit runs takes its binary from the project before anything else: a local install, a `go.mod` tool directive, the package manager's environment, or a version pinned by asdf, mise, or a Brewfile. In a JS workspace, the installed version is checked against the declaring package's range.

A tool the project declares but hasn't installed is skipped with the install command to run. It never falls back to a random global copy, and never to `npx`, `pnpm dlx`, or `uv run`, which can install packages.

## Formatting

Each edited file in the repo the session started in, linked worktrees included, is formatted by the fixers your git hooks would run on it (pre-commit, lint-staged, lefthook), else by the one formatter your project's config or dependencies state. Two formatters claiming one file (a migration mid-way) means neither runs. A file nothing claims gets `kit.yml` `on_edit`: Markdown is formatted by the first formatter found on PATH.
