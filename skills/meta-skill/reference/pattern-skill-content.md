# Pattern skill content

What an entry in a pattern skill holds. Pattern skills are every `*-patterns` skill outside the `exempt` list in `go/e2e/kit_repo_test.go`, and engineering-fundamentals. A line the model already follows unprompted is paid for on every load and changes no output.

## Admission

Classify each entry by its text as written, before anything is added to it. It stays only when it states one of these. A kind counts only when the entry's own words state it, so a failure the reader has to infer admits nothing.

| Kind            | The entry states                                                                |
| --------------- | ------------------------------------------------------------------------------- |
| Recent change   | a version change, deprecation, removal, or replacement inside the window        |
| Changed default | a default that changed inside the window                                        |
| Silent failure  | a failure that raises no error, such as wrong data, a no-op, or a passing check |
| Kit choice      | a threshold, or one of several valid options, that the kit fixes                |

- The window is the stack's supported releases, plus its last two majors when it versions by semver majors. The skill's Version notes record the supported releases, which `/meta-refresh` takes from its research.
- A version older than the window admits nothing.
- A mistake a linter reports in its default rule set is left to the linter, and its entry goes.
- An entry that fails every kind is deleted. Git keeps it, so no Legacy block holds it.
- Classify first, then cut, then shape what stays. A clause added while shaping never admits the entry it was added to.

## Files

Every pattern skill has the same files, each holding one kind.

| File                         | Holds                                                  |
| ---------------------------- | ------------------------------------------------------ |
| `SKILL.md`                   | the frontmatter, the version line, the reference table |
| `reference/upgrades.md`      | recent changes and changed defaults, one row each      |
| `reference/anti-patterns.md` | silent failures, one entry each                        |
| `reference/choices.md`       | kit choices, one entry each                            |

- A `reference/<area>.md` holds an area with its own Before | Read trigger, such as one test framework in test-patterns, and uses the same layouts. Nothing else gets a file of its own.
- A file with no entries is left out, or deleted, along with its Before | Read row.

## Entry shape

An entry in `anti-patterns.md`, or a silent failure in an area file:

````markdown
## `<the construct as it appears in code>`

`<failure|warning|info>`. <The rule.> <The failure the reader would observe, in one clause.>

```<lang>
<wrong, then right, at most five lines each>
```

Enforced by: `<linter rule>`, off by default.
````

- The severity comes from the report-format skill.
- The fence appears only when the trap is a code shape the rule's words don't show.
- `Enforced by` names the linter rule or compiler flag that reports the mistake when the default rule set leaves it off, so a project can turn it on. With none, the line is left out.

An entry in `choices.md`, or a kit choice in an area file:

```markdown
## <the choice, naming the option or the threshold>

`<failure|warning|info>`. <The option the kit fixes, and the one it rules out.>
```

A row in `upgrades.md`, newest version first:

```markdown
| Since | Change                                             | Do instead          |
| ----- | -------------------------------------------------- | ------------------- |
| <ver> | <what changed, or the old default and the new one> | <what to write now> |
```

## Default version line

SKILL.md's default-version line names the version and the primary source by its title, such as "Go 1.27, per the Go release notes". It carries no URL, since the URLs stay in the skill's sources file.
