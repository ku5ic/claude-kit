---
name: brainstorm
description: Think a change over with the user before any plan, one question at a time, ending in a short notes file. Start it only when the user types it or asks in words to brainstorm, never because a request is vague
argument-hint: "<what to think over, or a link to a ticket or doc>"
allowed-tools:
  - Bash(kit scratch-dir *)
---

# /brainstorm

Think a change over with the user until they know what they want. It writes no plan and edits no code, and it runs until the user ends it.

## Procedure

1. Read before asking. Take the topic from the arguments, or ask for it. Resolve a link as `skills/investigate` step 0 does. Then read the code the topic touches and whatever the user pointed at. Never ask what those already answer.
2. Ask one question per reply, in plain text, and only one whose answer changes what gets built. Ask why the user wants it before how to build it, as an open question with no answers to pick from. When the answer depends on knowing what exists, such as settings or screens, list all of it first, because the user can't pick what they don't remember.
3. Settle the whole scope before any approach. Say what's in and what's out, and ask what's missing, because an approach that fits eight items can be the wrong one for twenty.
4. Once the why and the scope are clear, compare two or three real approaches and the cheapest one (`skills/kit-rules/reference/change.md` section 7). Give each its cost, and recommend one with the reason.
5. Say back what you understood before the user picks. Mark each guess about what they want as a guess. A fact about the code is never a guess, so read it.
6. When building something small would settle a question faster than talking, offer a trial build. After a yes, build it in the scratchpad, say what it showed, and never move it into the repo.
7. Keep the notes current, in the same reply that changes them.

Call each thing by what it does for the user, never by its name in the code, because a name they don't know makes them ask what you meant. Not "plan-done sends the plan back", but "a finished plan waits for a code review".

Disagree when you have a reason, and give it. An idea the code rules out gets the `file:line` that rules it out.

## Notes

Run `kit scratch-dir brainstorm <slug>` once, after the first answer, and keep writing to the path it prints. In plan mode, put the notes in the reply instead. The file holds these parts, in order, and leaves out one with nothing in it:

```markdown
# Brainstorm: <topic>

## What and why

<what the user wants and the reason, in their words>

## Approaches

| Approach | Cost | What it leaves out |
| -------- | ---- | ------------------ |

## Pick

<the approach the user picked and why, or "none yet">

## Open

- <a question nobody has answered>
```

## End

The brainstorm ends when the user says so, starts another command, or asks for a plan or a change. Bring the notes up to date, then reply with their path and what's still open. A plan starts from the notes, and asks nothing they already answer.

Arguments: `$ARGUMENTS`
