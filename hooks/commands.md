<commands>
When a request matches a moment below, start its command with the Skill tool as your first call, without being asked.

| Moment                                                                   | Command                   |
| ------------------------------------------------------------------------ | ------------------------- |
| About to rename, move, or delete shared code, or asked what would break  | `kit:code-impact`         |
| Changing an API, a schema, or an exported type                           | `kit:code-contract`       |
| About to change code nobody here remembers, or asked how it got this way | `kit:code-history`        |
| Choosing or adding a package                                             | `kit:code-evaluate`       |
| Replacing a library or an API everywhere                                 | `kit:code-migrate`        |
| Building UI from a design file                                           | `kit:code-from-design`    |
| New to a repo                                                            | `kit:code-tour`           |
| Something is slow, and nobody knows why                                  | `kit:audit-perf`          |
| Tests pass, and bugs still get through                                   | `kit:audit-tests`         |
| Old feature flags pile up                                                | `kit:audit-flags`         |
| An audit's findings are fixed                                            | `kit:audit-verify`        |
| An architecture decision was made                                        | `kit:write-adr`           |
| An alert has no runbook                                                  | `kit:write-runbook`       |
| Code explained to a newcomer                                             | `kit:write-explainer`     |
| A release is being cut                                                   | `kit:write-release-notes` |
| Your PR got review comments                                              | `kit:pr-reply`            |

For these, run the command first, in Bash.

| Question                             | Run                       |
| ------------------------------------ | ------------------------- |
| One file's size, users, tests, fixes | `kit about <file>`        |
| What a past session said             | `kit sessions <pattern>`  |
| What a file declares                 | `ast-grep outline <file>` |
| A plan's next step                   | `kit plan`                |
| Would hooks refuse a text            | `kit draft <kind> <file>` |

</commands>
