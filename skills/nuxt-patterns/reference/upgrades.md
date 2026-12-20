# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 4.7 | Security fix: a repeated or encoded leading slash bypassed route rules on catch-all pages (GHSA-vrh2-cfcx-c3fg), and a page's route rules didn't cover its `_payload.json` (GHSA-jxc9-w3j6-pwp2). Nuxt 3 gets no fix | 4.7 or later; never let a route rule be the only access check |
| 4.7 | Nitro v3 is opt-in by adding `nitro` to dependencies, behind the default `nitroLegacy` layer; under v3, `/blog/*` also matches nested paths, multi-wildcard rules error, and server imports must be in the project's `package.json` | Test Nitro v3 with `nitroLegacy: false` before relying on it, and add every server dependency to `package.json` |
| 4.7 | Vue must be at least 3.5.46 | Raise `vue` with `nuxt` |
| 4.7 | `<NuxtClientFallback>` is deprecated, and `@nuxt/rspack-builder` is replaced by `@nuxt/rsbuild-builder` | `<NuxtErrorBoundary retry-on-client>`, and `@nuxt/rsbuild-builder` |
| 4.6.4 | `cache`, `swr`, and `isr` route rules cache only `GET` and `HEAD`, and skip responses that set cookies or send `private` or `no-store` | Don't rely on caching a `POST` or a response that sets a cookie |
| 4.6 | Node.js `^22.22.3`, `^24.15.0`, or `>=26` is required, and `nuxt init` and Nuxt 2 bridge support are removed | Raise Node before upgrading |
| 4.5.1 | Route rules match case-insensitively, and 4.4.0 to 4.5.0 could leak a cached `_payload.json` across users | Upgrade to at least 4.5.1 and purge CDN caches; set `router.options.sensitive: true` to keep case-sensitive matching |
| 4.5 | Vite 8 and Unhead v3 are the defaults, and `useHead` no longer accepts a Promise | Resolve data before passing it to `useHead` |
| 4.3 | `createError` takes `status` and `statusText`; `statusCode` and `statusMessage` are deprecated before Nuxt 5 | `createError({ status: 404, statusText: "Not Found" })` |
| 4.0 | The app's source moves to `app/` (`app/pages`, `app/components`, `app/composables`), while `server/`, `shared/`, `public/`, and `content/` stay at the root | Move the folders, or set `srcDir: "."` to keep the v3 layout |
| 4.0 | `useAsyncData` and `useFetch` share refs between calls with the same key, return `data` as a `shallowRef`, default `data` and `error` to `undefined`, and set `pending` only while the status is pending | Check `=== undefined`, pass `deep: true` where nested mutation must react, and read `status` |
| 4.0 | `dedupe` takes `"cancel"` or `"defer"`, not a boolean, and `getCachedData` runs on every fetch with a `cause` | `dedupe: "cancel"`, and branch on `cause` in `getCachedData` |
| 4.0 | `window.__NUXT__` is removed | `useNuxtApp().payload` |
| 4.0 | Unhead v2 drops `vmid`, `hid`, `children`, and `body` in `useHead` | Replace them as the Unhead v2 migration describes, or set `unhead.legacy` |
| 4.0 | Top-level `generate` options are removed | `nitro.prerender.routes` and `ignore` |
| 4.0 | TypeScript splits app, server, node, and shared projects, `noUncheckedIndexedAccess` is on, and type augmentations must sit in `app/`, `server/`, or `shared/` | Move augmentations into the folder whose code uses them |
| 4.0 | Node.js `^20.19.0` or `>=22.12.0` is required | Raise Node before upgrading |
| 3.16 | Unhead v2: `@unhead/vue` imports go through Nuxt's auto-imports | Import `useHead` from the auto-imports or `#app/composables/head` |
| 3.10 | TypeScript `moduleResolution: "bundler"` is the default | Fix imports the old resolution allowed, or set `future.typescriptBundlerResolution: false` |
