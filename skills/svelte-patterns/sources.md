# svelte-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Svelte docs: https://svelte.dev/docs/svelte
- Svelte releases: https://github.com/sveltejs/svelte/releases
- Svelte changelog: https://github.com/sveltejs/svelte/blob/main/packages/svelte/CHANGELOG.md
- Svelte 5 migration guide: https://svelte.dev/docs/svelte/v5-migration-guide

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/svelte, https://github.com/sveltejs/svelte/releases, https://github.com/sveltejs/svelte/blob/main/packages/svelte/CHANGELOG.md

- 5.62 (2026-12-19): `latest` on npm. Deprecates legacy mode, `use:`, `class:`, and, in async mode, `{#await}`.
- 5.60 (2026-12-02): `bind:this` in custom renderers; no breaking entry. https://github.com/sveltejs/svelte/releases
- 5.59 (2026-11-20, latest 5.59.2 on 2026-11-25): an experimental custom renderer API. 5.58.1 made `getAbortSignal()` in async mode a before-`await` call, the only breaking entry since 5.0. No Svelte 6 prerelease yet.

### Claims

- 5.62.0 latest: https://registry.npmjs.org/svelte
- Runes and legacy mode: https://svelte.dev/docs/svelte/legacy-overview
- Row gating, TypeScript left to typescript-patterns: kit choice, 3ccac2e1

## reference/upgrades.md

### Claims

- 5.62 rows: https://github.com/sveltejs/svelte/releases/tag/svelte%405.62.0; replacements: https://svelte.dev/docs/svelte/@attach, https://svelte.dev/docs/svelte/class, https://svelte.dev/docs/svelte/await-expressions, https://svelte.dev/docs/svelte/v5-migration-guide
- 5.60.1 `{@debug}`: https://github.com/sveltejs/svelte/releases/tag/svelte%405.60.1; `$inspect`: https://svelte.dev/docs/svelte/$inspect
- 5.58.1, 5.59, 5.56, 5.41, 5.36 rows: https://github.com/sveltejs/svelte/blob/main/packages/svelte/CHANGELOG.md, https://svelte.dev/docs/svelte/await-expressions, https://svelte.dev/docs/svelte/$state. `{const}`: https://sveltejs.github.io/eslint-plugin-svelte/rules/no-at-const-tags/
- 5.29 attachments, `fromAction`: https://svelte.dev/docs/svelte/@attach, https://svelte.dev/docs/svelte/use
- 5.25 writable deriveds: https://svelte.dev/docs/svelte/$derived
- 5.20 `$props.id()`: https://svelte.dev/docs/svelte/$props
- 5.14 `$inspect.trace`: https://svelte.dev/docs/svelte/$inspect
- 5.13 `unmount` outros: https://svelte.dev/docs/svelte/imperative-component-api
- 5.53 boundaries on the server: https://github.com/sveltejs/svelte/releases/tag/svelte%405.53.0
- 5.7 `MediaQuery` and SSR, 5.5 snippet exports, 5.3 boundaries: https://github.com/sveltejs/svelte/blob/main/packages/svelte/CHANGELOG.md, https://svelte.dev/docs/svelte/svelte-reactivity, https://svelte.dev/docs/svelte/snippet, https://svelte.dev/docs/svelte/svelte-boundary
- 5.0 rows: https://svelte.dev/docs/svelte/v5-migration-guide, https://svelte.dev/docs/svelte/compiler-warnings, https://svelte.dev/docs/svelte/imperative-component-api, https://github.com/sveltejs/svelte/blob/main/packages/svelte/CHANGELOG.md
- `svelte/legacy` deprecated, legacy mode to be removed: https://svelte.dev/docs/svelte/svelte-legacy, https://svelte.dev/docs/svelte/legacy-overview

## reference/anti-patterns.md

### Claims

- `{@html}`: https://svelte.dev/docs/svelte/@html, https://svelte.dev/docs/svelte/v5-migration-guide (hydration not repaired). `no-at-html-tags`: https://sveltejs.github.io/eslint-plugin-svelte/rules/no-at-html-tags/
- `state_referenced_locally`, `node_invalid_placement_ssr`: https://svelte.dev/docs/svelte/compiler-warnings
- `$effect.root`: https://svelte.dev/docs/svelte/$effect
- `binding_property_non_reactive`: https://svelte.dev/docs/svelte/runtime-warnings. `bind:files`: https://svelte.dev/docs/svelte/bind
- `no-unnecessary-state-wrap`: https://sveltejs.github.io/eslint-plugin-svelte/rules/no-unnecessary-state-wrap/, https://svelte.dev/docs/svelte/svelte-reactivity
- Keys: https://svelte.dev/docs/svelte/each, https://svelte.dev/docs/svelte/runtime-errors. `require-each-key`: https://sveltejs.github.io/eslint-plugin-svelte/rules/require-each-key/
- Event syntax and delegation: https://svelte.dev/docs/svelte/compiler-errors, https://svelte.dev/docs/svelte/basic-markup
- `a11y_*`: https://svelte.dev/docs/svelte/compiler-warnings. svelte-check: https://raw.githubusercontent.com/sveltejs/language-tools/master/packages/svelte-check/README.md. `valid-compile`: https://sveltejs.github.io/eslint-plugin-svelte/rules/valid-compile/
- Destructuring, function arguments, class instances, `this`: https://svelte.dev/docs/svelte/$state, https://svelte.dev/docs/svelte/$derived. `prefer-svelte-reactivity`: https://sveltejs.github.io/eslint-plugin-svelte/rules/prefer-svelte-reactivity/
- Proxy identity: https://svelte.dev/docs/svelte/runtime-warnings
- `non_reactive_update`: https://svelte.dev/docs/svelte/compiler-warnings
- Effects syncing state, async tracking: https://svelte.dev/docs/svelte/$effect. `prefer-writable-derived`: https://sveltejs.github.io/eslint-plugin-svelte/rules/prefer-writable-derived/
- State writes in deriveds: https://svelte.dev/docs/svelte/$derived, https://svelte.dev/docs/svelte/runtime-errors
- Prop mutation, `$bindable` fallbacks: https://svelte.dev/docs/svelte/$props, https://svelte.dev/docs/svelte/$bindable
- `bind:this`: https://svelte.dev/docs/svelte/bind
- `children` conflicts: https://svelte.dev/docs/svelte/snippet
- Context reassignment: https://svelte.dev/docs/svelte/context
- Store placement: https://svelte.dev/docs/svelte/stores
- Boundaries and errors outside rendering: https://svelte.dev/docs/svelte/svelte-boundary

## reference/practices.md

### Claims

- `$state`, `$state.raw`, `$state.snapshot`: https://svelte.dev/docs/svelte/$state
- `$derived`, effects as an escape hatch: https://svelte.dev/docs/svelte/$derived, https://svelte.dev/docs/svelte/$effect
- `$effect` timing, `untrack`: https://svelte.dev/docs/svelte/$effect, https://svelte.dev/docs/svelte/svelte
- `$props`, rest, fallbacks, `$bindable`: https://svelte.dev/docs/svelte/$props, https://svelte.dev/docs/svelte/runtime-errors
- Snippets: https://svelte.dev/docs/svelte/snippet, https://svelte.dev/docs/svelte/@render
- Attachments: https://svelte.dev/docs/svelte/@attach
- `onMount`, deprecated update hooks: https://svelte.dev/docs/svelte/lifecycle-hooks
- `$inspect`, logging proxies: https://svelte.dev/docs/svelte/$inspect, https://svelte.dev/docs/svelte/runtime-warnings. `no-inspect`: https://raw.githubusercontent.com/sveltejs/eslint-plugin-svelte/main/packages/eslint-plugin-svelte/src/configs/flat/recommended.ts
- `bind:group`: https://svelte.dev/docs/svelte/bind
- `get(store)`: https://svelte.dev/docs/svelte/stores

## reference/rune-modules.md

### Claims

- Exporting reassigned state or deriveds: https://svelte.dev/docs/svelte/compiler-errors, https://svelte.dev/docs/svelte/svelte-js-files
- Module state on the server, context per request: https://svelte.dev/docs/kit/state-management, https://svelte.dev/docs/svelte/context
- Stores outside `.svelte` files: https://svelte.dev/docs/svelte/compiler-errors

## reference/tooling.md

### Claims

- eslint-plugin-svelte 3.24.1 and `recommended`: https://registry.npmjs.org/eslint-plugin-svelte/latest, https://raw.githubusercontent.com/sveltejs/eslint-plugin-svelte/main/packages/eslint-plugin-svelte/src/configs/flat/recommended.ts
- svelte-check 4.8.1: https://registry.npmjs.org/svelte-check/latest, https://raw.githubusercontent.com/sveltejs/language-tools/master/packages/svelte-check/README.md
- prettier-plugin-svelte 4.2.0: https://registry.npmjs.org/prettier-plugin-svelte/latest
