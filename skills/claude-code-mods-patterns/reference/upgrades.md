# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 2.1.348 | `ui.offer` also fires before a prompt suggestion is generated | Match `place: "toast"` to hear only toasts |
| 2.1.347 | A mod's load and reload lines stay out of the transcript; failures still show | Don't wait for a reload line as proof a mod loaded |
| 2.1.339 | A hook's time limit rises from 10 s to 40 s, and a `.catch`'s from 1 s to 15 s | Keep to the old limits while users run earlier releases |
| 2.1.339 | A mod's own code runs without a JIT, so heavy computation takes longer | Move heavy work to a child process |
| 2.1.336 | `$.process.open` holds a long-lived child process | Gate it on 2.1.336 |
| 2.1.335 | A hook can be registered with `on()` inside the `session.start` hook, from a fetch or MCP result | Register in `register` where an earlier release must work |
| 2.1.335 | A cloud session loads the mods in a repository's `.claude/skills`, where a hook that reaches out of its plugin's folder with `../` fails | Keep every path inside the plugin's folder |
| 2.1.334 | A plugin's SessionStart hook that loads after the session started now runs, so a mod on that event can hear it twice | Make a SessionStart hook safe to run twice |
| 2.1.333 | `/compact`'s output reaches `session.append` by door `compaction`, not door `command` | Match door `compaction` for compaction output |
| 2.1.333 | `$.store` and `$.fs` take compare-and-set: read a version, then write with `ifVersion` | `ifVersion` where two sessions can write one key or file |
| 2.1.326 | `{ refuse }` at `plugin.register` keeps the other mod's whole plugin out, not only the mod | Refuse only where the whole plugin should stay out |
| 2.1.323 | `claude plugin validate` type-checks a TypeScript hooks module; each finding is a warning | Run validate with `--strict` in CI |
| 2.1.323 | `$.theme.set` takes `scene` and `overrideColorScheme`; before, `id` and a `colorScheme` inside `backdrop` | `scene` and `overrideColorScheme` |
| 2.1.323 | Each mod gets its own row in the band; before, a band tree replaced what the mods after it drew | Put `await next(e)` in the band tree only for releases before 2.1.323 |
| 2.1.321 | A changed system-prompt section or tool description waits for a new thread or a compaction; before, it went out next turn | `breakPromptCache: true` for what can't wait |
| 2.1.319 | `$.ui.backdrop` removed | `$.theme.set` and `$.theme.clear` |
| 2.1.304 | After an interrupt, calls that start new work are refused until the person's next input | Retry from `turn.complete` |
| 2.1.304 | `e.isReadOnly` on `tool.check` | Read it as the tool's own report, never as the only reason to approve |
| 2.1.300 | `$.ui.view({ agentId })` shows an agent's transcript in the main view, and `$.ui.view({})` goes back | `$.ui.view` from a handler for the person's own input |
| 2.1.299 | `size`, `weight`, `mono`, and `tabular` on `Text`, and named spacing steps on `Box`; an earlier release draws no tree that uses one | Gate them on 2.1.299 |
| 2.1.299 | The manifest may leave out `types`, which defaults to `types/index.d.ts` | Leave `types` out only when every user runs 2.1.299 or later |
| 2.1.299 | `$` may go to a function imported from another file of the mod, declared with `function` | `export function f($) { ... }`, never an arrow function |
| 2.1.299 | `e.command` on `prompt.submit` is set for a slash command | Skip a `text` rewrite when `e.command` is set |
| 2.1.295 | A `Button` takes children other than a single string | Gate such children on 2.1.295 |
| 2.1.287 | Mods are on by default, and `CLAUDE_CODE_ENABLE_FUNCTION_HOOKS` is ignored, so `0` doesn't turn them off | Remove the variable; turn mods off with `disableAllHooks` or `--safe-mode` |
