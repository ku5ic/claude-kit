# svelte-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Svelte docs: https://svelte.dev/docs/svelte
- Changelog: https://raw.githubusercontent.com/sveltejs/svelte/main/packages/svelte/CHANGELOG.md
- npm: https://registry.npmjs.org/svelte
- Runes and legacy mode: https://svelte.dev/docs/svelte/legacy-overview

### Version notes

Checked: 2026-11-28 against https://api.github.com/repos/sveltejs/svelte/releases/tags/svelte@5.59.2

- 5.59.2 (2026-11-25): `latest` on npm.
- 5.36: `await` in components, behind `experimental.async`, which Svelte 6 drops.
- 5.29: attachments. 5.25: writable `$derived`. 5.20: `$props.id()`.
- 5.0 (2024-10-19, announced 2024-10-22): runes, snippets, event attributes, `mount`.

## reference/runes.md

### Claims

- State, classes, `$state.raw`, `$state.snapshot`, destructuring, modules: https://svelte.dev/docs/svelte/$state and https://svelte.dev/docs/svelte/svelte-js-files
- `$derived`: https://svelte.dev/docs/svelte/$derived
- Effects and `untrack`: https://svelte.dev/docs/svelte/$effect and https://svelte.dev/docs/svelte/lifecycle-hooks
- Props: https://svelte.dev/docs/svelte/$props and https://svelte.dev/docs/svelte/$bindable
- Snippets: https://svelte.dev/docs/svelte/snippet
- Attachments: https://svelte.dev/docs/svelte/@attach
- Async: https://svelte.dev/docs/svelte/await-expressions
- Debugging: https://svelte.dev/docs/svelte/$inspect

## reference/migration.md

### Claims

- The table and deprecations: https://svelte.dev/docs/svelte/v5-migration-guide
- `svelte/legacy`: https://svelte.dev/docs/svelte/svelte-legacy
- Legacy mode: https://svelte.dev/docs/svelte/legacy-overview
- `mount` and `unmount`: https://svelte.dev/docs/svelte/imperative-component-api
- Attachments: https://svelte.dev/docs/svelte/@attach

## reference/anti-patterns.md

### Claims

- `{@html}`: https://svelte.dev/docs/svelte/@html
- Effects that write state: https://svelte.dev/docs/svelte/$effect
- Mutated props: https://svelte.dev/docs/svelte/$props and https://svelte.dev/docs/svelte/$bindable
- Destructuring, module exports, `$state.raw`: https://svelte.dev/docs/svelte/$state
- `state_referenced_locally`, `a11y_*`: https://svelte.dev/docs/svelte/compiler-warnings
- Keyed `{#each}`: https://svelte.dev/docs/svelte/each
