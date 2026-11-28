# Runes

## State

- `$state` on an array or a plain object makes a deeply reactive proxy. A class instance isn't proxied: put `$state` on its fields.
- `$state.raw` can only be reassigned, never mutated. It suits large data you won't change in place.
- `$state.snapshot` takes a plain, non-proxy copy, for passing to an outside library.
- Destructuring a `$state` value reads it once, so the parts aren't reactive. Destructuring a `$derived` keeps them reactive.
- A `.svelte.js` or `.svelte.ts` module can use runes. It can export state only when the state is never reassigned: export an object and change its properties, or keep it private behind getter and setter functions.

## Derived values and effects

- `$derived(expression)` is `$derived.by(() => expression)`. Since 5.25, a `$derived` that isn't `const` can be reassigned, for optimistic updates.
- `$effect` runs after the DOM updates, and `$effect.pre` before. Don't sync state in an effect. Derive it with `$derived`.
- `untrack` reads state in an effect without depending on it.

## Props

- `let { a, b, ...rest } = $props()` declares props. Since 5.20, `$props.id()` gives an id unique to the component instance.
- A prop the child may write back needs `$bindable`.

## Snippets and attachments

- A snippet, rendered with `{@render}`, does what a slot did. The default slot is the `children` prop, `{@render children()}`. Exporting a snippet from a module script needs 5.5.
- Since 5.29, `{@attach}` adds an attachment, which, unlike an action, is fully reactive. `fromAction` turns an action into one.

## Async

- Since 5.36, `await` works in components behind the `experimental.async` compiler option. It's still experimental.

## Debugging

- `$inspect` logs state changes and does nothing in production. `$inspect.trace` (5.14) shows what an effect or derived depends on.
