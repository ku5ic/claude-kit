# Templates

## Incident template

```markdown
# Incident retro: <short name>

Failure signature: <alert name>, <service>, <top error message with ids and numbers stripped>

## Timeline

<Minute by minute, detection through resolution. User impact at each step.>

## What happened

<Plain language summary. Root cause vs contributing factors separated.>

## What went well

<Detection speed, response coordination, tooling that helped.>

## What went poorly

<Gaps in detection, response, communication, or tooling.>

## Lucky vs systemic

<Separate "we caught it because X was awake" from "our system detected it". Lucky is not a control.>

## Action items

<Each: description, owner by role (not name), priority, type (prevent, detect, respond, contain), and its ticket once filed.>

## Followups deferred

<Good ideas that are out of scope for this retro.>
```

## Sprint or iteration template

```markdown
# Sprint retro: <sprint label>

## What shipped

<User-visible changes. Link to tickets.>

## What did not ship and why

<Planned but deferred. Distinguish scope cuts from blockers.>

## What worked

<Practices, tools, decisions.>

## What did not work

<Friction points, recurring issues, process debt.>

## Action items for next sprint

<Small, owned, time-bounded. No wishlist items.>
```

## Feature or project template

```markdown
# Retro: <feature name>

## Outcome vs goal

<Did we deliver what was planned? Where did scope shift?>

## What we learned about the problem

<Insights about users, data, constraints that we did not know at the start.>

## What we learned about the solution

<What the design got right. What we would do differently.>

## Technical debt introduced

<Explicit debt taken to ship. Note the reason and the pay-off trigger.>

## Reusable patterns

<What can be lifted into a skill, command, or team pattern.>
```
