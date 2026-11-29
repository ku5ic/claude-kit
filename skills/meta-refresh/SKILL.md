---
name: meta-refresh
description: Check reference skills against current releases and update their guidance
argument-hint: "<skill name(s)>, --all, or blank to pick from the stale list"
---

# /meta-refresh

Check reference skills against the current language or framework release and update their guidance, keeping a capped history of prior versions.

## What this maintains

Reference skills are every skill with a `sources.md`; `go/e2e/kit_repo_test.go` says which must have one. Each keeps its sources in `skills/<name>/sources.md`, which nothing links and only this procedure reads. There, per file, a References list, a Claims list naming each claim's source, and under `## SKILL.md` the Version notes this skill owns:

```markdown
### Version notes

Checked: <YYYY-MM-DD> against <source URL>

- <version> (<release date>): <what changed for the guidance in this skill>
- <older version>: ...
```

Retention: at most 3 version entries, newest first. A pattern that changed moves into a collapsed `<details><summary>Legacy (<version>)</summary>` block at the end of the reference file it came from, one short paragraph, at most 2 legacy blocks per file. Anything older is deleted with a one-line note "Older guidance removed <date>; see git history." Git holds the rest.

## Procedure

1. Scope. The arguments are: $ARGUMENTS
   - Skill names: refresh those.
   - `--all`: every reference skill.
   - Blank: list every reference skill with its `Checked:` date (or "never"), oldest first, and ask which to refresh via AskUserQuestion (multi-select, at most 5 unless the user picks `--all`).
2. Read each selected skill's SKILL.md, every file under its `reference/`, and its `sources.md`. Extract: the claimed current version (intro lines and Version notes), every version-specific claim ("since 3.4", "renamed in 16", "deprecated"), and the `sources.md` URLs. For a pattern skill, as `skills/meta-skill/reference/pattern-skill-content.md` defines it, also note each entry's admission kind from its text as written, before any edit. The window and the linter cut wait for step 3's answers.
3. Research, never from memory. For each skill dispatch one researcher agent (Agent tool, subagent_type: kit:researcher, same message for up to 3 at a time) with: the library or framework name, the `sources.md` URLs, the claimed current version, and the list of version-specific claims. Ask it to return, with a source for each:
   - Latest stable version and its release date; latest LTS if the ecosystem has one; the supported releases.
   - Each claim: verified / contradicted (with the current wording) / could not verify.
   - New deprecations or renames since the claimed version.
   - New official best-practice guidance that changes what this skill recommends. Official docs and release notes only; blog posts do not count.
   - For a pattern skill, per entry step 2 admitted: the failure it causes, when a source states one, and the linter rule that reports it, saying whether the linter's default rule set has it on.
   - For a pattern skill, the title of the stack's primary source for its releases.

   slop-patterns has no release, so its brief differs. Ask for the Wikipedia page's current revision and its era word lists, papers since the `Checked:` date that measure LLM word or construction frequency, and vendor or community lists as weaker evidence. For each lexicon word or rule, the answer is confirmed, contradicted, or no longer cited.

   Then probe before adding. A candidate word or rule goes into `kit.d/slop.yml` `slop:` only if it stays quiet on human text. Run `kit slop` with the candidate as a tier 2 rule in a `CLAUDE_CONFIG_DIR` overlay against pre-2022 human prose: GOROOT `src` comments and a repo checked out at a commit before 2022-11. Record its hit count in the Version notes entry. A word with more than a handful of human hits stays out, whatever its source.

4. Classify each skill:
   - `current`: version matches, no contradicted claims. Update only the `Checked:` line.
   - `version bump`: newer release, no guidance change. Add a Version notes entry; update the intro's default-version line.
   - `guidance changed`: at least one contradicted claim or new deprecation. Apply step 5.
   - `could not verify`: researcher had no source. Change nothing; report it.

   A pattern skill is also `below standard` when an entry fails Admission once step 3 is in: no kind in step 2, a version outside the supported releases, or a mistake a default-on linter rule reports. A kept entry that lacks the entry shape counts too. Apply step 5, then its last bullet.

5. Apply guidance changes, one reference file at a time:
   - Replace the outdated pattern with the current one where it lives.
   - Move the old pattern to a collapsed `<details><summary>Legacy (<version>)</summary>` block at the end of that file, one paragraph stating what changed and when it still applies (projects pinned to the old major).
   - Enforce the caps from "What this maintains". Prune oldest first.
   - Add the Version notes entry naming the source URL from step 3 and the supported releases. A changed claim's source goes in its file's Claims list in `sources.md`, never inline.
   - Do not touch guidance the research did not contradict. Do not delete a reference file. Do not reword for style.
   - A `below standard` skill drops the bullet above and the smallest-edit rule. Cut and shape it by `skills/meta-skill/reference/pattern-skill-content.md`, with step 3's failures, linter rules, and source title. Only a source from step 3 goes into a failure clause.
6. Report. Write the path `kit scratch-dir refresh` prints, in the report-format skill's format (load it first):
   - TL;DR: skills checked, per-classification counts.
   - One finding per `guidance changed` skill: severity `warning`, what changed, files edited, source.
   - One finding per `version bump`: severity `info`.
   - One finding per `below standard` skill: severity `warning`, the entries cut and the entries shaped, by file.
   - "Needs a runtime check": every `could not verify` item with what a manual check needs.

## Generated data

`go/internal/codegraph/pystdlib.go` comes from `sys.stdlib_module_names`. When a python-patterns refresh moves its default Python version, regenerate it from the repo root with that version's interpreter in place of `python3`:

```bash
python3 -c 'import sys; print("// Code generated from sys.stdlib_module_names on Python %d.%d. DO NOT EDIT.\n\npackage codegraph\n\n// pythonStdlib is every standard-library module name, lowercased: an\n// import of one is external unless the main root holds it.\nvar pythonStdlib = map[string]bool{" % sys.version_info[:2]); [print("\t\"%s\": true," % m) for m in sorted({m.lower() for m in sys.stdlib_module_names})]; print("}")' > go/internal/codegraph/pystdlib.go && gofmt -w go/internal/codegraph/pystdlib.go
```

## Rules

- A claim the researcher could not source stays as it was. "Could not verify" is a valid outcome; a confident edit from training memory is not (`skills/kit-rules/reference/evidence.md`).
- Every Version notes entry cites its source. An entry without one is a defect.
- Prefer the smallest edit that makes the guidance true. Rewriting a reference file is out of scope; propose it in the report instead. A `below standard` skill is the exception (step 5).
- A skill in `unversioned` in `go/e2e/kit_repo_test.go` holds no version-dependent content and keeps no `sources.md`. Refresh it only when named explicitly.
- Stop after the report. Do not commit.

## Stop conditions

- Researcher agent unavailable (no network): stop and say so.
- If a skill has no `sources.md` URLs and the researcher finds no primary source, report it as unverifiable and move on.
- More than 5 skills selected without `--all`: ask before continuing.
