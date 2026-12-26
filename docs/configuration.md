<img src="assets/claude-kit-mark.svg" alt="" width="40">

# Configuration

Most ways of working are rows in Claude Code's `/config` ([From `/config`](#from-config)). Every other change goes in `~/.claude/claude-kit.local.yml`, merged over the defaults in `kit.yml`. `kit config` prints the merged result, each key marked with the file that set it, and `kit config --check` flags unknown keys and wrong types.

## Common changes

| You want                                                                                                                   | Set                                                       |
| -------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| Fewer stops: one review per plan, no plan-critic pass, no skill nudges                                                     | `preset: light`, or the Kit: preset row                   |
| The kit as shipped                                                                                                         | Nothing, or `preset: standard`                            |
| Pattern skills required before the first edit of a file type, ASCII typography, claims checked, and a skipped test blocked | `preset: strict`                                          |
| Claude never to push to a branch                                                                                           | `protected_branches: [staging]`                           |
| One guard rule let through                                                                                                 | `disabled_rules: [<slug>]`, the slug `kit explain` prints |
| One review at the end of a plan instead of after each step                                                                 | `step_pause: plan`, or the Kit: plan pauses row           |
| A word target for chat replies                                                                                             | `reply_length: terse`, or the Kit: chat length row        |
| A check gate off                                                                                                           | `disabled_checks: [<kind or label>]`                      |
| A file type formatted that your project's own fixers don't claim                                                           | `on_edit`                                                 |
| More credential files guarded                                                                                              | `sensitive_paths`                                         |

## On by default, and what you switch on

| Feature                                                                                                                                                                                                                                | Default  | Needs, or how to change it                                                                                    |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------- |
| Guards, checks before "done", formatting, context, rules                                                                                                                                                                               | On       | Nothing. Each guard rule can be let through with `disabled_rules`                                             |
| Gap-fill: a small model sorts what your configs leave open                                                                                                                                                                             | On       | The `claude` CLI, logged in. Haiku, capped at $0.50 a call, cached per repo                                   |
| Claim checker                                                                                                                                                                                                                          | Off      | `preset: strict`, or `claims: {timeout: 240}`, and the `claude` CLI, logged in, for plans, reports, and posts |
| plan-critic before a plan is approved                                                                                                                                                                                                  | On       | Turn off with `disabled_rules: [plan-critic]`                                                                 |
| Scratch files and finished plans past 14 days pruned once a day at session start                                                                                                                                                       | On       | `scratch_days` sets a scratch file's days, never a plan's. Turn off with `disabled_rules: [scratch-rotate]`   |
| kit-rules and every `global_skills` skill loaded before the first tool call                                                                                                                                                            | On       | Turn off with `disabled_rules: [rules-gate]`                                                                  |
| A finished plan held until `/code-review` ran after its last edit                                                                                                                                                                      | On       | Turn off with `disabled_rules: [plan-done]`                                                                   |
| A `/code-review` report saved to scratch before Claude asks or stops                                                                                                                                                                   | On       | Turn off with `disabled_rules: [review-report]`                                                               |
| Code edits held after a `/code-review` until you pick which findings to fix                                                                                                                                                            | On       | Turn off with `disabled_rules: [review-pick]`                                                                 |
| Claude stops for your review after each plan step                                                                                                                                                                                      | On       | `step_pause: plan` stops once at the plan's end, `off` never stops                                            |
| Pattern skills required before the first edit of a file type                                                                                                                                                                           | Off      | `guard_skills: true`, or `CLAUDE_GUARD_SKILLS=1` in your settings `env`                                       |
| Em dashes, smart quotes, and Unicode arrows rewritten to ASCII                                                                                                                                                                         | Off      | `sanitize_typography: true`, or `CLAUDE_SANITIZE_TYPOGRAPHY=1` in your settings `env`                         |
| Status line                                                                                                                                                                                                                            | Off      | One line in `~/.claude/settings.json` ([Status line](cli.md#status-line))                                     |
| Subagent rows: status, model, effort, and the tool each agent is running                                                                                                                                                               | On       | Turn off with the `subagent_rows` option in `/plugin` config ([Subagent rows](cli.md#subagent-rows))          |
| A system-prompt section and a per-prompt reminder putting the kit's rules ahead of default and mode instructions. Where Claude Code skips the section, a prompt carries its text, the first one once the machine has recorded the skip | On       | Turn off with the `precedence` option in `/plugin` config                                                     |
| `/kit-stats`, which prints `kit stats` ([Commands](commands.md))                                                                                                                                                                       | On       | Nothing                                                                                                       |
| `kit` in your own terminal                                                                                                                                                                                                             | Off      | PATH and completion in your shell rc ([Shell completion](cli.md#in-your-own-terminal))                        |
| claude.ai chat                                                                                                                                                                                                                         | Separate | Upload the release's chat zip ([Use it in claude.ai chat](chat.md))                                           |

## From `/config`

Most ways of working are rows in Claude Code's `/config`, 26 in all, titled `Kit:` and described there. Safety rules have no row, and only the overlay can let one through.

- **Where it's saved:** Claude Code saves the rows under `pluginConfigs` in `~/.claude/settings.json`. The kit's hooks and the `kit` CLI read that file from the next call after a change. Managed settings aren't read. A `--plugin-dir` session saves its rows apart from the installed kit's. The kit it runs reads those rows, or the installed kit's when it has none.
- **What wins:** The order is `kit.yml`, the preset, your overlay, then `/config`. A preset picked here replaces the overlay's `preset:`.
- **`default`** sets nothing, so your overlay, its preset, or `kit.yml` decides. Subagent rows and rules first are plain on or off, with no overlay key.
- **To see the result,** run `kit config`. It names `settings.json` for each key a row set.

### Plans, reviews, and claims

A row with no choices listed offers `default`, `on`, and `off`. The last column is the same setting in your overlay.

| Row                    | Key             | Choices               | In the overlay                                |
| ---------------------- | --------------- | --------------------- | --------------------------------------------- |
| Kit: plan pauses       | `step_pause`    | `step`, `plan`, `off` | `step_pause`                                  |
| Kit: plan critic       | `plan_critic`   |                       | `disabled_rules: [plan-critic]`               |
| Kit: plan code review  | `plan_done`     |                       | `disabled_rules: [plan-done]`                 |
| Kit: plan changes      | `plan_changes`  |                       | `disabled_rules: [plan-changes]`              |
| Kit: plan citations    | `citations`     |                       | `disabled_rules: [citations]`                 |
| Kit: review picks      | `review_pick`   |                       | `disabled_rules: [review-pick]`               |
| Kit: claims in plans   | `claims_plan`   |                       | `claims.timeout`, and `plan` in `claims.only` |
| Kit: claims in reports | `claims_report` |                       | the same, with `report` and `scratch`         |
| Kit: claims in posts   | `claims_post`   |                       | the same, with `post`                         |
| Kit: claims in chat    | `claims_chat`   |                       | the same, with `chat`                         |

A claims row adds its text to what your preset and overlay check now, or takes it out. Turning the first one on sets `claims.timeout` to 240 seconds. With `claims.budget_usd: 0` in your overlay, the checker stays off whatever the rows say.

### Text and chat

| Row                      | Key                   | Choices                              | In the overlay                     |
| ------------------------ | --------------------- | ------------------------------------ | ---------------------------------- |
| Kit: text easy reading   | `easy_read`           | `light`, `standard`, `strict`, `off` | `easy_read`                        |
| Kit: text AI tells       | `ai_tells`            |                                      | `disabled_rules: [slop]`           |
| Kit: text AI attribution | `ai_attribution`      |                                      | `disabled_rules: [ai-attribution]` |
| Kit: text typography     | `sanitize_typography` |                                      | `sanitize_typography`              |
| Kit: chat length         | `reply_length`        | `terse`, `moderate`, `explanatory`   | `reply_length`                     |
| Kit: chat AI tells       | `chat_ai_tells`       |                                      | `disabled_rules: [chat-slop]`      |

### Code and the kit itself

| Row                       | Key                  | Choices                       | In the overlay                                         |
| ------------------------- | -------------------- | ----------------------------- | ------------------------------------------------------ |
| Kit: code skills required | `guard_skills`       |                               | `guard_skills`                                         |
| Kit: code skill hints     | `skills_nudge`       |                               | `disabled_rules: [skills-nudge]`                       |
| Kit: code weakened checks | `check_weakening`    | `ask`, `block`, `off`         | `weakened_checks.block`, or `disabled_rules: [weaken]` |
| Kit: code design tokens   | `ui_undefined_token` |                               | `disabled_rules: [ui-undefined-token]`                 |
| Kit: code ADR reminders   | `adr_nudge`          |                               | `disabled_rules: [adr-nudge]`                          |
| Kit: code gate receipt    | `receipt`            | `all`, `failures`             | `receipt`                                              |
| Kit: preset               | `preset`             | `standard`, `light`, `strict` | `preset`                                               |
| Kit: scratch cleanup      | `scratch_rotate`     |                               | `disabled_rules: [scratch-rotate]`                     |
| Kit: subagent rows        | `subagent_rows`      | on, off                       | none                                                   |
| Kit: rules first          | `precedence`         | on, off                       | none                                                   |

`CLAUDE_GUARD_SKILLS=1` and `CLAUDE_SANITIZE_TYPOGRAPHY=1` in your settings `env` turn those two on even when their rows say `off`.

### What the chat length and gate receipt rows cover

- **Kit: chat length** counts a reply's words without its fenced code. The second number is for an explanation, such as a "why" question, a review, or an opinion. A detail request, such as "in depth" or "walk me through", has no target.
- **Kit: code gate receipt** covers the Stop checks and the full gate. `kit explain stop` shows the last receipt, hidden or not.

### How strict the reading check is

Kit: text easy reading, or `easy_read` in your overlay, sets how strict [check-compress](guards.md#check-compress) is:

| Choice     | Packed sentences | Blocks, lists, headings, waste words | Short top and lost facts | Chat replies           |
| ---------- | ---------------- | ------------------------------------ | ------------------------ | ---------------------- |
| `light`    | over 1 in 4      | named, never sent back alone         | sent back                | named on the next turn |
| `standard` | over 1 in 5      | sent back                            | sent back                | named on the next turn |
| `strict`   | over 1 in 10     | sent back                            | sent back                | named on the next turn |
| `off`      | not checked      | not checked                          | not checked              | not checked            |

At every level, fewer than 3 packed sentences pass. An unknown value counts as `standard`, with a warning.

## Your overlay

Defaults live in `kit.yml` and its topic files in `kit.d/`. Your overrides go in `~/.claude/claude-kit.local.yml`, merged on top, where maps merge and lists append. A quoted `"!x"` in a list removes the default `x`, and `kit config --check` warns when it removes nothing. The exceptions: `slop.block_tiers` and every argv list (`cmd`, `private_cmd`, `command`) are replaced, and a `slop.rules` entry replaces the default with its `id`. Every `~/.claude` path in these docs is `$CLAUDE_CONFIG_DIR` when that's set.

| Key                       | For                                                                                                                                                                                                                                                                                                                                     |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `protected_branches`      | Branches Claude can't push to                                                                                                                                                                                                                                                                                                           |
| `sensitive_paths`         | Extra credential files to guard, or a quoted `"!x"` exception (`kit.d/guards.yml` ships `!.env.example`); the last entry a path matches decides                                                                                                                                                                                         |
| `global_installs`         | Regexes for global package installs guard-bash blocks                                                                                                                                                                                                                                                                                   |
| `rc_files`                | Startup files of each shell that guard-bash and guard-edit won't let Claude write. An entry ending in `/` is a folder. Add a path here if you moved one, such as with `ZDOTDIR` or `XDG_CONFIG_HOME`                                                                                                                                    |
| `lockfile_globs`          | Lockfiles guard-edit won't let Claude edit by hand                                                                                                                                                                                                                                                                                      |
| `root_artifact_exts`      | Extensions of a new file at the repo root that get a prompt                                                                                                                                                                                                                                                                             |
| `preset`                  | A preset to merge under your overlay ([Presets](#presets))                                                                                                                                                                                                                                                                              |
| `step_pause`              | When Claude stops a plan for your review: `step` (after each), `plan` (at its end), or `off`                                                                                                                                                                                                                                            |
| `guard_skills`            | Block the first edit of a file type until its pattern skill is loaded                                                                                                                                                                                                                                                                   |
| `sanitize_typography`     | Rewrite em dashes, smart quotes, and Unicode arrows to ASCII in edited files                                                                                                                                                                                                                                                            |
| `disabled_rules`          | Guard rules to let through, by the slug `kit explain` prints                                                                                                                                                                                                                                                                            |
| `shadow_rules`            | Guard rules to try first: each block or deny is logged as `shadow` in `guards.jsonl`, and the call goes through                                                                                                                                                                                                                         |
| `disabled_checks`         | Turn a `run-checks` gate off, by check kind or by the label it prints                                                                                                                                                                                                                                                                   |
| `disabled_task_providers` | Stop reading a task source (`make`, `package-scripts`, ...) at all                                                                                                                                                                                                                                                                      |
| `on_edit`                 | Format a file type the project's own fixers don't claim                                                                                                                                                                                                                                                                                 |
| `receipt`                 | When Stop and the full gate print their receipt: `all`, or `failures` for only a failed or skipped gate                                                                                                                                                                                                                                 |
| `reply_length`            | Which `reply_limits.modes` entry sets the chat and explain targets: `terse`, `moderate`, or `explanatory`, which ships and sets none                                                                                                                                                                                                    |
| `reply_slack`             | How far past its target a reply or a `size_budgets` text may run before it's flagged or sent back: `none`, `25%`, `50%`, or `100%`                                                                                                                                                                                                      |
| `easy_read`               | How strictly a plan, a scratch report, a post, or a chat reply is held to how it reads: `light`, `standard`, `strict`, or `off`. `kit compress` uses it too, at `standard` when it's `off`                                                                                                                                              |
| `attribution`             | The AI tool names and patterns guard-attribution blocks in git and GitHub text                                                                                                                                                                                                                                                          |
| `gate_timeout`            | Seconds before a Stop check is skipped                                                                                                                                                                                                                                                                                                  |
| `scratch_days`            | Days a scratch file is kept, 14 unless set. Below 1 counts as unset                                                                                                                                                                                                                                                                     |
| `architecture_dir`        | Where `/code-visual` keeps each repo's architecture model, read by `kit code-graph model-dir`                                                                                                                                                                                                                                           |
| `gate_env`                | `NAME=value` pairs every check runs with                                                                                                                                                                                                                                                                                                |
| `gate_discovery`          | CI jobs and steps never run as checks: deny lists of commands, names, and actions                                                                                                                                                                                                                                                       |
| `classifier`              | The command gap-fill runs instead of `claude`, as an argv list                                                                                                                                                                                                                                                                          |
| `claims`                  | The claim checker's model, timeout, budget, extra read-only tools, the kinds of text it checks (`only`: `plan`, `report`, `scratch`, `post`, `chat`), or a command run instead of `claude`. Runs only with a `timeout` above 0                                                                                                          |
| `connectors`              | The verbs that tell an MCP tool that writes from one that reads, the input fields that hold code, the ones whose text no one reads as it's written (`raw_fields`), which the reading check passes over, and the ones that hold a path (`path_fields`), which get guard-edit's path rules on the local file servers `path_servers` names |
| `weakened_checks`         | What counts as a skipped or focused test, a silenced linter, an assertion, a snapshot, and a snapshot update                                                                                                                                                                                                                            |
| `package_lookups`         | The registry lookup for each package manager's add command                                                                                                                                                                                                                                                                              |
| `user_pins`               | Your own Brewfile or `.tool-versions`, pinning tools for every project                                                                                                                                                                                                                                                                  |
| `reply_limits`            | Word targets per reply: `modes` (each mode's `chat` and `explain`), the explain trigger words, `detail_triggers` that lift the target, a brainstorm's replies at the `explain` target until your next slash command or plan mode, per `write-*` skill; 0 is off. `uncapped_commands`: slash commands with no target                     |
| `size_budgets`            | Word budgets, fenced code excluded, for a plan, a subagent report, a scratch report, and a connector post. Past one plus `reply_slack`, the text is sent back once; 0, as each ships, is off                                                                                                                                            |
| `skip_dirs`               | Directories a file walk never enters                                                                                                                                                                                                                                                                                                    |
| `sanitize_skip`           | Files `sanitize-output` leaves alone                                                                                                                                                                                                                                                                                                    |
| `slop`                    | The AI-tell lexicon `kit slop` scans with: rules by tier, the density word list and threshold, which tiers block, files to skip. `waste` holds the words to cut that the reading check counts, and `kit slop` never reports them                                                                                                        |
| `deny_flags`              | Flags no check may set (`--fix`, `--watch`, ...)                                                                                                                                                                                                                                                                                        |
| `tools`                   | The CLIs session start reports as available or missing                                                                                                                                                                                                                                                                                  |
| `chat_bundle`             | The skills and rules the claude.ai chat zip carries                                                                                                                                                                                                                                                                                     |
| `log_max_lines`           | Line cap for the kit's JSONL logs                                                                                                                                                                                                                                                                                                       |
| Skill maps                | `skill_file_map`, `dependency_skills`, `skill_triggers`, `global_skills`: which pattern skills a file or dependency calls for                                                                                                                                                                                                           |
| `rule_notes`              | The rule files whose text Claude gets at each moment: `planning`, `source`, `markdown`, `ui`, `commit`, `report`. Paths start at the kit's root. An overlay adds a file to a moment, and `"!<path>"` removes one. `kit config --check` names a path that isn't there                                                                    |

## Presets

A preset is a set of these keys under a name. Put `preset: <name>` in your overlay, and its file merges between `kit.yml` and your overlay, so your own keys still win. Each file in [`presets/`](../presets) is a few lines:

| Preset     | Sets                                                                                                                                                                                                                                                        |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `light`    | `step_pause: plan`, `disabled_rules: [plan-critic, skills-nudge]`, `easy_read: light`: one stop per plan, no plan-critic pass, no skill nudges, fewer texts sent back as hard to read                                                                       |
| `standard` | Nothing: `kit.yml` as it is                                                                                                                                                                                                                                 |
| `strict`   | `guard_skills: true`, `sanitize_typography: true`, `claims.timeout: 240`, `weakened_checks.block: true`, `easy_read: strict`: both opt-in guards, the claim checker, a block on a skipped test or silenced linter, and more texts sent back as hard to read |

`CLAUDE_GUARD_SKILLS=1` and `CLAUDE_SANITIZE_TYPOGRAPHY=1` in your settings `env` still turn those two guards on.

## Going back a version

Pin the marketplace to a release tag and reinstall:

```sh
claude plugin marketplace remove ku5ic
claude plugin marketplace add ku5ic/claude-kit#v0.12.0
claude plugin install kit@ku5ic
```

Removing the marketplace uninstalls the kit and drops its `/plugin` options, such as `subagent_rows`, so set them again. The kit stays on that tag until you add the marketplace back without `#<tag>`.
