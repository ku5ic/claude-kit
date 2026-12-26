# claude-kit

Working on the kit itself. Build, test, and release steps live in CONTRIBUTING.md; this file holds only what that doesn't.

## One source of truth

Every behavior the kit applies everywhere has exactly one owner, listed below. Before adding or changing guidance, find its owner here. Change it there, or nowhere. Every other file links to the owner or says nothing about the topic. It never restates, paraphrases, or reminds. The hooks' own reminders are the exception, because a rule said once fades in a long session.

- Data and mechanics belong to code: `kit.yml` and the `kit` binary. Prose never re-describes what a subcommand does.
- `kit.yml` stays small enough for a person to read. Data another file already holds is derived from that file, and a new key needs the author's yes first.
- When two files disagree, the owner wins and the other file is fixed.
- A topic missing from this table gets a row before it gets text anywhere else.

| Topic | Owner |
| --- | --- |
| What a text cuts, its shape, clear sentences, where output goes, code-block tags, external-communication tone, review comment shape | `skills/kit-rules/reference/output.md` |
| Evidence, no labels, never invent, stop after three failed fixes | `skills/kit-rules/reference/evidence.md` |
| Minimal change, precedent, blast radius, dead code, comments, which tool changes text, abstractions, simplification criteria, less code | `skills/kit-rules/reference/change.md` |
| Which pattern a size, spread, or repetition signal calls for | `skills/engineering-fundamentals/reference/design-patterns.md` |
| Function size, nesting, branch, and file size thresholds | `skills/engineering-fundamentals/reference/metric-thresholds.md` |
| Coupling, import cycle, layering, cohesion, step size, and co-change thresholds | `skills/engineering-fundamentals/reference/design-integrity.md` |
| Trust boundaries, I/O calls, side effects, and error context in code | `skills/engineering-fundamentals/reference/boundaries.md` |
| Done and verification | `skills/kit-rules/reference/verify.md` |
| Git and commit policy, side effects, shell mechanics, plans and the step pause, ask vs proceed, AskUserQuestion, review findings, which skills are procedure skills | `skills/kit-rules/reference/workflow.md` |
| Subagent use, and the model and effort per task | `skills/kit-rules/reference/subagents.md` |
| What every kit agent assumes at start | `skills/kit-rules/reference/agent-defaults.md`; which rule files it reads, the Startup section of its `agents/*.md` |
| CLI choice, read budget, calling bin scripts, scratch and plan location, code host and connector detection | `skills/kit-rules/reference/tooling.md` |
| Artifact naming and path | `kit scratch-dir` |
| How a brainstorm runs, what its notes hold, and when it ends | `skills/brainstorm/SKILL.md` |
| Resolving a linked ticket or doc before work starts | `skills/investigate` step 0 |
| Report shape and severity | `skills/report-format` |
| How an audit runs, from its target to its reply | `skills/report-format`, Run |
| An audit's runtime checks: which are offered, the ask, and running them | `skills/report-format`, Runtime checks |
| Which of an audit's findings are disproved before its report, what `rejected.md` holds, and when a rejected finding stays out of a later run | `skills/report-format`, Refute and Earlier report |
| How one finding is disproved, and what each answer means | `agents/refuter.md` |
| Test design | `skills/test-patterns` |
| A reference skill's shape: sources in `sources.md`, description and size budget | `go/e2e/kit_repo_test.go`; keeping `sources.md` current is `skills/meta-refresh/SKILL.md` |
| Red-green-refactor cycle | `skills/engineering-fundamentals/reference/writing-code.md`, Adding behavior or fixing a bug |
| Guard lists, skill maps, deny lists and flags, gate env and timeout, `on_edit` formatting, the CLI tools list, the AI-tell lexicon and its tiers | `kit.yml` and its `kit.d/` topic files |
| Which sessions are a project's, and searching what they said and ran | `go/internal/sessions` |
| What a plan's steps are, which is next, and which plan counts as finished | `go/internal/planfile`; `kit plan` only prints it |
| When the daily cleanup deletes a scratch file or a finished plan | `go/internal/rotate` |
| When a plan stops for review | `kit.yml` `step_pause:`, its lines in `go/internal/hooks/plan.go` |
| Presets: which keys each sets, and where they merge | `presets/*.yml`, merged by `go/internal/config` |
| Which rows `/config` shows, their order with the overlay, and each row's description | `.claude-plugin/plugin.json` `userConfig`, layered by `go/internal/config` |
| Which rule, key, or kind of text a `/config` switch turns on or off | `Rows` in `go/internal/config/rows.go` |
| Which checks, fixers, hooks, and package managers a project has | its own configs, read by `go/internal/sources`; gap-fill (`go/internal/gapfill`) for what they leave open |
| What runs at each checkpoint: full gate, Stop, per edit, commit message | `go/internal/enforce` |
| Languages a project uses, and its subprojects | the manifests `go/internal/sources` reads (`Languages`, `Anchors`) |
| Where a tool's binary comes from, and when PATH is allowed | `go/internal/resolve` |
| What `kit doctor` checks, and which states it calls a problem | `go/internal/doctor` |
| Which git and code-host calls `kit read` runs, and which it refuses as able to write | `go/internal/vcsread` |
| How task bodies and CI steps are read | `go/internal/classify` |
| Finding AI tells in text, and the `unslop: allow` marker | `go/internal/slop` |
| What an AI tell is and how to rewrite one, in prose and in UI | `skills/slop-patterns` |
| What makes a text hard to read, its limits, a short top's labels, and which facts a rewrite dropped | `go/internal/compress` |
| When a hard-to-read text is sent back | `go/internal/hooks/compress.go`; which scratch reports need a short top, `toppedReports` in `go/internal/hooks/scratchreport.go` |
| Which plan, scratch report, or post a tool call sends, for every check on it | `go/internal/hooks/sending.go` |
| An AI tool's attribution in git or GitHub text | `go/internal/attribution`, its patterns in `kit.d/guards.yml` `attribution:` |
| What edit weakens a check: a skipped or focused test, a silenced linter, lost assertions | `go/internal/weaken`, its patterns in `kit.d/guards.yml` `weakened_checks:` |
| A package an add verb or a new import names that may not exist | `go/internal/pkgcheck`, its registry lookups in `kit.d/guards.yml` `package_lookups:` |
| A design token a UI edit uses that the project never defines, and contrast ratios | `go/internal/design` |
| A repo's design tokens, with their uses, duplicates, undefined names, and the values written out that a token holds | `go/internal/design/report.go`; what each row means for an audit, `skills/audit-tokens/reference/audit-checks.md` |
| Telling an MCP tool that writes from one that only reads | `go/internal/connector`, its verbs in `kit.d/guards.yml` `connectors:` |
| Checking a plan's, subagent report's, or post's claims against the session's evidence and tools before they're presented, and the note a main-session scratch report gets instead | When: `go/internal/hooks/claims.go`. How: `agents/claim-checker.md`. The hook's own run, and its no-model reference pass: `go/internal/claims` |
| Which skill references get read before work: each skill's "Before \| Read" table | The table and its preamble; for a required or suggested skill, also `ReadReferences` in `go/internal/stackctx` |
| Which rule files arrive as a note, and at which moment | `kit.d/skills.yml` `rule_notes:`. The moments: `go/internal/config/rulenotes.go`. When one starts, and sending its note: `go/internal/hooks/rulenotes.go`, with `go/internal/bashguard/moments.go` for a shell command |
| Whether a plan's or a gatherer report's `file:line` citations exist | When: `go/internal/hooks/citations.go`. How: `go/internal/cite` |
| Measuring the kit: rule fires, shadow blocks, and each claim-checker flag kept or dropped, in `claims.jsonl` | Logging: `go/internal/hooks/claimsledger.go`. Scoring and the report: `go/internal/stats` |
| What the hooks would say of a draft before it's sent | The hooks; `go/internal/draft` runs them dry |
| What a gatherer is asked, and when a plan step asks it | `skills/investigate`, "Gatherer questions" |
| Which skills and rules the claude.ai chat bundle carries | `kit.yml` `chat_bundle:` |
| How the chat bundle is built from them | `go/internal/chatbundle` |
| Brand assets: the source SVGs, and how the PNGs are rendered from them | `CONTRIBUTING.md`, Brand assets |
| Mods: where they live and how they're wired into the plugin | `mods/index.ts` |
| Which binary the launcher runs, and what downloads it | `bin/kit`; the mod that has it downloaded at load, `mods/session/index.ts` |
| Precedence of kit rules over default, mode, and built-in skill instructions | `mods/precedence`, main thread only; its reply-format and step-pause clauses also stay in `skills/kit-rules/reference/output.md` and `workflow.md`, which hold them when the mod is off |
| The evidence behind each rule's reason, for people (the model never loads it); the reason itself is in the rule | `docs/rules.md` |
| What the kit does and how it works, for people; the code wins on any disagreement | `README.md`, `docs/guards.md`, `docs/checks.md`, `docs/configuration.md`, `docs/commands.md`, `docs/skills.md`, `docs/cli.md`, `docs/dependencies.md`, `docs/adding-a-stack.md`, `docs/chat.md` (ADR 0009, ADR 0011) |
| Known gaps in the guards, why each stays open, and how to report a new one | `SECURITY.md`; what a guard covers is `docs/guards.md` |
| Where a project keeps its ADRs, which are accepted, and which files each cites | `go/internal/adr` |
| Why an architecture decision was made, and what replaced it | `docs/adr/` |
| The sections of this repo's PR description | `.github/pull_request_template.md` |
| What a bug report or an idea asks for, and where a vulnerability goes instead | `.github/ISSUE_TEMPLATE/` |
| A skill's `model:`, `effort:`, and `context: fork` pins, a pattern skill's file shape, what its entries hold, and how its stack is researched, and a procedure skill's `reference/` | `skills/meta-skill/SKILL.md`; the file shape and entries, `skills/meta-skill/reference/pattern-skill-content.md`; the research, `skills/meta-skill/reference/pattern-research.md`; the frontmatter checks are `go/e2e/kit_repo_test.go` |
| How a new command is written, the parts of its SKILL.md, and every place it's wired in | `skills/meta-command/SKILL.md`; the parts, `skills/meta-command/reference/command-shape.md`; the places, `skills/meta-command/reference/wiring.md` |
| Which command Claude starts at which moment, unasked, and which one answers a question about a file, a past session, or a plan | `hooks/commands.md`, printed at session start by `go/internal/hooks/context.go`; a command that posts, or that only the user starts, stays out |
| How a rule or a procedure skill is tried before it ships | `skills/meta-improve/reference/proposals.md`, Try it |
| Which wording fits which failure | `skills/meta-skill/reference/skill-authoring.md` |
| How a skill, command, or agent is audited as text | `skills/audit-skills/SKILL.md`; its criteria, `skills/meta-skill/reference/skill-authoring.md`, `skills/meta-skill/reference/pattern-skill-content.md`, and `skills/meta-prompt/reference/prompt-practice.md` |
| The steps to add a language to the kit | `.claude/skills/add-language/SKILL.md`; whether each language `kit code-graph` scans is in the slop guard and the skill map, `go/e2e/kit_repo_test.go`; a framework's, `skills/meta-skill/SKILL.md` |
| What a compaction keeps | `go/internal/hooks/compactnote.go` |
| Release and version-bump policy, and a release split into a stack | `CONTRIBUTING.md`, Pull requests and releases |
| Mermaid syntax, config, and files whose charts a viewer renders at once | `skills/mermaid-patterns` |
| zsh quoting traps in a one-off command | `skills/bash-patterns/reference/quoting.md` |
| A `pr-*` draft's header, and its check before the user reads it | `skills/pr-publish/SKILL.md`, Draft header and Draft check |
| Where the architecture model lives, and its fingerprint | `go/internal/codegraph`, `kit.yml` `architecture_dir:`; its layout, `skills/code-visual/SKILL.md` |
| What kind a file is, and its lines, complexity, commits, and fix commits | `go/internal/codegraph/files.go`; the ranking's limits, `skills/code-visual/reference/hotspots.md` |
| Which files import or use a given file, in every language, and which tests reach it | `go/internal/codegraph` `Importers` and `Reach`; `kit blast-radius` and `kit about` only print them |
| What `kit about` says of one file, and how many rows of each list | `go/internal/about` |
| Personal register and typography | the user's own `~/.claude/CLAUDE.md`, never the kit |

Skills and agents carry procedure and stack knowledge only. When one needs a rule above, it cites `skills/kit-rules/reference/<file>.md` instead of restating it.

## Run the checkout's kit

In this repo, call `bin/kit`, never bare `kit`; CONTRIBUTING.md, Set up, says why and what `KIT_DEV=1` does. This overrides `skills/kit-rules/reference/tooling.md` section 2 here only.

## Rules are live

A session reads the rules from the plugin root it runs from, when it loads the kit-rules skill. A session running this checkout picks up a rule edit at its next load, so finish a rules change in one sitting.

A skill edited this session runs from the copy loaded before the edit, so its proof run Reads the SKILL.md from disk and fills in `$ARGUMENTS` by hand. Its `allowed-tools` don't apply in that run.

## Hook changes

Before applying a review finding to a hook, say what the user sees when it fires. If the answer is more blocks, ask first.

## Architecture decisions

- An ADR records an architecture decision or a change in what the kit does for its user. A fix, a tuning, a refactor, or a follow-up to a recent decision gets no ADR, and its commit body says why.
- While the kit is pre-1.0, a release gets one ADR for all its behavior changes, written at the end of the release, never one per change.
- A release ADR that changes part of an earlier one amends it: `adr link 0019- Amends 0012- "Amended by"`. One that replaces everything the earlier one decided supersedes it. Give the full number with its dash, because `adr` matches any part of a file name.
- Before changing something an ADR in `docs/adr/` decided, read it. A change that contradicts it goes in the release's ADR, which amends or supersedes the old one, in the same change.
- Create one with `VISUAL=true adr new <title>` (`-s <n>` to supersede, once per ADR), then fill it in with Edit, so the write hooks run.
- An accepted ADR changes only in its status line, which `adr` writes.
- Every sentence traces to a commit, a PR body, the README, or the code. Name the source in the Context.
- The `Date:` line is the day the decision landed on main: the merge of the PR it names, else the commit that made it. `adr new` writes today's date; replace it when the decision is older.
