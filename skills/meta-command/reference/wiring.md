# Wiring a command in

Every place outside its own folder that a new command touches. Go through each row, and say why when one doesn't apply. The last column says what fails when a row is missed. "Nothing" means only this table catches it.

## Every command

| Place | What to add | What catches a miss |
| --- | --- | --- |
| `docs/commands.md` | A row in its family's table | `go/e2e/kit_repo_test.go` |
| `README.md`, Commands | One more in its family's Count, and the For column when the family now does something new | Nothing |
| `sources.md` in its folder | The pages behind its practice, in the format `/meta-refresh` keeps | `go/e2e/kit_repo_test.go` |
| `CLAUDE.md`, One source of truth | A row, when the command owns a rule or a procedure other files will point to | Nothing |

A command with no outside practice has no `sources.md`. Its name goes in the `unversioned` list of `go/e2e/kit_repo_test.go` instead.

## When it applies

| When the command | Place | What catches a miss |
| --- | --- | --- |
| Writes a file by `kit scratch-dir <kind>` | The kind, in `go/internal/hooks/scratchreport.go`: `toppedReports` for a report with the short top, else `checkedReports`, or `uncheckedReports` when it makes no claims | `go/internal/hooks/claims_test.go`, `go/e2e/kit_repo_test.go` |
| Should start unasked at a moment the user wouldn't name it | A row in `hooks/commands.md`, unless it posts or only the user starts it. The file stays under 200 words | Nothing for a missing row |
| Posts, merges, or files something | The `left` list in `go/e2e/kit_repo_test.go`, which keeps it out of `hooks/commands.md` | Nothing |
| Works on pasted text alone | `kit.yml` `chat_bundle:`, and the count of `write-*` commands in `docs/chat.md` | `kit bundle chat --check` for the text, nothing for the count |
| Is an `audit-*` | The table in `skills/audit-all/SKILL.md` | `go/e2e/kit_repo_test.go` |
| Runs a CLI tool | Its name in that tool's row of `docs/dependencies.md` | Nothing for a missing name |
| Has a name outside the five prefixes | `isProcedure` in `go/e2e/kit_repo_test.go`, and the list in `skills/kit-rules/reference/workflow.md` section 3 | Nothing |

The release's ADR names a new command at the end of the release, by the rules in the project's `CLAUDE.md`.
