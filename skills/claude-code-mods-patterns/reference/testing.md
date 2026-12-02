# Testing

Traps and practices for a mod's `*.test.ts` and `*.test.tsx` files.

## A stub registered after the test's first call on `$`

`failure`. Register every stub before the first call, or the test fails with an error such as `on("ui.render") after the test first called $`. `session.start` doesn't run on its own, and each test starts with the module freshly loaded.

## A test file with no `test()`

`failure`. The run fails with `declares no test(): nothing ran`.

## A call with no stub in a passing test

`warning`. A passing test can hide a `no implementation for` error, and the test kit skips a hook whose call failed with it. Stub each call that reports it, and use `mock.clock(on)` for `$.clock`.

## `import { test, expect, mock, tier } from 'claude-code/testing'`

`info`. The test's `$` fires events through the mod's hooks, and its `on` registers stubs, hooks beneath the mod that answer in Claude Code's place. The test kit answers `$.state`, `$.ui.invalidate`, and `$.session.append` itself.

## A stub's answer

`info`. A stub for a mods API call answers `{ value }` or refuses with `{ deny }`, and a stub for an event returns that event's own result. Any other answer fails with `returned neither { value } nor { deny }`.

## `mock.clock(on)`

`info`. It controls time, with `advance`, `set`, `settle`, `sleep`, and `now`.

## `$.ui.mount({ plugin, component, requestId, props, surface })`

`info`. Mount a drawing, then drive it with `find`, `press`, `input`, and `select`. Mount once per surface the mod branches on. The test doesn't check how an app paints a tree, so look at a new layout in a real session too.

## `test(name, { options }, body)`

`info`. `options` sets the plugin's `userConfig` values, read as values stored in settings. Left out, the manifest's defaults apply.
