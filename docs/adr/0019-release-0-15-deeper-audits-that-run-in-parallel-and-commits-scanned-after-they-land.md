# 19. Release 0.15: deeper audits that run in parallel, and commits scanned after they land

Date: 2026-12-22

## Status

Accepted

Amends [2. Release 0.1: a Go binary of hooks around Claude Code's built-ins](0002-release-0-1-a-go-binary-of-hooks-around-claude-code-s-built-ins.md)

Amends [17. Release 0.14.2: review findings proved before they're reported](0017-release-0-14-2-review-findings-proved-before-they-re-reported.md)

Amends [11. Release 0.12: one skill per procedure, each detecting its stack and citing its practice](0011-release-0-12-one-skill-per-procedure-each-detecting-its-stack-and-citing-its-practice.md)

Amends [1. Record one architecture decision per release](0001-record-one-architecture-decision-per-release.md)

Amends [12. Release 0.12.1: mods for what the kit draws](0012-release-0-12-1-mods-for-what-the-kit-draws.md)

Amends [10. Release 0.11: no release eval](0010-release-0-11-no-release-eval.md)

Amends [18. Release 0.14.3: a reason in every kit rule](0018-release-0-14-3-a-reason-in-every-kit-rule.md)

Amends [15. Release 0.14: rules that survive a compaction, and a closed retro loop](0015-release-0-14-rules-that-survive-a-compaction-and-a-closed-retro-loop.md)

Amends [13. Release 0.13: kit rules outrank harness defaults, and the guards' holes closed](0013-release-0-13-kit-rules-outrank-harness-defaults-and-the-guards-holes-closed.md)

Amends [16. Release 0.14.1: sized fan-out and uncapped findings](0016-release-0-14-1-sized-fan-out-and-uncapped-findings.md)

## Context

Sources are the commits of release 0.15.0, each named where it's used, and the author's decisions while planning it.

- The commit guard scanned for secrets before the command ran, so it had to predict what a commit would hold. `git add && git commit`, `commit -am`, a later `git add`, and a commit made below the repo's top each slipped past it (`c0d51cb4`, `0daee0f0`, `6b156b71`).
- `SECURITY.md` listed tools that print a stored credential, deletes the code host can't undo, and uninstalling the plugin as open gaps (`8f4b2c76`). Package runners such as `npx` and `uvx` fetched and ran any package unchecked (`99a6ca01`).
- `/audit-security` took only a file, a directory, or the repo, checked five topics, and left a diff to Claude Code's built-in `/security-review` (`04712e44`). ADR 2 has the kit's skills cover only what no built-in does, so no kit check ran on a branch before its PR.
- security-patterns had no cross-language rule for command injection, traversal, deserialization, XXE, ReDoS, weak randomness, or code that calls a model (`a6445005`).
- The author asked for the audit to run before any change reaches a PR, and to cover every security risk an engineer answers for.
- An audit report didn't say which files nobody read, so a half-read target looked clean (`6be2fbe9`). A finding was doubted only by the agent that raised it, and one the user had rejected came back on the next run (`276fbc65`).
- Two audits started at once each tried to fill the agent limit, so agents were refused (`bed418d9`).
- Audits depended on Claude noticing copied code and misused tokens (`0400e76b`, `da707145`). They left an `oklch()` pair unmeasured (`f84cc5b5`) and missed a cycle through three modules (`8b05ee61`). The CI audit stopped on a repo without `.github/workflows` (`773051a5`), and the infra audit missed a privileged pod (`e172acce`).
- Audits of this branch found commands that ran, and files that were read or sent, with no prompt. zsh runs the command in `=(...)`, which an allowed `kit` call could hold (`5a9f5326`). A repo's own `.git/config` could start a program through `kit read git` (`79ff3685`), and a committed `.env` could reach the model that classifies checks (`c486e460`).
- The bash guard followed one guess at the folder a command runs in, and one value for each variable (`9dc6916c`, `a8128f90`). Each fix to that opened another hole, and ten reviews in a row brought 38 findings (`3ccfed68`).
- A hook that outlasts its timeout lets the command through (`c8b7a4b2`).
- ADR 1 says ADRs are never amended, yet ADRs 12 to 15, 17, and 18 amend earlier ones. ADR 15 was marked superseded though ADR 16 keeps most of it, and `kit adrs` lists only accepted ones (`go/internal/adr/adr.go`), so ADR 15's standing decisions went unseen.
- The kit had nothing for the time before a user knows what they want (`598a61f6`). Claude had never started 34 of the kit's 50 commands by itself (`6a9b1545`).
- An agent with no model of its own ran on the session's (`308423a4`). An auditor spent 31% of its tool output on rule files, most of them for work it never does (`33ff5038`). The tester and the debugger each ran once in a month (`f5092c31`).
- One start hook had no room for all three rule skills, so the rules gate refused most subagents' first call (`eae1decb`).
- Nothing checked whether a new rule changed what Claude does (`c0ea0591`), and finished plans piled up in `.claude/plans` (`dec4665a`).
- Claude looked up by hand what one command can answer. It ran several searches to learn who uses a file (`2679bafa`), read a whole plan to find one step (`703c3e6f`), and grepped transcripts for an earlier decision (`1e613586`).
- Word limits cut facts and left texts as dense as before (`d7172de4`). Nothing told a writer which parts lose a reader, or which facts a rewrite dropped (`90d487ef`).
- None of the seven plans in this repo opened with what to decide (`cb6e6d7a`). Each report template had its own top, so a missing decision or risk didn't show (`1d683e64`).
- A word target cut a long chat reply that's all facts and passed a short packed one (`de00c016`). Claude Code already has a setting for length, the output style, and the kit's own text fought it (`7be92d35`).
- Only reports had rules for a reader who skims (`a75be78a`), and the kit banned headings in text for other people (`4f348dc4`).
- The note to check every claim came only with a user's message. It was far behind by the time Claude wrote a plan or a report, and an agent never got it (`afa89a5d`).
- No command covered an article (`3a8fa594`), and none helped write a new command (`eb4f87f9`).
- A `/config` row could set only a top-level key of `kit.yml` (`1251667b`). Turning off one habit, such as the plan critic, took an overlay edit or a whole preset (`806e786a`).
- Sessions loaded a rule skill and then opened none of its rule files, 398 times of 403 for engineering-fundamentals (`a656a7c2`). Three habits made up 93% of slop hits, and 28 of the 40 rules on slop-patterns' page never came up (`dbf64228`).

## Decision

- The commit guard scans every commit a command made, after it lands, found through the reflog (`c7fa5571`), merges and resolved rebases included (`c6e05dd7`, `4e52ff8f`).
- The bash guard blocks commands that print a stored credential, and asks before a code host delete, before switching the kit off (`8f4b2c76`), and before a runner fetches a package the project doesn't install (`99a6ca01`). Three follow-ups closed spellings that got past these guards (`a7984e02`, `4795ef7f`, `fa3d0921`).
- The import check covers Rust and Dart from their manifests, and Python and Ruby against the registry (`c597f996`, `6eee0969`).
- `/audit-security branch` reviews the commits since the base and the uncommitted changes. It runs semgrep and a CVE scan when installed, and folds in the infra and CI audits (`04712e44`). The kit now owns security review of a branch, which amends ADR 2's rule that the kit's skills cover only what no built-in does. `/code-deep-review`'s Security pass runs the same procedure.
- Every plan ends with `/audit-security branch` beside `/code-review` (`2e30f0c1`), which amends ADR 17's plan end. The rule is prose in `skills/kit-rules/reference/verify.md`, not a hook, because the author wanted no new block. That departs from ADR 2's "hooks over prose". An audit run at plan end lists its runtime checks without asking.
- security-patterns covers the sinks above and six LLM and agent risks, cites the OWASP Top 10 for LLM Applications 2026, and its rules no longer name a language's APIs (`a6445005`). `semgrep` and `osv-scanner` join `kit.yml`'s tools list (`f5b80a6f`).
- `/audit-all` runs several audits of one target from one agent queue. Each audit keeps its own skill and its own report, and an index joins them (`bed418d9`). ADR 11 removed `/audit <kind>`, and that stands. This amends it only in adding a skill that runs the others.
- Every audit but `/audit-verify` lists what it didn't read and starts from the last report's rejected findings (`6be2fbe9`). A second agent then tries to disprove each failure and warning (`276fbc65`).
- What a tool can measure, the kit measures. `kit code-graph files` ranks files by complexity and churn (`d2872c3f`), `kit code-graph deps` lists import cycles of any length (`8b05ee61`), `kit contrast` reads `hsl()`, `oklch()`, and see-through colors (`f84cc5b5`), and `kit tokens` lists design tokens and their misuse (`da707145`). `/audit-security` writes a row for each endpoint with its access checks (`f84e768a`).
- `zizmor`, `trivy`, and `jscpd` join the tools list (`0400e76b`). Each runs only when installed, and a hit is a candidate until someone reads the code. The CI audit covers GitLab CI and composite actions (`773051a5`), and the infra audit covers Kubernetes and Helm (`e172acce`).
- The bash guard checks a command in every folder it can tell the shell may be in, and with every value it can tell a variable may hold (`9dc6916c`, `a8128f90`, `06fd4902`). It follows wrappers, loops, functions, `find`, `xargs`, and `sh -c` (`4e215108`, `d211f383`, `787ac900`, `f5f70e1b`). A test compares its answers with real bash and zsh on random scripts (`17f1a253`).
- A protected file is known by any name that reaches it, through a link or in another letter case on macOS (`57cd72a9`, `03c57b3b`). The rules cover more commands that write files (`5bbce719`) and the startup files of shells other than zsh and bash (`840d30bb`).
- The guard asks about a command over 200 KB (`c8b7a4b2`), and about one it's still reading after 60 seconds (`fd83d583`).
- When the guard knows it can't read a part that matters, it asks. That covers a command's name (`94b48dd8`), a folder (`a6a010a2`), a possible flag to git (`2e53dcb4`), and a diff or an archive (`fb45d876`). A name, flag, or folder the command spells out through a variable is read, and gets the plain form's verdict.
- What `find -exec`, `xargs`, `fd -x`, or `parallel` runs can ask too, not only block (`3b7d2ea7`). This amends ADR 18, where the author wanted no new prompt for it. The author reversed that so a stranger can trust the plugin.
- These ask as well: deleting a startup file or a file in `.git/` (`71327635`), staging a credential through a wildcard or a list (`e6321629`), adding a package the kit can't look up (`0241f965`), skipping some hooks (`dce45ba6`), and searching a folder that holds a credential further down (`ab6caa4f`).
- The guard aims at commands Claude would plausibly write, not at ones built to hide from it. The author decided this after automatic reviews kept finding forms in each fix. `SECURITY.md` says so, and points to Claude Code's sandbox for the rest.
- A commit the user turned down asks again, whatever an earlier message approved (`ed9e7872`, `fde89d8b`, `c76651a6`).
- The kit's own diffs, scans, and snapshots run no program a repo's config names, apart from Git LFS's and git-crypt's own filters (`7fe048b5`, `4ad38fc3`, `cc98c1cb`). `kit read git` and `kit git-base` follow the same rule (`79ff3685`, `9b81ff81`).
- Formatters and fixers run only on files in the session's own repo and its linked worktrees (`1055c4f1`). A check that would hand a file name to a shell as code is skipped (`fbee2c84`, `833fa2c9`).
- The model that classifies checks gets no credential file (`c486e460`). It may propose only a few shapes of command, each running a tool the project names or its language's own toolchain (`92961634`).
- Every prompt repeats the rule to attack a security change before calling it done (`3ccfed68`), because the rule read once at session start didn't hold.
- A rejected finding comes back when the file that disproved it changes (`874ff740`).
- A later ADR that changes part of an earlier one amends it, with a link in both. One that replaces everything supersedes it. This amends ADR 1's "ADRs are never amended", and ADR 15 is accepted again, amended by ADR 16.
- Throwaway files go to the session's scratchpad, outside the repo, and `.claude/scratch` holds only what a skill or agent writes for the user (`skills/kit-rules/reference/tooling.md`).
- A `~` that names a folder the guard can't read asks first (`333d0002`), and a snapshot holds only a keyed hash of a file the repo's own filter covers, so `kit gates reset --restore` can't put that file back (`7a05cf84`).
- The session mod has no `userConfig` switch, because it downloads the binary when an install left none, and hooks fail open without it (`mods/session/index.ts`). This amends ADR 12's switch for each mod.
- `/brainstorm` thinks a change over with the user before any plan, one question a reply, and keeps a short notes file (`598a61f6`). It starts only when the user asks.
- `kit:refuter` tries to disprove audit findings (`31262d8b`). `kit:implementer` builds a settled plan step and never commits (`2c07cc7f`). The tester and the debugger are gone (`f5092c31`).
- Each agent's file sets the model for its usual task, and the effort for every model but Haiku. The caller passes both when the task is another kind (`308423a4`).
- Two hooks load the rule skills at a new session, a `/clear`, a compaction, and a subagent's start (`eae1decb`). This amends ADR 15, under which a compaction denied the next call until the rules loaded again. A pattern skill still has to load again.
- A `kit:` agent is told to read only the rule files its own definition names (`33ff5038`, `e8ece2b4`). This amends ADR 18, under which every reference file is read when its skill loads. The main session and any other agent now read each file before the work its row names (`8919e022`).
- The slop and engineering rules arrive as notes, each the text of a rule file, sent when the work it covers begins (`a656a7c2`). There are six moments: planning, the first source, Markdown, or UI file, a staged change or a diff, and a report's path (`015de0ed`, `fcb0e983`). A note comes once per session and per agent, and again after a compaction or a resume. The author approved `rule_notes` in `kit.d/skills.yml` as a new key.
- A note holds 3,000 characters at most, held by a test (`a656a7c2`). The engineering limits split to fit. Those on a function or a file go with the source note, and those on structure go with the planning one (`015de0ed`).
- No hint names a skill the notes cover, and `disabled_rules: [skills-nudge]` turns off hints and notes together (`8919e022`). A trial decided it, with the numbers in `docs/rules.md`. The engineering notes did as well as loading the skill at the start. The slop notes showed no effect, and the author kept them until real sessions are measured.
- A pattern skill's description has no topics, and all of them share a budget of 5,000 characters (`b8213955`). A framework has no file type of its own, so its description names its files and its language skill.
- Session start prints `hooks/commands.md`, a table of moments and the command for each (`6a9b1545`). In a trial, the right command came first in 15 of 15 runs with the table and 10 of 15 without.
- Four commands give Claude one short answer each. `kit about` sums up a file (`2679bafa`), `kit plan` prints a plan's next open step (`703c3e6f`), `kit sessions` searches past sessions (`1e613586`), and `kit draft` checks a text before a hook does (`d87b350d`). None is made for one language or framework. An import now finds its file by the names a project's files and configs declare (`02d8c61d`, `b5cbe83c`, `2866e8c7`).
- Trials decided how Claude learns of the commands and two rules, with the numbers in `docs/rules.md`. A second table at session start names a command for each question (`d4892d56`), and the right one came first in 15 of 15 runs with it and 0 of 15 without. Claude changes text with Edit, never a script (`a2ee0e0a`), which 10 of 10 runs did with the rule and 5 of 10 without. Every commit takes one form (`97bd64c0`). Both rules also have a line in kit-rules' SKILL.md, because some trial runs never opened the files that own them.
- A change to a rule or a procedure skill that comes out of `/meta-improve` is tried before it ships, five runs with it and five without (`c0ea0591`). A rule the model already follows is dropped. This amends ADR 10's "a rule change isn't measured by a suite" for that one change. No eval suite runs at release, as ADR 10 decided.
- The output style decides how long a reply is, and the kit decides only its format (`7be92d35`). The word target on a reply and its `/config` row are gone (`9125543b`). This amends ADR 13, under which every prompt stated a reply ceiling.
- No file has a word budget either (`ed08e657`), because agents sent most reports again unchanged and the ones they cut lost facts (`docs/rules.md`). `reply_length`, `reply_slack`, `reply_limits`, and `size_budgets` leave `kit.yml` with no replacement.
- A commit body runs about two lines, not 30 words, and `/code-history`'s story has no word limit (`7be92d35`). This amends ADR 16, which kept both limits.
- One set of rules for a reader who skims covers every text, in `skills/kit-rules/reference/output.md` (`a75be78a`). Text for other people may use headings once it runs past a few sentences (`4f348dc4`).
- The note to check every claim also comes when plan mode starts, when Claude asks where to save a report, and when an agent starts (`afa89a5d`). It says what a source looks like (`51b997b8`).
- A skill's reference files are opened with Read, never through Bash, which cuts a long output (`d1461f7a`).
- Every plan and report opens with four labels, Result, Decide, Risks, and Numbers (`1d683e64`, `187da5e8`). A part with nothing to say holds `none`. This amends ADR 16's one bullet for each thing the reader must act on. A label still has no ceiling.
- A plan, a report in scratch, or a post that's hard to read goes back to Claude once (`590f7e0b`). `go/internal/compress` holds the limits on sentences, blocks, lists, and headings (`d7172de4`). An agent's hand-back isn't read, because the user never reads it.
- A rewrite that lost a number, a path, a `file:line`, a link, or a code span goes back once more (`0674825a`). A plan or report may name the fact under "Left out" instead. The text then goes through, so a wrong flag costs two rounds at most.
- `kit compress` runs the same check by hand and compares two versions of a text (`90d487ef`). `/unslop` rewrites with it, and lists each fact it left out (`3911a893`). Docs are checked only by hand, by the author's choice. The PR and ticket skills run `kit draft post` on a draft before the user approves it (`skills/pr-publish/SKILL.md`), because the hook would otherwise send back approved text.
- The next prompt names what was hard to read in the last reply (`de00c016`), more than 300 words with no heading included (`19bb2a9d`). A line that is only bold counts as a heading, in every text the check reads.
- `/write-article` drafts an article on any topic (`3a8fa594`). It interviews the author twice, before and after the research, and the author is the only reviewer (`6ee4a471`). `/meta-command` writes a new command for the kit, and holds the list of every place one is wired in (`eb4f87f9`).
- `easy_read` sets how strict the reading check is, or turns it off (`4de7a488`). The check runs in hooks, because a mod's own switch only turns a mod on or off.
- The ways of working the author picked are rows in `/config` (`806e786a`), 25 in all (`9125543b`). This amends ADR 13, under which five settings were rows. A preset sets the start, and any row changes one thing on top of it.
- A safety rule gets no row, by the author's choice. `Rows` in `go/internal/config/rows.go` names each rule a row may switch, and a test holds a second list of them (`806e786a`).
- A row merges last and reads what the preset and the overlay set. So `on` undoes an earlier `off`, and no rule is listed twice (`1251667b`). No new `kit.yml` key was needed.
- Claims in plans, reports, posts, and chat each have a row (`dea7a5b7`). `chat` is now a kind in `claims.only` (`1d3cc51f`). This amends ADR 18, whose `claims.only` never reached the chat check.
- Turning a rule off stops that rule and nothing else (`452100d0`). With `weaken` off, a lost assertion or a rewritten snapshot no longer asks (`b85456a5`). AI tells in chat got their own rule, `chat-slop` (`695d6d57`).
- The `kit_stats` row is gone, so `/kit-stats` is always there (`28802d4c`). This amends ADR 12's switch for each mod. The two reply length rows are gone too (`769b54c5`, `9125543b`), which amends ADR 13's five settings.
- The subagent rows keep their switch. While they're drawn, a subagent's tool call can't move to the background and shows no live output (`docs/cli.md`).
- A row's description has 35 words at most, held by a test, and its details are in `docs/configuration.md` (`28fba832`).
- The lexicon blocks more phrases that published sources name, each tried on docs people wrote in 2021 (`8b7f53bf`). Waste words such as "in order to" count only toward the reading check, when several pile up. The author approved `easy_read`, `slop.waste`, and `connectors.raw_fields` as new keys. The last names a post's fields the check passes over, such as a query.
- The daily cleanup deletes a project's finished plan 14 days after its last change (`dec4665a`). It keeps a plan with an open box, one git tracks, one an open plan names, and every plan outside a git repo. It leaves `~/.claude/plans` alone, since every project shares it.

## Consequences

- A secret in a commit is caught however the command staged it. The scan runs after the commit, so the secret is already in local history when the block fires.
- Commands that print tokens are blocked, and deletes on the code host prompt, even in a session that meant to run them.
- Every plan's end runs one more audit, after `/code-review`.
- Nothing enforces the plan-end audit. A session that skips it is caught only by review.
- `kit doctor` reports semgrep, osv-scanner, zizmor, trivy, and jscpd as missing on every machine without them.
- An audit split across agents starts more of them, to disprove its findings. A target small enough to run unsplit skips that step.
- Kubernetes and Helm have no pattern skill, so the infra audit checks them against one public policy and says so.
- The kit's own git calls turn `core.fsmonitor` off, because a repo's config can point it at a program (`55b56681`). A repo that relies on git's file monitor gets no speedup from it in the kit.
- A file edited in another repo than the session's gets no formatting.
- The guard still reads the command line, not what runs. The forms it misses are in `SECURITY.md`, Known gaps.
- Listing the accepted ADRs shows a decision a later one changed, so a reader follows its "Amended by" link to learn what holds.
- A finished plan goes without a prompt, and git can't bring back one it never tracked.
- A file under a repo's own git filter that already had uncommitted changes gets no edit check after a Bash command (`84937980`). An Edit of the file is still checked.
- A trial takes ten runs, each capped at $0.50 (`skills/meta-improve/reference/proposals.md`).
- A hard-to-read text costs one more round, and a second when its rewrite lost a fact (`0674825a`). On a new plan that comes after the plan-critic round (`590f7e0b`).
- `kit stats` counts the texts resent unchanged (`0674825a`), so a limit set too tight shows.
- The comparison knows a number by its value, so one of two equal numbers can go unseen (`5f243d60`).
- A `reply_length`, `reply_slack`, or `kit_stats` choice saved in `/config` stops applying, with no warning, because the kit reads only the options `plugin.json` declares (`go/internal/config/options.go`). An overlay that still sets one of the four removed keys gets a warning for each (`ed08e657`, `9125543b`).
- Replies may get longer, because nothing in the kit counts their words. A shorter output style is the fix, not a number in the kit (`7be92d35`).
- An overlay whose `claims.only` leaves out `chat` no longer has chat references checked (`1d3cc51f`).
- `/config` opens only in the terminal ([settings](https://code.claude.com/docs/en/settings.md)), so the VS Code chat panel and the desktop app still need the overlay.
- A session and an agent each start about 2,600 tokens smaller than with both skills loaded (`8919e022`).
- A source file that a shell command writes, with none opened before it, gets no note, because the hook looks only at what a command reads (`go/cmd/kit/hook.go`).
- With `guard_skills` on, the skills gate still asks for engineering-fundamentals before an edit, so the hints name it beside its note (`docs/guards.md`).
- The descriptions' budget is nearly spent, so a new pattern skill needs a higher cap or shorter neighbors (`go/e2e/kit_repo_test.go`).
