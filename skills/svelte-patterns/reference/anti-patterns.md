# Anti-patterns

Severity rubric: `skills/report-format`.

## `{@html}` with content you don't control

`failure`. The docs say never to render unsanitized content. Escape the string, or render only values you control.

## An `$effect` that writes state

`warning`. The docs say it often leads to endless update cycles. Derive the value with `$derived` or `$derived.by`, or read with `untrack` where a write is unavoidable.

## A prop mutated by the child

`warning`. The docs say not to mutate props. Svelte warns with `ownership_invalid_mutation` unless the prop is `$bindable`.

## A reactive value destructured where it's read

`warning`. The parts capture the value at that moment. The compiler's `state_referenced_locally` warning names the same mistake.

## State exported from a `.svelte.js` module and reassigned

`failure`. The export doesn't follow the reassignment. Export an object and change its properties, or use getter and setter functions.

## `{#each}` without a key over a list that changes

`warning`. Svelte can't tell items apart across updates. The key must identify each item uniquely; strings and numbers work best.

## `$state` on large data you never change in place

`info`. Use `$state.raw`, which skips the deep proxy.

## An `a11y_*` compiler warning left in place

`warning`. Svelte flags inaccessible markup at compile time, such as a click handler with no keyboard handler. Fix the markup.
