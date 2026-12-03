# Pattern skill research

How `/meta-skill` and `/meta-refresh` research a stack for a pattern skill. Each skill gets three `kit:researcher` runs, one per brief, started in one message. The researcher refuses a scope it isn't given, so each prompt names the stack, today's date, and exactly what to verify.

## Briefs

| Brief    | Asks for                                                                                                                                                                                                                                               |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Releases | Every release in the last 3 years with its date. Each change, deprecation, removal, and default change in the release notes, with its URL. Each version claim in the skill, verified or contradicted.                                                  |
| Docs     | Each warning and best-practice item on the stack's official docs pages, with its URL. For each existing Trap and Practice entry, listed by file:line, its source or "no source".                                                                       |
| Tools    | For each linter and formatter named in the skill, its `sources.md`, and its "Left to linters" list: its default rule set, and for each entry the rule that reports it, saying whether that rule is on by default. Correctness and security rules only. |

- A new stack has no skill yet, so its prompts drop the skill's entries and claims, and the Tools brief names the linters and formatters the stack's own docs name.
- For engineering-fundamentals, the Docs brief asks for the authoritative works behind each entry, such as the source of a metric's definition. The Releases brief is skipped.

## Collecting the reports

- Each prompt asks for the full list, not a digest, and says to hand it back unchanged when the size hook sends it back, since every item feeds the coverage checklist. A list cut off is resumed with `SendMessage` to the same researcher until it's done.
- The researcher has no Write tool, so each report is saved to the run's raw folder as `<skill>-<brief>.md` as it arrives. On each hand-back notification, append its newest hand-back from the transcript at the `output_file` path the Agent call returned, never retyped, so a resumed researcher's earlier part stays: `jq -rs '[.[] | select(.type=="assistant") | .message.content[]? | select(.type=="tool_use" and .name=="SubagentHandback") | .input.message] | last' <output_file> >> <report>`.
- Then read the saved report against the hand-backs you received. It holds every one, in order, word for word. A part missing or cut short is copied again before the report is used.
- A claim with no URL is dropped. A page that answers 403 or 404 is named, and its items are marked "could not verify".
- Before an added entry is drafted, its decisive quote is found on its page with `curl -s <url> | rg -F '<quote>'`, since the researcher's fetch can paraphrase. A quote not found keeps the entry out of the draft, and the coverage file lists its item as "could not verify".
- When sources conflict, the vendor's docs win, and the report names both.
