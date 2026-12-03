# Practices

Contents: data fetching (choosing an API, payloads, keys, lazy fetching, cookies), state (`useState`, Pinia, composables), rendering modes, and plugins.

## `$fetch` against `useFetch` against `useAsyncData`

`info`. Use `$fetch` in event handlers, `useFetch(url)` for an HTTP request during setup, and `useAsyncData(key, fn)` for other async work during setup. Both composables fetch once on the server and reuse the payload on the client, and neither needs `await`, which blocks client navigation.

## `const { data, status, error, refresh } = await useFetch(url)`

`info`. Read loading and failure from `status`. Every option takes a `ref` or `computed`, and a change refetches unless `watch` is `false`, but build a changing URL from a computed, since watching a value doesn't change the URL fetched. `pick` and `transform` don't stop the full response from being fetched.

## Keys for `useFetch` and `useAsyncData`

`info`. With no key, `useFetch` builds one from the URL, options, and call site, and `useAsyncData` from the file name and line, so two calls in different components have different keys. Pass the same explicit key to share data, especially inside custom composables.

## `useFetch(url, { lazy: true })`

`info`. Kit choice. Fetch data the first paint doesn't need, such as comments or recommendations, with `lazy: true` or `useLazyFetch`, and render the `status === "pending"` state. Awaiting a lazy call doesn't wait for the data.

## `$fetch("/api/me")` on the server, expecting the user's cookies

`info`. `useFetch` with a relative URL forwards the user's cookies through `useRequestFetch`. Plain `$fetch` on the server sends no browser cookies and passes none back, so forward them yourself, and `useRequestHeaders` returns an empty object in the browser.

## `const useCounter = () => useState("counter", () => 0)`

`info`. `useState` holds SSR-safe state shared within a request, serialized into the payload.

## `useState("counter")` with an explicit key, in a composable

`info`. Kit choice. Pass an explicit key rather than relying on the call-site key, and use `useState` in a composable for state a few components share, before reaching for Pinia.

## `npx nuxt add pinia`

`info`. Kit choice. Use Pinia for state many components read across the route tree, or that needs getters, shared actions, or devtools. Install it as the Nuxt module.

## `app/composables/useUser.ts`

`info`. Composables are auto-imported from the top level of `app/composables/` only, so re-export nested files from there. Keep their shared state in `useState`. Composables must run in a plugin, route middleware, or setup, before any `await` outside `<script setup>` and the `defineNuxt*` helpers.

## `ssr: false`, `nuxt generate`, or `routeRules` prerendering

`info`. Universal rendering is the default. `ssr: false` suits interactive apps that need no indexing, ships no server, and should come with `app/spa-loading-template.html`. Prerender content with `nuxt generate` or `routeRules: { "/docs/**": { prerender: true } }`, where pages not linked from a crawled page aren't found and data stays as of the build.

## Two Nuxt apps where one with `routeRules` would do

`info`. Kit choice. Mix rendering modes per route with `routeRules` before splitting the app into several projects.

## `defineNuxtPlugin(...)`

`info`. Plugins run during hydration in sequence, so a slow one blocks rendering. A composable that depends on the Vue lifecycle doesn't work in one, a provided `ref` isn't unwrapped in templates, and a directive must be registered on both client and server. Prefer composables to providing helpers.
