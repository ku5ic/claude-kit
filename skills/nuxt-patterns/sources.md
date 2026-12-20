# nuxt-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Nuxt docs: https://nuxt.com/docs/4.x
- Upgrade guide: https://nuxt.com/docs/4.x/getting-started/upgrade
- Nuxt blog: https://nuxt.com/blog
- Roadmap: https://nuxt.com/docs/4.x/community/roadmap
- Nitro: https://nitro.build/docs

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/-/package/nuxt/dist-tags, https://nuxt.com/blog/v4-7, https://nuxt.com/blog/v4-6, https://github.com/nuxt/nuxt/releases/tag/v4.6.4, https://nuxt.com/docs/4.x/getting-started/upgrade

- 4.7 (2026-11-23, latest 4.7.1 on 2026-11-30): opt-in Nitro v3, Vue 3.5.46 minimum, validated `runtimeConfig`, `typescript.typeCheck`. Nuxt 5.0.0-alpha.0 shipped 2026-12-15, with no stable release.
- 4.6 (2026-10-05, 4.6.4 on 2026-11-02): Node 22.22.3 or later, `nuxt/server`, `serialize: false`; 4.6.4 caches only `GET` and `HEAD` in route rules. 4.5.1 (2026-07-27) fixed case-sensitive route rules and a cached payload leak.
- 4.0 (2025-07-15): `app/` directory, shared data keys, shallow `data`, `undefined` defaults, removed `window.__NUXT__`, Unhead v2, TypeScript project split. Nuxt 3 reached end of life on 2026-07-31.

### Claims

- 4.7.1 latest, 5.0.0-alpha.0: https://github.com/nuxt/nuxt/releases/tag/v5.0.0-alpha.0, https://registry.npmjs.org/-/package/nuxt/dist-tags
- Nuxt 3 end of life: https://nuxt.com/docs/4.x/community/roadmap
- Row gating, vue-patterns on top: kit choice, 9786c284

## reference/upgrades.md

### Claims

- 4.7 route rule advisories: https://github.com/nuxt/nuxt/security/advisories/GHSA-vrh2-cfcx-c3fg, https://github.com/nuxt/nuxt/security/advisories/GHSA-jxc9-w3j6-pwp2
- 4.7 rows: https://nuxt.com/blog/v4-7, https://github.com/nuxt/nuxt/releases/tag/v4.7.0
- 4.6.4 route rules: https://github.com/nuxt/nuxt/releases/tag/v4.6.4
- 4.6 Node and CLI: https://nuxt.com/blog/v4-6
- 4.5.1 security: https://nuxt.com/blog/v4-5-security
- 4.5 Vite 8 and Unhead v3: https://nuxt.com/blog/v4-5
- 4.3 `createError` naming: https://nuxt.com/blog/v4-3
- 4.0 rows: https://nuxt.com/docs/4.x/getting-started/upgrade, https://nuxt.com/blog/v4
- 3.16 Unhead v2: https://nuxt.com/blog/v3-16
- 3.10 bundler resolution: https://nuxt.com/blog/v3-10

## reference/anti-patterns.md

### Claims

- `$fetch` in setup fetches twice: https://nuxt.com/docs/4.x/api/utils/dollarfetch, https://nuxt.com/docs/4.x/getting-started/data-fetching
- Composables in setup, and after `await` only in `<script setup>` and the `defineNuxt*` helpers: https://nuxt.com/docs/4.x/api/composables/use-fetch, https://nuxt.com/docs/4.x/guide/concepts/auto-imports
- Reserved names: https://nuxt.com/docs/4.x/api/composables/use-fetch
- Per-route keys: kit choice, 9786c284. Consistent options: https://nuxt.com/docs/4.x/getting-started/data-fetching
- Side-effect-free, truthy handlers, `callOnce`: https://nuxt.com/docs/4.x/api/composables/use-async-data, https://nuxt.com/docs/4.x/getting-started/data-fetching
- `useRequestFetch` and header proxying: https://nuxt.com/docs/4.x/api/composables/use-request-fetch, https://nuxt.com/docs/4.x/getting-started/data-fetching
- Module-level refs: https://nuxt.com/docs/4.x/getting-started/state-management
- Serializable state: https://nuxt.com/docs/4.x/api/composables/use-state
- Secrets in rendered output or state: https://nuxt.com/docs/4.x/guide/going-further/runtime-config
- App and server imports: https://nuxt.com/docs/4.x/directory-structure/server
- Hydration causes and fixes: https://nuxt.com/docs/4.x/guide/best-practices/hydration
- `secure` cookies: https://nuxt.com/docs/4.x/api/composables/use-cookie
- `NuxtErrorBoundary` limits: https://nuxt.com/docs/4.x/getting-started/error-handling
- `useHeadSafe`: https://nuxt.com/docs/4.x/api/composables/use-head

## reference/practices.md

### Claims

- Choosing an API, no `await` needed: https://nuxt.com/docs/4.x/getting-started/data-fetching, https://nuxt.com/docs/4.x/api/composables/use-fetch
- Return values, reactive options, `pick` and `transform`: https://nuxt.com/docs/4.x/api/composables/use-fetch, https://nuxt.com/docs/4.x/getting-started/data-fetching
- Auto keys: https://nuxt.com/docs/4.x/api/composables/use-fetch, https://nuxt.com/docs/4.x/api/composables/use-async-data
- Lazy fetching for non-critical data: kit choice, 9786c284. `useLazyFetch`: https://nuxt.com/docs/4.x/api/composables/use-lazy-fetch
- Cookies during SSR: https://nuxt.com/docs/4.x/getting-started/data-fetching, https://nuxt.com/docs/4.x/api/utils/dollarfetch, https://nuxt.com/docs/4.x/api/composables/use-request-headers
- `useState`: https://nuxt.com/docs/4.x/api/composables/use-state. Explicit keys, `useState` before Pinia: kit choice, 9786c284
- Pinia module: https://nuxt.com/docs/4.x/getting-started/state-management. When to use it: kit choice, 9786c284
- Composables directory: https://nuxt.com/docs/4.x/directory-structure/app/composables, https://nuxt.com/docs/4.x/guide/concepts/auto-imports
- Rendering modes, SPA loading template, prerender crawling and staleness: https://nuxt.com/docs/4.x/guide/concepts/rendering, https://nuxt.com/docs/4.x/getting-started/prerendering. Per-route rules before splitting: kit choice, 9786c284
- Plugins: https://nuxt.com/docs/4.x/directory-structure/app/plugins, https://nuxt.com/docs/4.x/guide/best-practices/performance

## reference/server.md

### Claims

- Validation helpers, `readBody` in `GET`: https://nuxt.com/docs/4.x/directory-structure/server. Severity: kit choice, 9786c284
- `createError` messages and naming: https://nuxt.com/docs/4.x/api/utils/create-error, https://nuxt.com/blog/v4-3
- Middleware returns, no security boundary: https://nuxt.com/docs/4.x/directory-structure/server, https://nitro.build/docs/routing
- `navigateTo` in Nitro: https://nuxt.com/docs/4.x/api/utils/navigate-to
- `useRuntimeConfig(event)`: kit choice, 9786c284. https://nuxt.com/docs/4.x/guide/going-further/runtime-config
- Routes, suffixes, utils, `#server`, `shared/types`: https://nuxt.com/docs/4.x/directory-structure/server
- Nitro plugins: https://nitro.build/docs/plugins

## reference/pages-and-middleware.md

### Claims

- `to` and `from`, redirect loops, registration, global suffix: https://nuxt.com/docs/4.x/directory-structure/app/middleware
- Returning `navigateTo`: https://nuxt.com/docs/4.x/api/utils/navigate-to
- Route middleware and server routes: https://nuxt.com/docs/4.x/getting-started/routing
- `definePageMeta` limits, single roots: https://nuxt.com/docs/4.x/directory-structure/app/pages. `no-page-meta-runtime-values`, `prefer-import-meta`: https://nuxt.com/modules/eslint/plugin
- Layouts: https://nuxt.com/docs/4.x/directory-structure/app/layouts
- `validate`: https://nuxt.com/docs/4.x/api/utils/define-page-meta

## reference/nuxt-config.md

### Claims

- Runtime config in the build output, `NUXT_` variables, `.env`, declared keys, public keys: https://nuxt.com/docs/4.x/guide/going-further/runtime-config
- Route rules and security, options, `nuxt generate`: https://nuxt.com/docs/4.x/guide/concepts/rendering. `swr` or `isr` with `prerender`: kit choice, 9786c284

## reference/tooling.md

### Claims

- @nuxt/eslint 1.17.0 and its configs: https://registry.npmjs.org/@nuxt/eslint/latest, https://nuxt.com/modules/eslint, https://github.com/nuxt/eslint/tree/main/packages/eslint-config/src/configs
- `nuxt typecheck`, `typescript.typeCheck`: https://nuxt.com/docs/4.x/api/commands/typecheck, https://nuxt.com/docs/4.x/guide/concepts/typescript
- Dev diagnostics: https://raw.githubusercontent.com/nuxt/nuxt/v4.7.0/packages/nuxt/src/app/diagnostics/data.ts
