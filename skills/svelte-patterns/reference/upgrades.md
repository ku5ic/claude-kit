# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 5.62 | Legacy mode is deprecated, and the compiler warns about deprecated syntax in both modes, `{@const}` in runes mode included | Move each component to runes, with `npx sv migrate svelte-5` for the first pass, and write `{const x = ...}` for `{@const}` |
| 5.62 | `use:` actions are deprecated | `{@attach}`, with `fromAction` around an action from a library |
| 5.62 | `class:` directives are deprecated | The `class` attribute with an object or array: `class={{ active }}` |
| 5.62 | `{#await}` blocks are deprecated where `experimental.async` is on | In a project that already turned the flag on, `await` in the component under a `<svelte:boundary>` with a `pending` snippet; with the flag off, keep `{#await}` |
| 5.62 | `SvelteComponent`, `compatibility.componentApi`, `EventDispatcher`, and `hydrate`'s `events` option are deprecated | The `Component` type, `mount`, and callback props |
| 5.60.1 | `{@debug}` is deprecated | `$inspect` |
| 5.58.1 | In experimental async mode, `getAbortSignal()` must be called before an `await` | Call it at the top of the function |
| 5.56 | Declarations are allowed in the template, as `{const}` | `{const x = ...}` in place of `{@const}`; `svelte/no-at-const-tags`, off by default, reports the old form |
| 5.53 | Error boundaries work on the server | Expect `<svelte:boundary>` to catch server rendering errors too |
| 5.41 | `$state.eager` shows an update at once, for feedback on user action | Use it sparingly, only for that feedback |
| 5.36 | `await` works in components, behind `experimental.async`; the API may break outside a major, and the flag goes in Svelte 6 | Keep it out of production code until the flag is gone |
| 5.29 | Attachments, `{@attach}`, are fully reactive, and `fromAction` (5.32) wraps an existing action | `{@attach}` in place of `use:` |
| 5.25 | A `$derived` not declared `const` can be reassigned, for optimistic updates; before 5.25 deriveds were read-only | Reassign the derived in place of a `$state` copy kept in sync |
| 5.20 | `$props.id()` gives an id unique to the component instance | It for form and ARIA ids within a component |
| 5.14 | `$inspect.trace()` logs which state made an effect or derived re-run | It in place of `console.log` in the effect |
| 5.13 | `unmount` can play outro transitions with `outro: true`, and returns a promise | Await `unmount(app, { outro: true })` where the outro must finish |
| 5.7 | `createSubscriber`, and `MediaQuery` and `prefersReducedMotion` in `svelte/reactivity` | `MediaQuery` to read a media query reactively; during SSR it can't know the right value |
| 5.5 | A snippet can be exported from `<script module>`, if it references nothing from the instance script | Export shared snippets in place of duplicating markup |
| 5.3 | `<svelte:boundary>` catches errors thrown while rendering its children, not those outside rendering | It around a subtree that can throw, with a `failed` snippet |
| 5.0 | Runes replace Svelte 4 reactivity: `$state` for top-level `let`, `$derived` and `$effect` for `$:`, `$effect.pre` for `beforeUpdate`, `$props()` for `export let`, `$$props`, and `$$restProps` | The rune; `beforeUpdate` and `afterUpdate` are an error in runes mode, and the migration doesn't convert them |
| 5.0 | `on:click`, `createEventDispatcher`, the `slot` element, `<svelte:component>`, `<svelte:self>`, and `context="module"` are deprecated | `onclick`, callback props, snippets and `{@render}`, the component as a tag, a self-import, `<script module>` |
| 5.0 | Every `svelte/legacy` export, `run` among them, is deprecated, and legacy mode will eventually be removed; `accessors` and `immutable` are ignored in runes mode | `$effect` or `$derived` for `run`; drop the two options |
| 5.0 | `new Component()`, `$set`, `$on`, and `$destroy` are gone | `mount` or `hydrate`, `$state` props, callback props, and `unmount` |
| 5.0 | `mount` and `hydrate` don't run effects or `onMount`, and `mount` plays transitions unless `intro: false` | Call `flushSync()` after mounting where they must have run |
| 5.0 | `$state.frozen`, `$state.link`, `$state.is`, `unstate`, `$effect.active`, and `createRoot` from the previews are gone; `render()` returns `body`, and `html` is deprecated | `$state.raw`, `$state.snapshot`, `$effect.tracking`, `mount`, and `body` |
