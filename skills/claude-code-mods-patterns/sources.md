# claude-code-mods-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

LOC below is the plugin-authoring skill bundled with Claude Code 2.1.334: its `reference.md`, and TYPES its `types/claude-code.d.ts`, which the engine writes to a per-process folder when the skill loads.

## SKILL.md

### References

- Mods overview: https://code.claude.com/docs/en/plugins/mods/overview
- Create a mod: https://code.claude.com/docs/en/plugins/mods/create
- Mods reference: https://code.claude.com/docs/en/plugins/mods/reference
- Mods interface: https://code.claude.com/docs/en/plugins/mods/interface
- Mods events: https://code.claude.com/docs/en/plugins/mods/events
- Mods API: https://code.claude.com/docs/en/plugins/mods/api
- Mods tests: https://code.claude.com/docs/en/plugins/mods/test
- Mods troubleshooting: https://code.claude.com/docs/en/plugins/mods/troubleshoot
- Mods gallery: https://code.claude.com/docs/en/plugins/mods/gallery
- Plugin CLI reference: https://code.claude.com/docs/en/plugins/cli-reference
- Changelog: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md
- npm registry: https://registry.npmjs.org/@anthropic-ai/claude-code

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/@anthropic-ai/claude-code and https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md

- 2.1.353 (2026-12-18) latest; stable is 2.1.352 (2026-12-17), per the npm dist-tags. 2.1.339 raised the hook and `.catch` time limits.
- 2026-12-02: rewritten to the pattern skill standard. `hooks.md`, `drawing.md`, and `state.md` went into the four standard files; `testing.md` stays as the area file for `*.test.ts`. The `claude plugin validate` refusals became Traps and a tooling row. Entries added from the docs, the changelog, and LOC; `next.signal` and serving a registered tool corrected. Nothing cut.
- 2.1.333: `$.store` and `$.fs` compare-and-set, and `/compact` output on door `compaction`.

### Claims

- 2.1.353 latest, 2.1.352 stable: https://registry.npmjs.org/@anthropic-ai/claude-code (`dist-tags`, `time`)
- Mods on by default from CLI 2.1.287 and Desktop 2.1.286: https://code.claude.com/docs/en/plugins/mods/overview
- The types the engine writes are the version's reference: https://code.claude.com/docs/en/plugins/mods/create ("use these files as the reference for your version")

## reference/upgrades.md

### Claims

- 2.1.348, 2.1.347, 2.1.336, 2.1.335 rows, 2.1.339 without a JIT, and the 2.1.349 and 2.1.353 `validate` checks: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md
- 2.1.339 time limits: https://code.claude.com/docs/en/plugins/mods/reference (Limits)
- 2.1.334 SessionStart twice: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md ("a mod on that event can now hear it twice")
- 2.1.333 door `compaction`, `$.store` and `$.fs` `ifVersion`: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md
- 2.1.326 `{ refuse }` keeps the whole plugin out: https://code.claude.com/docs/en/plugins/mods/events
- 2.1.323 validate type-checks: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md ("each finding is a warning, and `--strict` fails on it")
- 2.1.323 `scene` and `overrideColorScheme`, one band row per mod: https://code.claude.com/docs/en/plugins/mods/interface ("Before v2.1.323")
- 2.1.321 `breakPromptCache`: https://code.claude.com/docs/en/plugins/mods/reference ("The field requires Claude Code v2.1.321 or later")
- 2.1.319 `$.ui.backdrop` removed: https://code.claude.com/docs/en/plugins/mods/interface ("which Claude Code v2.1.319 removed")
- 2.1.304 calls after an interrupt: https://code.claude.com/docs/en/plugins/mods/api; `e.isReadOnly`: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md
- 2.1.300 `$.ui.view`: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md
- 2.1.299 `Text` props and spacing steps: https://code.claude.com/docs/en/plugins/mods/interface; `types` optional: https://code.claude.com/docs/en/plugins/mods/reference; `$` to an imported `function`: https://code.claude.com/docs/en/plugins/mods/create; `e.command`: https://code.claude.com/docs/en/plugins/mods/events
- 2.1.295 `Button` children: https://code.claude.com/docs/en/plugins/mods/reference
- 2.1.287 `CLAUDE_CODE_ENABLE_FUNCTION_HOOKS` ignored, `disableAllHooks` and `--safe-mode`: https://code.claude.com/docs/en/plugins/mods/overview

## reference/anti-patterns.md

### Claims

- A guard with no `.catch`: https://code.claude.com/docs/en/plugins/mods/events; the replay and the wrong shape: LOC, the `claude --debug` paragraph; the validate line "a fact, never a warning": LOC, the `claude plugin validate` paragraph
- `const ui = $.ui`, computed event names, `import()` and imports, `$` passed on, a shadowed `on`, a `claude-` name: https://code.claude.com/docs/en/plugins/mods/create
- `session.start` twice: https://code.claude.com/docs/en/plugins/mods/events
- `$.command.register` with a taken name, timer globals, `$.process.run`, `r.isAnswered`, `$.prompt.submit`, the sender's name: https://code.claude.com/docs/en/plugins/mods/api
- A loop that never awaits: https://code.claude.com/docs/en/plugins/mods/troubleshoot
- `$.state.set` while drawing, `$.state` after `/clear`, `$.store` races, `Markdown` `text`, `focus: false`, surface-bound elements, Button keys, the `Shader` limit: https://code.claude.com/docs/en/plugins/mods/interface; the write denied: LOC, the `$.state` paragraph
- Drawing state in a module variable: LOC, the `$.state` paragraph ("a hot reload loses those"); https://code.claude.com/docs/en/plugins/mods/interface (Keep state)
- A state reference built at run time: https://code.claude.com/docs/en/plugins/mods/interface (Keep state)
- `$.store` `ifVersion` from 2.1.333: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md; LOC, the `$.state` paragraph
- `$.fs.write` isn't atomic, `telemetry.log` filter, prompt section changed mid-thread: https://code.claude.com/docs/en/plugins/mods/reference
- `e.isReadOnly`, `{ deny }` after `next`, late `{ drop }`, `e.command`, `turn.step` and `e.agentId`: https://code.claude.com/docs/en/plugins/mods/events; the refused `text` rewrite: LOC, the `prompt.submit` rewrite paragraph
- Button keys colliding (`is drawn twice`): https://code.claude.com/docs/en/plugins/mods/troubleshoot
- `$.ui.view`: LOC, the `$.ui.view` paragraph
- `Text` `bold`, `$.session.surface()`: TYPES (`@deprecated`)

## reference/practices.md

### Claims

- `register(on, options)`, `options`: https://code.claude.com/docs/en/plugins/mods/reference (Files)
- `($, e, next)`, matchers, the `plugin` matcher, each event's refusal, `deny` text as an instruction: https://code.claude.com/docs/en/plugins/mods/events; `e` frozen: TYPES (`EventOf`, "frozen to every depth")
- `next.origin.plugin`: https://code.claude.com/docs/en/plugins/mods/reference
- Time budget: https://code.claude.com/docs/en/plugins/mods/reference (Limits); awaiting a promise of the hook's own, `$.ui.ask`: https://code.claude.com/docs/en/plugins/mods/events
- `next.signal`, registration in `session.start`, the tool's full name, a result either way: https://code.claude.com/docs/en/plugins/mods/api; `session.start` after `/clear`: https://code.claude.com/docs/en/plugins/mods/interface
- Serving from `tool.run` behind the permission check: LOC, the `tool.list` paragraph. The api page names only `tool.call`; LOC is the newer and names both.
- `tool.check` on a command's text: https://code.claude.com/docs/en/plugins/mods/events
- New context for the model: LOC, "What a thread has sent is fixed"
- `next({ ...e, props })` and replacing a whole site, `$.ui.resolve`, keys, `$.state` and `$.store`, the contract, `read` subscribes, `$.theme.clear()`: https://code.claude.com/docs/en/plugins/mods/interface; the invalid tree: https://code.claude.com/docs/en/plugins/mods/events
- The module imports its value types from the contract: LOC, the plugin-authoring SKILL.md "Where to write it"
- `$.ui.invalidate` throttle: https://code.claude.com/docs/en/plugins/mods/reference (Limits)
- `StateFamily`, `Shaped`, `update`, the owner writes: LOC, the `$.state` paragraph
- `Image` `alt`: https://code.claude.com/docs/en/plugins/mods/gallery

## reference/tooling.md

### Claims

- `claude plugin validate`, what it reads and fails: https://code.claude.com/docs/en/plugins/mods/create, https://code.claude.com/docs/en/plugins/mods/interface (Keep state); `--strict` and exit codes: https://code.claude.com/docs/en/plugins/cli-reference; type-check warnings: https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md (2.1.323)
- `claude plugin test`, file names and exit status: https://code.claude.com/docs/en/plugins/cli-reference; 5 s per test: https://code.claude.com/docs/en/plugins/mods/reference (Limits)
- `tsc -p` with the generated `tsconfig.json`: https://code.claude.com/docs/en/plugins/mods/create

## reference/testing.md

### Claims

- Stubs before the first call, `session.start` not run, a fresh module, `declares no test()`, `no implementation for`, stub answers, `mock.clock`, `$.ui.mount`, paint not checked, what the kit answers: https://code.claude.com/docs/en/plugins/mods/test
- `test(name, { options }, body)`: LOC, the `claude plugin test` paragraph
