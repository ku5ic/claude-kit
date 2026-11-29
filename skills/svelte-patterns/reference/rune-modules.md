# Rune modules

For `.svelte.js` and `.svelte.ts` files.

## `export let count = $state(0)` reassigned elsewhere

`failure`. A module can't export state that's reassigned, and the compiler errors. Export an object and change its properties, or keep the state private behind getter and setter functions. A `$derived` can't be exported either.

## `export const user = $state(null)` in a module an SSR app imports

`failure`. Module state is shared by everyone who connects to the server, so one user's data reaches the next. Keep per-request data in context, which isn't shared between requests, and keep SvelteKit `load` functions free of side effects.

## A store read with `$store` in a `.svelte.js` module

`failure`. Store auto-subscription works only in `.svelte` files. Use `$state` in the module, or subscribe explicitly.
