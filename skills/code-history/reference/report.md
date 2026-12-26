# Report shape

```markdown
# <Component>: how we got here

Component: [path](link). Raw descriptions in `digest.md`.

---

## TL;DR

- **Result:** <what shapes today's code>
- **Decide:** <the promise still open that matters most, and who to ask, or `none`>
- **Risks:** <the class of bug that keeps coming back>
- **Numbers:** <N> commits, <M> PRs, <first month> to <last month>

---

## Timeline

### <year>: <one-word theme>

- **<Mon>.** <what changed, one line>. [#123](link)

---

## Bugs that keep coming back

- **<class>.** <PR links>

---

## Promised, never done

- <quote of the promise>. [#123](link)

---

## Who to ask

- **[handle](link)**: <what they know> (<commit count>)

---

## The story

<5 to 8 short paragraphs, 2 to 3 sentences each, past tense, like a history lesson: why it was born, what reshaped it, what it's still carrying, where it stands today.>

---

## Caveats

- <empty descriptions, gaps, decision log result>
```

## Writing rules

- Every person named is an inline link too, besides the files, PRs, and docs Readability covers.
- People link to their profile on the code host or to the path's commit history filtered by author. Handles, not guessed full names.
- Readability follows `skills/kit-rules/reference/output.md` section 1 and the report-format skill's Readability section.
- Every claim about why something changed cites its PR. A PR with no stated reason gets what its diff shows and no why (`skills/kit-rules/reference/evidence.md` section 1).
- "The story" is the last content section before Caveats, and introduces no fact missing from the sections above.
