# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: validation failures (`.catch`, `$` as a value, computed event names, imports, passing `$`, a shadowed `on`, `session.start` twice), registration and timers, a blocking loop, state and storage (`$.state.set` while drawing, module variables, state references, `/clear`, `$.store`, `$.fs.write`), calls (`$.process.run`, `r.isAnswered`, `$.prompt.submit`, a sender's name), events (`e.isReadOnly`, late `deny` and `drop`, command rewrites, `turn.step`), drawing (surfaces, `$.ui.view`, Button keys, `Markdown`, `focus: false`), prompt sections, manifest checks (`telemetry.log`, `claude-` names), `Shader`, and deprecations (`bold`, `$.session.surface()`).

## A guard with no `.catch`

`failure`. A hook that throws, times out, or answers the wrong shape is skipped and the chain goes on, so what a guard judges goes ahead. Chain the event's own refusal, and judge before calling `next`, since in the handler `next(e)` replays what the hook's own call settled to and runs nothing twice.

```ts
on("tool.call", { tool: "Bash" }, guard);
on("tool.call", { tool: "Bash" }, guard).catch(($, e, next) =>
  next.called ? next(e) : { deny: "guard failed" },
);
```

Enforced by: `claude plugin validate` `gating hook without .catch`, listed by default and never failed.

## `const ui = $.ui`

`failure`. Assigning `$` or a namespace, destructuring it, or indexing it with a computed name fails validation, with `$.ui is used as a value`. Write each call in full, as `$.ui.toast(...)`.

Enforced by: `claude plugin validate`, on by default.

## `on(eventName, ...)` with a computed name

`failure`. Validation reads each event name from the source, so it fails a name that isn't a string literal. Write `on('tool.call', ...)`.

Enforced by: `claude plugin validate`, on by default.

## `import()`, `require`, or a bare import other than `claude-code`

`failure`. A dynamic `import()` fails validation, every file is an ES module, and the one bare import allowed is `claude-code`. Use top-level `import` declarations of the mod's own files by relative path.

Enforced by: `claude plugin validate`, on by default.

## `$` passed to a method, an inner function, or an imported arrow function

`failure`. Validation fails it. Pass `$` only to a function declared at the top level of the hook's file, to `read` and `update`, or from 2.1.299 to an imported function declared with `function`.

Enforced by: `claude plugin validate`, on by default.

## A second variable named `on` inside `register`

`failure`. Validation fails a shadowed `on`. Give the parameter's name to nothing else.

Enforced by: `claude plugin validate`, on by default.

## `on('session.start', hook)` twice without a matcher

`failure`. The module fails to load, with `on("session.start") is registered twice without a matcher`. Register each event once per matcher, and put everything a mod does at session start in one hook.

## `$.command.register` with a taken name

`warning`. It throws for a built-in command's name, and a hook that throws is skipped, so the rest of that `session.start` hook doesn't run. Register commands last in the hook, or wrap the call in `try` and `catch`.

## `setInterval` or `setTimeout` in a module

`failure`. The module has no timer globals. Use `$.clock.every` and `$.clock.after`, started in `session.start`; a reload stops them.

## A loop that never awaits

`failure`. A hook that blocks the thread crashes the worker that runs the mods, and Claude Code unloads the mod.

## `$.state.set` in a `ui.render` hook

`failure`. A render hook can read state and can't write it, so the write is denied. Write from `onPress`, `onSubmit`, or a hook for another event.

## Drawing state in a module variable

`warning`. A reload runs `register` again and starts the module's variables over. Keep a value a drawing reads in `$.state`, declared in the plugin's contract.

## A state reference built at run time

`warning`. Validation reads `plugin` and `key` from the source, so it fails a computed one, and an `atom` held in a `let` fails with `takes a source the scan can read`. Keep both literal in a `const`, and compute only a family member's `id`.

```ts
const count = { plugin: "counter", key: "count" } as const;
```

Enforced by: `claude plugin validate`, on by default.

## A `$.state` value saved after `/clear` without reading it again

`warning`. `/clear`, `/resume`, and `/branch` reset every `$.state` value and don't fire `session.start` again, so a callback that saves the value writes the default over what was stored. Reload it in a `classic.SessionStart` hook.

## `$.store.get` then `$.store.set` on a shared key

`warning`. A `get` followed by a `set` isn't atomic, so when two sessions both change a value the second write replaces the first. Give each item its own key, or from 2.1.333 read with `{ isVersioned: true }` and write with `ifVersion`.

## `$.fs.write` for data several sessions change

`warning`. It replaces the file in place, so another process can read a partly written file. Keep such data in `$.store`.

## `$.process.run` without `try`

`warning`. It rejects when the program can't start or is still running at the timeout. Wrap the call in `try` and `catch`.

## A `$.model.complete` result read without `r.isAnswered`

`warning`. A Claude API failure doesn't reject the call. Check `r.isAnswered` before reading the answer.

## `await $.prompt.submit(...)` in a handler that runs while Claude works

`warning`. The hook stays open until the new turn starts. Don't await it there.

## A decision based on a message's sender name

`warning`. The sender's name on a received message is whatever the sender wrote. Decide on something the sender can't set.

## Approving a call on `e.isReadOnly` alone

`warning`. The value is the tool's own report. Approve on the call itself.

## `{ deny }` after `await next(e)` at `tool.call`

`warning`. When the tool ran, the deny keeps its result from Claude and undoes nothing the tool did. Decide before calling `next`.

## `{ drop }` after `next` at `prompt.submit`

`failure`. A late drop fails with `a drop after its next() was answered`. Decide whether to drop before calling `next`.

## A `prompt.submit` rewrite of `text` for a slash command

`warning`. The engine refuses a `text` rewrite on a submission that runs a command. Skip the rewrite when `e.command` is set, and change a command's arguments at `command.run`.

## A `turn.step` hook that ignores `e.agentId`

`warning`. It runs for subagents' requests too. Check `e.agentId`.

## A `Raster`, `Image`, or `Svg` drawn on every surface

`warning`. `Raster` and `Image` draw only in the terminal, `Svg` only in Desktop and VS Code, and `Client` only in the terminal and Desktop, so an unbranched tree is empty elsewhere. Branch on `e.surface`.

## `$.ui.view` from a timer, a load, or a turn

`warning`. It moves the view only while the call answers the person's own input, and from anywhere else resolves `{ deny: 'not person-initiated' }`. It also denies an agent the tasks list shows the person no row for. Call it from a handler such as a Button press.

## A list of Buttons without their own keys

`warning`. A Button with no `key` takes its label as its key, so rows with one label collide and the hook fails with `is drawn twice`. Give each row's Button a key of its own, such as the item's id.

## `Markdown` with its content in `children`

`warning`. It takes its content in a `text` prop, and a tree with a child where none goes fails its hook. Pass `text`.

## `focus: false` on `$.ui.open`

`warning`. `focus`, `closeOnEscape`, and `holdToasts` accept only `true`, and passing `false` throws, which skips the hook. Leave the field off.

## A system-prompt section or tool description changed mid-thread

`info`. The change waits for a new thread or a compaction, and `breakPromptCache: true` sends it now at the cost of the prompt cache. Use the flag only for what can't wait.

## `on('telemetry.log', hook)` without `{ to: 'collector' }`

`failure`. Without the filter the mod fails validation. Add the matcher.

Enforced by: `claude plugin validate`, on by default.

## A plugin name that starts with `claude-`

`failure`. Validation fails a name that looks like one of Anthropic's own. Pick another name.

Enforced by: `claude plugin validate`, on by default.

## A `Shader` that flashes

`warning`. The app stops a shader that flashes or runs too slowly, and starts none for up to five minutes. Keep large changes in brightness or color under three a second.

## `Text` `bold`

`info`. Deprecated, and read as `weight: 'semibold'`. Write `weight: 'semibold'`.

## `$.session.surface()`

`info`. Deprecated, since a session may draw on several surfaces at once. Use `$.session.surfaces()`; a render hook still reads `e.surface`.
