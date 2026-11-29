# Anti-patterns

Severity levels: the report-format skill.

Contents: markup (`{@html}`, keys, event syntax, accessibility), state (destructuring, function arguments, class instances, `this`, proxies, non-reactive updates), effects and deriveds (syncing state, loops, async tracking, side effects), props and bindings, snippets, context, stores, and SSR.

## `{@html comment.body}`

`failure`. Never render unsanitized content. Escape the string, or render only values you control. Content rendered this way gets no scoped styles, so style it with `:global`, and a value that differs between server and client isn't repaired on hydration.

Enforced by: `svelte/no-at-html-tags`, on by default in `recommended`.

## `{#each items as item}` with no key, over a list that changes

`warning`. Svelte can't tell items apart across updates. Key each item, `{#each items as item (item.id)}`, by a value that uniquely identifies it; strings and numbers work best, and a duplicate key is a runtime error.

Enforced by: `svelte/require-each-key`, on by default in `recommended`.

## `on:click` and `onclick` in one component

`failure`. Mixing the old and new event syntax is a compile error, and `on:` is deprecated. Use `onclick`. A delegated listener needs `{ bubbles: true }` on a manually dispatched event, and `stopPropagation` in a raw `addEventListener` stops it reaching the root, so prefer `on` from `svelte/events`.

## An `a11y_*` compiler warning left in place

`warning`. Svelte flags inaccessible markup at compile time, such as a click handler with no keyboard handler. Fix the markup, and disable a warning with `svelte-ignore` only for a stated reason.

Enforced by: `svelte-check` `a11y_*`, on by default; `svelte/valid-compile`, off by default.

## `let { count } = state` or `const { x } = $state(...)`

`warning`. Destructuring a `$state` value reads it once, so the parts aren't reactive. Read through the object, or use `$derived`, whose destructured parts stay reactive.

## `add(count, 1)` expecting `add` to see later changes to `count`

`warning`. A function receives the value, not the variable. Pass a function that reads it, or the `$state` object.

## `let count = $state(0)` read once at the top of `<script>`

`warning`. A reference outside a reactive context captures only the initial value, and the compiler warns with `state_referenced_locally`. Read it inside `$derived`, an effect, or the template.

Enforced by: `svelte-check` `state_referenced_locally`, on by default.

## `$state(new Todo())`

`warning`. `$state` makes only plain objects and arrays deeply reactive, so a class instance isn't proxied. Put `$state` on the class's fields, and use `SvelteMap`, `SvelteSet`, `SvelteDate`, or `SvelteURL` for built-ins, whose values aren't made deeply reactive. Don't wrap those in `$state`.

Enforced by: `svelte/prefer-svelte-reactivity`, on by default in `recommended`, for `Date`, `Map`, `Set`, `URL`, and `URLSearchParams`; `svelte/no-unnecessary-state-wrap`, on by default, for the wrapping.

## `onclick={todo.reset}` on a class method that uses `this`

`warning`. `this` inside the method becomes the element, not the instance. Define the method as an arrow function in the class, or wrap the call, `onclick={() => todo.reset()}`.

## `items.indexOf(item) === -1` with `item` from a `$state` array

`warning`. A `$state` proxy and the value it wraps have different identities, so comparisons with the raw value fail. Compare proxies with proxies, or take a `$state.snapshot`.

## `let count = 0` updated and read in the template, without `$state`

`warning`. Updating a plain variable doesn't trigger updates, and the compiler warns with `non_reactive_update`. Declare it with `$state`.

## `$effect(() => { doubled = count * 2 })`

`warning`. Syncing state in an effect complicates the code and often loops forever. Derive it with `$derived` or `$derived.by`, use an `oninput` callback or a function binding, and reach for `untrack` only where a write in an effect is unavoidable.

Enforced by: `svelte/prefer-writable-derived`, on by default in `recommended`.

## `$effect(async () => { await load(); use(filter) })`

`warning`. Values read after an `await` or inside a `setTimeout` aren't tracked, and an effect re-runs only when the object it read changes, not a property inside it. Read every dependency synchronously first.

## `$effect.root(() => ...)` with its cleanup dropped

`warning`. `$effect.root` creates a non-tracked scope that doesn't clean up on its own. Keep the function it returns and call it when the scope ends.

## `$derived(count++)` or a state write in a template expression

`failure`. Updating state inside `$derived`, `$inspect`, or a template expression is a runtime error. Keep the expression free of side effects.

## `props.user.name = "x"` in a child

`warning`. Don't mutate props unless they're `$bindable`, and Svelte warns with `ownership_invalid_mutation` in development. Call a callback prop for the parent to apply, or declare the prop `$bindable`.

## `bind:value={undefined}` on a `$bindable` prop with a fallback

`failure`. When a bindable prop has a fallback, the parent must pass a value other than `undefined`. Bind to an initialized value. Use `$bindable` rarely, since it makes data flow harder to follow.

## `bind:this={el}` read during component initialisation

`warning`. The element isn't there yet. Read it in an effect or an event handler.

## `bind:value={config.name}` where `config` isn't `$state`

`warning`. The binding can't update a non-reactive property, and Svelte warns with `binding_property_non_reactive` in development. Declare the object with `$state`.

## `bind:files` on state given an initial value

`warning`. Leave the state bound to `files` uninitialized, which prevents errors when the component renders on the server.

## `<p><div>...</div></p>` or other invalid nesting

`warning`. The browser rewrites the server-rendered HTML, and the compiler warns with `node_invalid_placement_ssr`. Fix the nesting.

Enforced by: `svelte-check` `node_invalid_placement_ssr`, on by default.

## A `children` prop passed alongside content inside the component

`failure`. Content inside component tags becomes the `children` snippet, so a separate prop of that name conflicts. Rename the prop.

## Reassigning a context value instead of updating it

`warning`. Reassigning the object breaks the link with consumers. Pass a `$state` object and change its properties, or pass functions for primitives.

## A store subscribed with `$store` inside a nested function or block

`failure`. A store must be declared at the top level of the component to be auto-subscribed. In runes mode, prefer `$state` in a `.svelte.js` module over a store for shared state.

## Errors outside rendering expected to reach `<svelte:boundary>`

`warning`. Errors outside the rendering process, such as in event handlers or after a `setTimeout`, aren't caught by error boundaries. Handle them where they're thrown.
