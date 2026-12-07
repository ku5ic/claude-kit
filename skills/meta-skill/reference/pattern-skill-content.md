# Pattern skill content

Contents: admission, sources, what stays out, files, layouts, the entry shape, version lines, and size.

What a pattern skill holds and how its files are laid out. Pattern skills are every `*-patterns` skill outside the `exempt` and `owners` lists in `go/e2e/kit_repo_test.go`. engineering-fundamentals and test-patterns are outside the standard, since their topic files own rows in CLAUDE.md's table.

A pattern skill holds what a reviewer of its stack must remember on every edit. Knowing a rule isn't applying it, so an entry stays whether or not the model already knows it.

## Admission

Every entry is one of these four kinds.

| Kind     | What it is                                                                                                                                          | File                                |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| Change   | A version, deprecation, removal, or default change from the last 3 years of releases by date, or older while it still causes a silent failure today | `upgrades.md`                       |
| Trap     | A silent failure, dangerous API, or security gotcha a reviewer flags                                                                                | `anti-patterns.md`, or an area file |
| Practice | An official best practice from the stack's own docs, or a kit choice marked "Kit choice"                                                            | `practices.md`, or an area file     |
| Tool     | A linter or formatter, its default rule set, and the rules worth turning on                                                                         | `tooling.md`                        |

- The 3 years count back from today by release date. A project pinned to an older release still gets the rows at or below its version.
- A Trap a linter reports stays and names its rule, unless Out cuts it.
- A kit choice is a threshold, or one of several valid options, that the kit fixes.

## Sources

Each entry has a Claim in the skill's `sources.md`: a URL, or for a kit choice, the kit rule file or commit that set it.

## Out

A cut cites its reason and the check that shows it.

| Reason                                                                                  | Check                                                                 |
| --------------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| A style, naming, or design opinion with no primary source                               | Its Claim has no URL                                                  |
| A Change older than the window that causes no silent failure today                      | Its release date                                                      |
| An entry its own source contradicts                                                     | The source's sentence, quoted                                         |
| A duplicate                                                                             | The heading of the entry it repeats                                   |
| A Trap whose linter rule is on by default and turned on by the stack's project template | The template's config file, such as `create-next-app`'s ESLint config |
| An entry that is none of the four kinds and can't be rewritten as one                   | The Admission table                                                   |

- A research item a reviewer of the stack wouldn't flag, such as an addition with no older pattern to replace, a port, or an internal or performance change, gets no entry.
- An entry whose source can't be fetched stays as it was, its Claim marked "could not verify". A source that failed to load never cuts an entry.

Nothing else is cut, and the model already knowing an entry is never a reason. A cut removes or repoints every line in the skill that names the cut entry.

## Files

| File                         | Holds                                                        |
| ---------------------------- | ------------------------------------------------------------ |
| `SKILL.md`                   | the frontmatter, the version lines, the Before \| Read table |
| `reference/upgrades.md`      | Changes                                                      |
| `reference/anti-patterns.md` | Traps                                                        |
| `reference/practices.md`     | Practices, the kit's own choices marked                      |
| `reference/tooling.md`       | Tools                                                        |
| `reference/<area>.md`        | Traps and Practices for one kind of file                     |

- The four standard files exist in every pattern skill, each with a Before | Read row. One with no entries says "None for this stack."
- An area file exists only when its trigger names a kind of file of its own: one the framework names or places, such as `models.py`, `admin.py`, migrations, tests, templates, or `app/` routes, even when the main trigger's globs also match it. A topic, such as error handling, is no kind of file. An entry that applies only to those files lives there, and every other entry goes in a standard file.
- A file whose content fits no standard file is allowed when its first line says why.
- Each entry lives in exactly one file.

## Layouts

A Trap or Practice:

````markdown
## `<the construct as it appears in code>`

`<failure|warning|info>`. <The rule.> <Its failure, or for a Practice its reason, in one clause.>

```<lang>
<wrong, then right, at most five lines each>
```

Enforced by: `<tool>` `<rule>`, <on|off> by default.
````

- The severity comes from the report-format skill.
- A kit choice puts "Kit choice." after the severity, then the option the kit fixes and the one it rules out.
- The fence appears only when the code shape is the point.
- `Enforced by` names the rule that reports the entry, on or off by default. With no such rule, the line goes.

A row in `upgrades.md`, newest version first. A changed pattern needs no Legacy block, since the row's version says when each form applies.

```markdown
| Since | Change                                             | Do instead          |
| ----- | -------------------------------------------------- | ------------------- |
| <ver> | <what changed, or the old default and the new one> | <what to write now> |
```

A row in `tooling.md`. A rule worth turning on is an off-by-default correctness or security rule that reports a Trap the skill holds.

```markdown
| Tool   | Default rule set               | Rules to turn on    | Runs in                              |
| ------ | ------------------------------ | ------------------- | ------------------------------------ |
| <name> | <the set it runs unconfigured> | <each rule by name> | <the command or config that runs it> |
```

## Version lines

SKILL.md's default-version line names the version and the primary source by its title, such as "Go 1.27, per the Go release notes". It carries no URL, since the URLs stay in `sources.md`.

The next line says how the project's version gates the rows, such as "A row applies when the `go` directive is at least its version."

## Size

`skill-authoring.md` and the e2e budget.
