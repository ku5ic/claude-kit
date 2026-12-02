---
name: meta-refresh
description: Check reference skills against current releases and update their guidance
argument-hint: "<skill name(s)>, --all, or blank to pick from the stale list"
---

# /meta-refresh

Check reference skills against the current language or framework release and update their guidance, keeping a capped history of prior versions.

How a skill is written is `/meta-skill`'s and, for its prompts, `/meta-prompt`'s, and `/audit-skills` reports where a skill breaks them. Run the audit, and apply the findings the user picks, before a refresh, except a finding whose Fix is `/meta-refresh`.

## What this maintains

Reference skills are every skill with a `sources.md`; `go/e2e/kit_repo_test.go` says which must have one. Each keeps its sources in `skills/<name>/sources.md`, which nothing links. This procedure keeps it current, and `/meta-skill` and `/audit-skills` read its Claims. There, per file, a References list, a Claims list naming each claim's source, and under `## SKILL.md` the Version notes this skill owns:

```markdown
### Version notes

Checked: <YYYY-MM-DD> against <source URL>

- <version> (<release date>): <what changed for the guidance in this skill>
- <older version>: ...
```

Retention: at most 3 version entries, newest first. For every reference skill but a pattern skill, a pattern that changed moves into a collapsed `<details><summary>Legacy (<version>)</summary>` block at the end of the reference file it came from, one short paragraph, at most 2 legacy blocks per file. Anything older is deleted with a one-line note "Older guidance removed <date>; see git history." Git holds the rest.

Loading this skill isn't enough. Before the step a row names, read its file.

| Before                                                          | Read                                                       |
| --------------------------------------------------------------- | ---------------------------------------------------------- |
| A python-patterns refresh that moves its default Python version | [reference/generated-data.md](reference/generated-data.md) |

## Procedure

1. Scope. The arguments are: $ARGUMENTS
   - Skill names: refresh those.
   - `--all`: every reference skill.
   - Blank: list every reference skill with its `Checked:` date (or "never"), oldest first, and ask which to refresh via AskUserQuestion (multi-select, at most 5 unless the user picks `--all`).

   A pattern skill, as `skills/meta-skill/reference/pattern-skill-content.md` defines it, takes Pattern skills below. Every other reference skill takes steps 2 to 6.

2. Read each selected skill's SKILL.md, every file under its `reference/`, and its `sources.md`. Extract: the claimed current version (intro lines and Version notes), every version-specific claim ("since 3.4", "renamed in 16", "deprecated"), and the `sources.md` URLs.
3. Research, never from memory. For each skill dispatch one researcher agent (Agent tool, subagent_type: kit:researcher, same message for up to 3 at a time) with: the library or framework name, the `sources.md` URLs, the claimed current version, and the list of version-specific claims. Ask it to return, with a source for each:
   - Latest stable version and its release date; latest LTS if the ecosystem has one; the supported releases.
   - Each claim: verified / contradicted (with the current wording) / could not verify.
   - New deprecations or renames since the claimed version.
   - New official best-practice guidance that changes what this skill recommends. Official docs and release notes only; blog posts do not count.

   slop-patterns has no release, so its brief differs. Ask for the Wikipedia page's current revision and its era word lists, papers since the `Checked:` date that measure LLM word or construction frequency, and vendor or community lists as weaker evidence. For each lexicon word or rule, the answer is confirmed, contradicted, or no longer cited.

   Then probe before adding. A candidate word or rule goes into `kit.d/slop.yml` `slop:` only if it stays quiet on human text. Run `kit slop` with the candidate as a tier 2 rule in a `CLAUDE_CONFIG_DIR` overlay against pre-2022 human prose: GOROOT `src` comments and a repo checked out at a commit before 2022-11. Record its hit count in the Version notes entry. A word with more than a handful of human hits stays out, whatever its source.

4. Classify each skill:
   - `current`: version matches, no contradicted claims. Update only the `Checked:` line.
   - `version bump`: newer release, no guidance change. Add a Version notes entry; update the intro's default-version line.
   - `guidance changed`: at least one contradicted claim or new deprecation. Apply step 5.
   - `could not verify`: researcher had no source. Change nothing; report it.

5. Apply guidance changes, one reference file at a time:
   - Replace the outdated pattern with the current one where it lives.
   - Move the old pattern to a collapsed `<details><summary>Legacy (<version>)</summary>` block at the end of that file, one paragraph stating what changed and when it still applies (projects pinned to the old major).
   - Enforce the caps from "What this maintains". Prune oldest first.
   - Add the Version notes entry naming the source URL from step 3 and the supported releases. A changed claim's source goes in its file's Claims list in `sources.md`, never inline.
   - Do not touch guidance the research did not contradict. Do not delete a reference file. Do not reword for style.
6. Report. Write the path `kit scratch-dir refresh` prints, in the report-format skill's format (load it first):
   - TL;DR: skills checked, per-classification counts.
   - One finding per `guidance changed` skill: severity `warning`, what changed, files edited, source.
   - One finding per `version bump`: severity `info`.
   - "Needs a runtime check": every `could not verify` item with what a manual check needs.

## Pattern skills

Brings a pattern skill to `skills/meta-skill/reference/pattern-skill-content.md` and keeps it there. Its research is `skills/meta-skill/reference/pattern-research.md`.

1. Run state. The report is the path `kit scratch-dir refresh patterns-<YYYY-MM-DD>` prints, and its raw folder is that path without `.md`. `progress.md` in the raw folder has one row per skill: its state (pending, researched, drafted, taken, rejected, or failed) and the path of each research file.
   - A `progress.md` in a `refresh-patterns-*` raw folder with a row still pending, researched, or drafted: ask via AskUserQuestion to resume that run or start fresh.
   - Starting fresh deletes the unfinished run's raw folder first, since the reports are appended to.
   - Resuming, a drafted row whose skill directory `git log` shows committed since the row was drafted is marked taken first.
   - Each batch report names the `progress.md` path, so a compaction summary carries it.
2. Batches of 2 skills, each with one researcher per brief it takes. With a running-agent limit under the batch's researcher count (`skills/kit-rules/reference/subagents.md` section 4), a batch is 1 skill. A batch starts only when `git status --short` prints nothing; otherwise stop and say so.
3. Read each skill's SKILL.md, every reference file, and `sources.md`, and list each entry with its `file:line` in `<skill>-entries.md`.
4. Research with the three briefs, one `kit:researcher` each, the batch's runs in one message. Save each report as `<skill>-<brief>.md` as it arrives. With every brief the skill takes in, the row is researched.
5. Coverage, saved as `<skill>-coverage.md`:
   - The checklist is every item the three briefs returned that the standard's Admission admits and its Out doesn't cut.
   - Each item is covered, missing, or out with its reason, before the draft and after.
   - Each existing entry is kept, moved, reshaped, or cut, with its full text before and after.
   - A cut needs a reason from the standard's Out. A source that failed to load, or "could not verify", is never one.
6. Draft in the main checkout, uncommitted, so the write hooks run on every edit:
   - Add the missing items.
   - Make the cuts Out allows.
   - Rewrite every entry, kept ones included, in the standard's Layouts form, in its kind's file.
   - Keep an area file only when its trigger names a kind of file, as the standard's Files say. A topic file's entries move to their kinds' files, and the file and its Before | Read row go.
   - Create all four standard files.
   - Give every entry its Claim in `sources.md`, and add the Version notes entry naming the Releases source. A "Left to linters" list goes.

   The row is drafted.

7. Verify. `go test ./e2e/` in `go/` passes, no item covered before is missing after, and every cut is listed with its reason. A failure stops that skill: `git restore` and `git clean` its directory and every other path its draft changed, such as `go/internal/codegraph/pystdlib.go`, and mark it failed.
8. Audit. Run `/audit-skills` on the batch's drafted skills by its procedure. Fix each finding, or defend it with the line that shows it wrong, in `<skill>-audit.md`, then run step 7's checks again. A finding whose Fix is `/meta-refresh` sends that skill back to step 6 once; a second one marks it failed, restored as in step 7.
9. Report the batch at the run's report path, in the report-format skill's format: per skill, coverage before and after, the entries cut, moved, and added with their text, each audit finding as fixed or defended, every "could not verify", and the `progress.md` path. The user takes the batch by committing it, and the rows are taken. A rejected batch is restored as in step 7, and its rows are rejected. Then the next batch.

| Failure                                    | Recovery                                                                                                |
| ------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| A researcher fails, or its list is cut off | Resume it with `SendMessage`. After a second failure the skill is marked failed, and the batch goes on. |
| Compaction mid-run                         | Resume from `progress.md`, whose path the last batch report names                                       |
| 403 or 429 from a docs site                | Its items are "could not verify", and nothing is cut for them                                           |
| Coverage drops, or a test fails            | Restore that skill as in step 7, and mark it failed                                                     |
| A source that loaded before fails now      | The entry stays as it was, marked "could not verify"                                                    |

## Rules

- A claim the researcher could not source stays as it was. "Could not verify" is a valid outcome; a confident edit from training memory is not (`skills/kit-rules/reference/evidence.md`).
- Every Version notes entry cites its source. An entry without one is a defect.
- Prefer the smallest edit that makes the guidance true. Rewriting a reference file is out of scope; propose it in the report instead. Pattern skills are the exception.
- A skill in `unversioned` in `go/e2e/kit_repo_test.go` holds no version-dependent content and keeps no `sources.md`, so it isn't a reference skill. A named one is reported as skipped.
- Stop after the report, and after each pattern skill batch report. Do not commit.

## Stop conditions

- Researcher agent unavailable (no network): stop and say so.
- If a skill has no `sources.md` URLs and the researcher finds no primary source, report it as unverifiable and move on.
- More than 5 skills selected without `--all`: ask before continuing.
