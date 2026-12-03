# Report fields

Per PR or alert:

| Field         | Value                                                                                                        |
| ------------- | ------------------------------------------------------------------------------------------------------------ |
| package       | package name                                                                                                 |
| ecosystem     | dependency ecosystem                                                                                         |
| scope         | runtime or development, when the host gives it                                                               |
| relationship  | direct or transitive, when the host gives it                                                                 |
| version delta | current -> fixed                                                                                             |
| bump          | patch / minor / major                                                                                        |
| severity      | from the alert (or local audit if alerts were unavailable)                                                   |
| action        | merged / held / failed checks / parent bumped / pinned / manual PR opened / no fix available / left for user |

- If alerts were unavailable, state the severity source and name `<repo>`.
- End with "Still open, needs you", listing:
  - every major bump held
  - every PR that failed checks
  - every PR the host reports as neither mergeable nor conflicted
  - every open alert with no PR
  - if Phase 5 ran, every transitive pin applied (so the debt is visible)
