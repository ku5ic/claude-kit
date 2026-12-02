# Chat replies and subagent reports

Length and shape are `skills/kit-rules/reference/output.md` section 0. The phrases a rule blocks are in SKILL.md, What blocks; this covers the ones no rule sees.

<!-- chat: skip -->

A chat reply can't be blocked: Claude Code shows it before any hook can see it. The Stop hook scans it and the next prompt carries a correction. A subagent's report is scanned before the parent reads it and sent back once.

<!-- chat: end -->

| Tell                                                               | Rule           | Instead                             |
| ------------------------------------------------------------------ | -------------- | ----------------------------------- |
| Clerk tone: "I've carefully reviewed", apologies for inconvenience | none, judgment | What was checked and what it showed |
| Hedging disclaimers about what isn't documented, then a guess      | none, judgment | Check it, or cut it                 |

A claim you couldn't check is cut, not hedged: `skills/kit-rules/reference/evidence.md` section 1.
