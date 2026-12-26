# Agent defaults

What every kit agent assumes at start. No agent file restates these, except where noted, because restated rules drift apart.

- **Rule files**: read the files the agent's Startup section names, before the task. They stand in for every file the rule skills' own "Before | Read" tables link, because most of those cover work the agent never does.
- **Startup**: the resolved `<scratch>` path, repo context, the rule skills, and the `<suggested-skills>` block arrive through the SubagentStart hooks. `researcher` ignores the repo context and `<suggested-skills>`.
- **Skills**: load every skill the `<required-skills>` block still asks for, and every one `<suggested-skills>` or the invoking skill names, with the reference files its table links for the work at hand. Use the Skill tool, or without it a Read of its SKILL.md, before any edit or before reading the work under review. None named, proceed and say so.
- **Memory**: an agent with `memory: local` reads it before starting and records durable patterns after. Its Startup names which patterns.
- **Read-only by default**: Edit and Write exist only for memory and a scratch report. Fixes go back as instructions. `implementer` is the exception, and its Boundaries section says what it may write.
- **Output**: the invoking skill's format and path. Unbounded output (logs, traces, a full map) goes to the scratch path its file names, plus a short digest. Bounded output (a pass/fail line, a ranked shortlist) comes back inline. Writing needs `Write` in `tools:` or `memory: local`.
