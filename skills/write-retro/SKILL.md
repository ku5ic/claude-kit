---
name: write-retro
description: A structured retrospective for an incident, sprint, or finished feature, its action items filed as tickets
argument-hint: "<incident timeline path, sprint label, or feature name> | <path to a prior retro>"
---

# /write-retro

Structured retrospective for an incident, sprint, or finished feature. An incident's action items become tickets, and a rerun checks whether they closed and whether the failure came back.

<!-- chat: only
In claude.ai chat, the material is what the user pasted. Print the retro in the reply, and list the action items ready to paste into a tracker.
-->

Loading this skill isn't enough. Before the step a row names, read its file.

| Before                     | Read                                                             |
| -------------------------- | ---------------------------------------------------------------- |
| Writing an incident retro  | [reference/incident-practice.md](reference/incident-practice.md) |
| Step 3, drafting the retro | [reference/templates.md](reference/templates.md)                 |

## Procedure

1. The retro type, from the arguments:
   - Incident: something broke, users were affected, and a response happened
   - Sprint or iteration: a time-boxed period of work
   - Feature or project: a shipped deliverable
2. Read what the arguments point at. An incident's timeline file comes first: its rows fill the Timeline section, and its header gives the failure signature. With no timeline, say the timeline is reconstructed.
3. Use the matching template in [reference/templates.md](reference/templates.md).

<!-- chat: skip -->

4. Git context where it helps: `git log --since=<date>` for a sprint.

## Output file

Write to the path `kit scratch-dir retro <type>-<slug>` prints.

## Action items as tickets

Ask with AskUserQuestion whether to file the action items. On yes, run the write-tickets skill's procedure with the retro as its source, one ticket per item, through its own post step and its yes. Each ticket's URL goes under its item.

## Rerun

With a prior incident retro's path, report per action item whether its ticket closed, through the tracker, and how long it's been open. Then search the monitoring connector (`skills/kit-rules/reference/tooling.md` section 4) for the retro's failure signature since the retro's date. A match means the failure came back, with the alert or error that matched. Write to a new path, never editing the old retro.

<!-- chat: end -->

## Rules

- Action items must be concrete and owned (by role, not person). "Improve monitoring" is not an action item.
- Separate observations from interpretations. "Deploy took 40 minutes" is observation. "Deploy pipeline is slow" is interpretation.
- No blame language. Describe systems and processes, not individuals ([reference/incident-practice.md](reference/incident-practice.md)).
- Distinguish lucky from systemic.
