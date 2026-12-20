# Practices

## `export const register: Register = (on, options) => { ... }`

`info`. The hooks module exports `register(on, options)`, and `hooks/hooks.json` names it under `modules`, one path relative to that file. `options` holds the plugin's `userConfig` values, defaults filled in.

## `($, e, next)`

`info`. Every hook takes the mods API, the event, and the next handler. `e` is frozen, so observe with `return next(e)`, rewrite with `next({ ...e, field })`, and answer for the event by returning without calling `next`.

## A matcher on `on`

`info`. A matcher field is a value, an array of allowed values, or a regular expression. A hook on another mod's `ui.press`, `ui.input`, `ui.select`, `ui.focus`, or `ui.render` needs a `plugin` matcher, and `{ plugin: '*' }` matches every mod from 2.1.323.

## `{ deny }`, `{ drop }`, `{ decision: 'deny' }`, `{ refuse }`

`info`. Each event has its own refusal: `{ deny }` at `tool.call` and `config.set`, `{ drop }` at `prompt.submit`, `{ decision: 'deny' }` at `tool.check`, and `{ refuse }` at `plugin.register`. Claude reads a `deny` as the tool's result, so write it as an instruction Claude can act on.

## `next.origin.plugin === 'engine'`

`info`. Some events also fire for Claude Code's own actions. Check whether `next.origin.plugin` is `engine` before refusing one.

## A hook's time budget

`info`. From 2.1.339 a hook has 40 s and a `.catch` 15 s; before, 10 s and 1 s. A `prompt.edit` hook has 50 ms on any version. Past the limit, the hook is skipped. Time inside `next` or a mods API call doesn't count, but `$.clock.sleep` and awaiting a promise of the hook's own do, so keep a wait for the person inside `$.ui.ask`.

## `next.signal`

`info`. It's an `AbortSignal` that aborts when the event the hook handles is abandoned, such as when the person interrupts. Pass it to anything long-running.

## Registration in `session.start`

`info`. Register commands, tools, and agents and start timers in one `session.start` hook, which Claude Code waits for before the first prompt. It runs again on each reload and not after `/clear`, `/resume`, or `/branch`.

## `$.tool.register` and `tool.run`

`info`. A registered tool's full name is `mcp__`, the plugin's name, two underscores, and its name, so plugin `kit`'s tool `notes` is `mcp__kit__notes`. Serve it from a `tool.run` hook matched on that name, which runs behind PreToolUse and the permission check, so ask rules hold; a `tool.call` hook answers ahead of them. Return a result either way, so Claude learns when the lookup failed.

## `tool.check` on a command's text

`info`. The hook matches the text of the command, so treat it as a reminder for Claude. Hold a rule everyone must follow, such as no pushes to `main`, where it's enforced, such as branch protection on the Git host.

## New context for the model

`info`. A mod doesn't change what a thread already sent: the system prompt, the tools, the earlier messages. Put new context in a new row with `$.session.append` and `type: 'user'`, since the model never reads a notice.

## `next({ ...e, props })` in a `ui.render` hook

`info`. To keep Claude Code's drawing and change one part, pass `next` a copy of the event with changed `props`. `next(e)` resolves to the engine's own node, which a tree may place inside a `Box` beside elements of its own. Returning a tree without calling `next` drops Claude Code's own drawing of the whole site, so do it only to draw the site from scratch. An `AskUserQuestion` tree holds that node exactly once, with the mod's elements above it. A tree that doesn't validate gets its hook skipped.

## `$.ui.resolve(e)`

`info`. Build trees from the element table `$.ui.resolve(e)` returns for the app that's drawing. `e.surface` is `terminal`, `desktop`, `vscode`, or `mobile`.

## `key` on `Input`, `Select`, and `Button`

`info`. Every `Input` and `Select` needs a `key`. A `Button` needs one unless it has a `label` or a single string child, whose text is then its key.

## `$.ui.invalidate('ui.render')`

`info`. It redraws at most 10 times a second, or 30 in the terminal for the visible pane, the expanded band, and the hint line, and coalesces faster calls. A drawing that reads `$.state` redraws when that value is written, with no `invalidate`.

## `$.state` and `$.store`

`info`. A module variable lasts until the module reloads. `$.state` survives a reload and resets when the session ends or on `/clear`, `/resume`, and `/branch`. `$.store` persists across sessions and is shared by all local sessions that run the mod; give each value a default, as in `(await $.store.get('count')) ?? 0`.

## `interface PluginState` in the contract

`info`. Declare each value under the plugin's name in `interface PluginState` inside `declare module 'claude-code'`, in a `.d.ts` the manifest names under `types`. The module imports its value types from that file, and `claude plugin validate` holds every `$.state` key the module names to it.

## `StateFamily<T>` and `Shaped<T>`

`info`. A `StateFamily<T>` key holds one value per `id`, and a reference to a member spreads the family's `const` and adds `id`. On a `Shaped<T>` key, `atom(ref, initial, { shape: 'items-2' })` reads a value stored under another tag as `initial`, so new code declines what older code stored; change the tag when the value's fields change.

## `read($, atom)` while drawing

`info`. A read in a `ui.render` hook subscribes that drawing, and a later write draws exactly its readers again.

## `update($, ref, fn)`

`info`. It reads the value, applies `fn`, and writes with `ifVersion`, again on a miss, so two presses before a redraw both land. Write from a handler with `update`, never from a value the closure captured at draw time.

## Writing another plugin's value

`info`. Any plugin reads any value, and only its owner writes it. Another plugin changes one by hooking `state.set` with a matcher on `plugin` and `key` and passing `next` another `value`.

## `$.theme.clear()`

`info`. A mod that calls `$.theme.set` replaces the session's backdrop, colors, message style, and sound. Call `$.theme.clear()` only when the person asks for it.

## `Image` `alt`

`info`. Where a terminal can't draw the image, the person sees its `alt` text, dimmed. Write `alt` text that stands on its own.
