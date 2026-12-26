<img src="assets/claude-kit-mark.svg" alt="" width="40">

# The kit CLI and status line

## How it's built

Every command hook and helper is one Go binary (`bin/kit-<version>-<os>-<arch>`, darwin and linux, arm64 and amd64), run through the `bin/kit` launcher as `kit <subcommand>` or `kit hook <name>`. The first session start, `/reload-plugins`, or `kit` command after an install or update downloads it from the matching GitHub release; until then the guards fail open. The status line never downloads. It runs the copy a session downloaded, only when that's the same version, and prints nothing until then.

## The kit CLI

The binary the hooks run also answers the questions they ask, so you can ask them too. `kit help` lists every command with its flags, and `kit <command> --help` prints that command's lines.

| I want to                                                        | Run                                                   |
| ---------------------------------------------------------------- | ----------------------------------------------------- |
| Know why a guard blocked a command or an edit                    | `kit explain bash '<cmd>'`, `kit explain edit <path>` |
| Know which checks run on a file when Claude stops                | `kit explain stop <file>`                             |
| See every check the project declares, and where each comes from  | `kit run-checks --plan`                               |
| Run every quality gate on what changed                           | `kit run-checks`                                      |
| See how often each rule fired, and what the claim checker caught | `kit stats [--rule r] [--since days]`                 |
| See which rules haven't fired                                    | `kit stats --unused [--since days]`                   |
| See what my project's configs say to run, and when               | `kit enforce --list`                                  |
| Let a gate that changed files run again                          | `kit gates reset`                                     |
| Know a file before I change it: its history, users, and tests    | `kit about <file>`                                    |
| Find what a past session of this project said or ran             | `kit sessions <regexp> [--since days] [--tool name]`  |
| See a plan's next open step, and how many are left               | `kit plan [file]`                                     |
| Find the files that import a file before I change it             | `kit blast-radius <file>`                             |
| Rank a repo's files by complexity and how often they change      | `kit code-graph files <dir> [since]`                  |
| See which base branch a diff or the full gate is scoped to       | `kit git-base`                                        |
| Run a git, `gh`, or `glab` read that can't turn into a write     | `kit read git log ...`, `kit read gh pr view ...`     |
| See which accepted ADRs a file falls under                       | `kit adrs [path]`                                     |
| Check my overlay for unknown keys and wrong types                | `kit config --check`                                  |
| Check what's wrong with the kit's setup on this machine          | `kit doctor`                                          |
| Check a plan, a report, or a post before a hook sends it back    | `kit draft plan <file>`                               |
| Scan a text for AI tells                                         | `kit slop <file>`                                     |
| See what makes a text hard to read                               | `kit compress [--top] <file>`                         |
| See which facts a rewrite dropped                                | `kit compress <old> <new>`                            |
| Check two colours' contrast against WCAG                         | `kit contrast <fg> <bg>`                              |
| List design tokens, their uses, and values that should be one    | `kit tokens [dir]`                                    |
| Prune old scratch files and finished plans now, not next session | `kit scratch-rotate`                                  |
| Empty every scratch folder, whatever the files' age              | `kit scratch-rotate 0`                                |
| Remove the kit's logs, caches, and scratch before uninstalling   | `kit clean`, then `kit clean --yes`                   |

A finished plan is an `.md` file directly in a project's `.claude/plans`, with every box ticked and unchanged for 14 days. The cleanup keeps one that git tracks, one that an open plan beside it names, and every plan outside a git repo. It never touches `~/.claude/plans`.

`kit about`, `kit blast-radius`, and `kit code-graph` find a file by each name its project gives it: a `package` or `namespace` line, or a mapping in a config such as `tsconfig.json`, `Cargo.toml`, `go.mod`, or `Package.swift`. A name set only in code, such as a bundler's config or `setup.py`, isn't read. If no npm package could have that name (`@/`, `$lib/`), the file is matched by the rest of the path and labeled `alias-match`.

On a stacked branch, name its parent once, with the setting `gh pr create` reads: `git config branch.<child>.gh-merge-base <parent>`. `kit git-base` and the checks then count only the child's changes. Once the parent lands, merged into the default branch or squash-merged with the child rebased onto it, the setting is skipped and the base falls back to the default branch.

In a partial clone, `kit git-base` fetches nothing, so when `--diff` or `--log` stops on a missing object, the error names the `git fetch` to run first, unless the repo's own config has a fetch run a program.

## In your own terminal

Claude Code puts `kit` on PATH only inside its sessions. To use it in your terminal, add to `~/.zshrc` (after `compinit`) or `~/.bashrc`:

```sh
export PATH="$HOME/.claude/plugins/marketplaces/ku5ic/bin:$PATH"
eval "$(kit completion zsh)"   # or: kit completion bash
```

## Status line

What a session costs and how full its context is, without asking. Two rows: model, agent, directory, and git state; then context used, cost, duration, effort, and rate limit. Git state is cached for `STATUSLINE_CACHE_TTL` seconds (default 1). Add to `~/.claude/settings.json`:

```json
"statusLine": { "type": "command", "command": "~/.claude/plugins/marketplaces/ku5ic/bin/kit statusline" }
```

It looks like this, with colour:

```text
Opus 5.5  my-app  main +0 ~0
███░░░░░░░ 32%  $15.62   1h 26m   effort:high  5h:31%
```

## Subagent rows

The plugin draws each subagent's row in the agent list itself, with no setting: name with a (+N) count of the agents below it, status, model and effort, context used, time running, and the tool it's running now, or its latest progress note. While it's on, a subagent's tool call can't move to the background and shows no live output. Turn it off with the `subagent_rows` option in `/plugin` config. Claude Code 2.1.323 has no agent rows for a plugin to draw, so it shows its own.

```text
kit:plan-critic  running  opus-5-5 high  18%  2m4s  Read statusline.go
kit:gatherer  completed  haiku-5-5 low  7%  found 3 call sites
```

A `subagentStatusLine` setting is deprecated in Claude Code and the kit no longer answers it; remove it from `~/.claude/settings.json`.
