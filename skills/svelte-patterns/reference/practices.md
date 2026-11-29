# Practices

Contents: state (`$state`, `$state.raw`, `$state.snapshot`), deriveds and effects, props, snippets, attachments, lifecycle, debugging, bindings, and stores.

## `let todos = $state([])`

`info`. `$state` on an array or a plain object makes a deeply reactive proxy. Use `$state.raw` for large data you'll only reassign, never mutate in place, which skips the proxy, and `$state.snapshot` to pass a plain copy to a library that doesn't expect a proxy.

## `$derived(expression)` and `$derived.by(() => ...)`

`info`. `$derived(expression)` equals `$derived.by(() => expression)`, and its value isn't turned into a deep proxy. Effects are an escape hatch: use them for syncing with the outside world, not for state.

## `$effect` against `$effect.pre`

`info`. `$effect` runs after the component mounts and in a microtask after state changes, only in the browser, never during server rendering. `$effect.pre` runs before the DOM updates scheduled after it. `untrack` reads state without depending on it.

## `let { a, b, ...rest } = $props()`

`info`. `$props()` declares props, and a rest property collects the others, which are read-only. A fallback isn't turned into a reactive proxy. A prop the child may write back needs `$bindable`.

## `{#snippet row(item)}` and `{@render row(item)}`

`info`. Snippets replace slots, and content inside component tags is the `children` snippet, rendered with `{@render children?.()}`. Snippets don't take rest parameters, and their parameters can't be reassigned.

## `<div {@attach tooltip(text)}>`

`info`. On 5.29+, an attachment re-runs when the state it reads changes, destroying and recreating itself, and returns a cleanup that runs first. On a component, `{@attach}` creates a prop keyed by a Symbol.

## `onMount(() => { ...; return cleanup })`

`info`. `onMount` doesn't run on the server, and its returned function runs on unmount only when the callback is synchronous. `beforeUpdate` and `afterUpdate` are deprecated in Svelte 5.

## `$inspect(value)`

`info`. `$inspect` logs state changes in development and does nothing in production. Log a `$state` proxy with `$inspect` or `$state.snapshot`, since `console.log` warns on proxies.

Enforced by: `svelte/no-inspect`, on by default in `recommended` as a warning.

## `bind:group` on radio inputs

`info`. Use `bind:group` for radio inputs, not `bind:checked`.

## `get(store)`

`info`. The docs don't recommend `get` in hot code paths. Keep it to one-off reads.
