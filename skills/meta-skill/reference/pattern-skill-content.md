# Pattern skill content

What an entry in a pattern skill holds. Pattern skills are every `*-patterns` skill, and engineering-fundamentals. A line the model already follows unprompted is paid for on every load and changes no output.

## Admission

Classify each entry by its text as written, before anything is added to it. It stays only when it states one of these. A kind counts only when the entry's own words state it, so a failure the reader has to infer admits nothing.

| Kind            | The entry states                                                                |
| --------------- | ------------------------------------------------------------------------------- |
| Recent change   | a version change, deprecation, removal, or replacement inside the window        |
| Changed default | a default that changed inside the window                                        |
| Silent failure  | a failure that raises no error, such as wrong data, a no-op, or a passing check |
| Kit choice      | a threshold, or one of several valid options, that the kit fixes                |

- The window is the stack's supported releases, plus its last two majors when it versions by semver majors. The skill's Version notes name the supported releases.
- A version older than the window admits nothing.
- A mistake a linter reports in its default rule set is left to the linter, and its entry goes.
- An entry that fails every kind is deleted. Git keeps it, so no Legacy block holds it.
- A reference file left with no entries is deleted, along with its Before | Read row.
- Classify first, then cut, then shape what stays. A clause added while shaping never admits the entry it was added to.

## Entry shape

- The rule, naming the construct as it appears in code, and its severity from the report-format skill.
- The failure the reader would observe, in one clause. A kit choice has none.
- A wrong/right fence, only when the trap is a code shape the rule's words don't show. At most five lines a side.
- `Enforced by`, naming the linter rule or compiler flag that reports the mistake when the default rule set leaves it off, so a project can turn it on. With none, the field is left out.

## Default version line

SKILL.md's default-version line names the version and the primary source by its title, such as "Go 1.27, per the Go release notes". It carries no URL, since the URLs stay in the skill's sources file.
