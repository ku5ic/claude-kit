# Reply practice

- A reviewer who didn't understand the code is a signal about the code. Clarify the code first, else add a code comment, and reply only to point at the change. It goes in "Fixes to make".
- Disagree with the reasoning and the tradeoff, then ask whether the reviewer weighs it differently. Never open with a refusal.
- On style, the project's style guide decides. Where it's silent, match the surrounding code.
- "Later" is rarely done. A deferral names the issue already filed for it, never a promise to file one.

## Deciding the answer

For each comment, once investigated:

- **Confirmed defect**: agree, state what you verified (file/function), describe the fix in one or two lines. Don't paste a full patch.
- **Style nit**: check for conflicting local precedent first (sibling files, project conventions in CLAUDE.md or loaded pattern skills). Agreeing blindly when it contradicts existing local pattern is a failure mode: name the conflict and let the user pick, don't silently comply or silently refuse.
- **Incorrect premise**: push back with the evidence that contradicts the claim, per `skills/kit-rules/reference/workflow.md` section 4.
- **Design/architecture question** ("why did you do X"): answer with the actual reasoning found in the code, tests, or related hooks. If the separation was accidental rather than intentional, say so; don't invent a rationale after the fact.
- **Genuine open question**: say what you found, say what's still unresolved, and end with a specific decision the user needs to make.
