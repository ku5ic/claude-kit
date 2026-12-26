# Tooling

Which CLI to reach for, how to call the bin scripts, where temporary files go, and how to find the code host and connectors.

## 1. Reach for the CLI first

- Take a factual question (how big, what secrets, how fast, what's in this JSON) to a CLI before any file read, because a CLI answer costs fewer tokens and doesn't drift. An interpretive one (is this correct, does this design hold) gets read and reasoned about.
- Leave a tool the `<tooling>` block's `missing:` line names unused. Skip a step that needs it, name the step and the tool in the report or reply, and run the rest of the task, because stopping on one missing tool gives the user nothing.

| Question | Tool | Over |
| --- | --- | --- |
| Locate code by text | `rg` | grep, find -name, Read walks |
| Locate code by shape (AST) | `ast-grep` | rg, when structure is the question |
| Find files/paths | `fd` | find |
| Repo size, language breakdown | `tokei` | reading files to estimate |
| Complexity per file | `scc` | reading files to judge |
| Secrets, quick | `gitleaks` | manual grep |
| Secrets, deep history | `trufflehog git file://.` | gitleaks |
| Security flaws in code, by rule | `semgrep` | reading every file for sinks |
| Known CVEs in lockfiles | `osv-scanner` | the code host's alerts alone |
| Security flaws in a GitHub workflow | `zizmor --offline` | reading YAML by eye |
| Misconfigured infra files | `trivy config` | reading each file for a missing setting |
| Copied blocks of code | `jscpd` | noticing them while reading |
| Timing a perf claim | `hyperfine` | opinion |
| JSON | `jq`, or `gron` to grep flat paths | substring matching |
| YAML/TOML | `yq` | manual parsing |
| CSV/TSV | `qsv` | ad-hoc awk |
| Who imports a file | `kit blast-radius <file> [symbol]` | `rg`, without `ast-grep` or for a language it can't scan |
| Fixup commits from staged hunks | `git absorb` | rebase -i + fixup |
| Validate a GitHub Actions workflow | `actionlint` | reading YAML by eye |
| Check a Mermaid diagram renders | `mmdc` | reading the fence by eye |
| A PR, issue, or API call | the host's CLI (section 4) | fetching the host's pages |
| Diff that ignores reformatting | `difft` | `git diff -w` |
| Read or create an ADR | `adr` | listing `docs/adr` by hand |

### Budget

A reference a loaded skill's "Before | Read" table links is outside this budget. Read it whole, because the skill's advice is written on top of it.

- Open that reference with the Read tool, never `cat`, `head`, or `sed`, because Bash cuts a long output to its first 2 KB.
- When any output says it was cut, read the missing part before relying on it, because the cut part may hold the rule or fact that decides.

The caps below hold for everything else, because the option with fewer tokens wins.

- Cap `git log` at `-20` unless a wider window is justified.
- Read a file over 500 lines by line range.
- Once located, read the matched section, not the whole file.
- Re-read a file already read this session only after an edit changed it.
- Give a diff a path filter, `git diff <base>..HEAD -- <path>`.
- Reference a scratch artifact by path, never inlined.
- Skip the dirs the `<repo-context>` block's `skip-dirs:` line names, for any glob, grep, or read.

## 2. Call kit by bare name

- Call the plugin's tools as `kit <subcommand>` (`kit scratch-dir`, `kit git-base`, `kit blast-radius`), never by path or through `bash`, because permissions are written against the bare command.

## 3. Scratch

Two folders keep the project tree clean, because a stray file pollutes git status and risks a commit. Scratch is what `kit scratch-dir` prints, the `scratch:` line of `<repo-context>`, and it holds what a skill or agent writes for the user. The scratchpad is the session folder the system prompt names, else one `mktemp -d` makes, and it holds everything else.

| Directory | Holds | Tracked? |
| --- | --- | --- |
| The scratchpad | Throwaway work: POCs, probes, one-off scripts, builds, logs, downloads, screenshots, worktrees | Outside the repo |
| `.claude/scratch/` | A skill's or agent's report, its raw folder, and a draft | No, gitignored |
| `.claude/plans/` | Plan files, when the `plansDirectory` setting points here | No, gitignored |
| `.claude/tasks/` | Handover plans a person is meant to read, written by hand | Yes |

- Write a temporary file (a preview, test artifact, POC, debug file, download, screenshot, log) to the scratchpad, never to scratch or an ad hoc path under `~/.claude/`, because scratch is for what a person reads.
- Pass the scratchpad's absolute path to a command that writes a file (`curl -o <scratchpad>/<name>`, a tool's `out_dir`, `> <scratchpad>/<name>.log`), because its default is the current folder.
- Read a web page or doc with WebFetch, or search it with `curl ... | rg`. Never save it to disk to read.
- After a download, or after a subagent with Bash returns, run `git status --short`. Move a file you didn't mean to create to the scratchpad, or flag it first.
- In a subagent prompt that may write files, name the scratchpad for temporary files and the path `kit scratch-dir <kind> <slug>` prints for its report, because the scratchpad can be cleared, and the user needs the report after that.
- In plan mode, put a report where the harness allows, because Claude Code lets an agent write only the plan file. The reply names that path.
- Write a structured artifact (a report, review, or audit) to the path `kit scratch-dir <kind> <slug>` prints. Name a plan `plan-<task-slug>.md` in the folder `plansDirectory` points to, else Claude Code's default `~/.claude/plans/`, slug capped at four words, because people browse that folder by eye.

## 4. Code host and connectors

Detect each of these, because a skill that names one host fails silently elsewhere.

- The code host is the host part of `git remote get-url origin`.
  - `github.com`, or a host `gh auth status` lists: `gh`.
  - `gitlab.com`, or a host `glab auth status` lists, with `glab` on PATH: `glab`.
  - Anything else, or the CLI missing: the host's MCP connector, found as below. None, say so and work from git alone.
- Find a tracker, chat, monitoring, docs, or design tool by ToolSearch on its kind and verb (`issue create`, `send message`, `query logs`). One match: use it. Several: ask which. None: say so.
- A URL names its service by its domain. Resolve it the same way.
