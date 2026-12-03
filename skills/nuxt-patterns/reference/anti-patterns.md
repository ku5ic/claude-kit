# Anti-patterns

Severity levels: the report-format skill.

Contents: data fetching (`$fetch` in setup, composables outside setup, reserved names, keys, handlers, header forwarding), state (module-level refs, unserializable state, secrets in state), server and app boundaries, hydration, errors, and head tags.

## `const posts = await $fetch("/api/posts")` at the top of `<script setup>`

`failure`. Without `useAsyncData` or `useFetch`, the data is fetched twice, once on the server and again on the client during hydration, which can cause hydration issues. Wrap it in `useFetch` or `useAsyncData`, and keep plain `$fetch` for event handlers.

## `useFetch` called in a click handler or a plain helper function

`failure`. `useFetch` and `useAsyncData` must be called directly in setup, a plugin, or route middleware, synchronously, except that `<script setup>`, `defineNuxtComponent`, `defineNuxtPlugin`, and `defineNuxtRouteMiddleware` allow them after an `await`. Use `$fetch` in event handlers.

## A local function named `useFetch`, or `useFetch` imported from `@vueuse/core`

`failure`. `useFetch`, `useAsyncData`, `useLazyFetch`, and `useState` are reserved names the compiler transforms. Name your own function otherwise, and suspect a VueUse import when `data` arrives as a string.

## `useAsyncData("user", () => fetchUser(route.params.id))` on a per-route page

`failure`. Kit choice. A static key shares one entry across every route. Use a key built from the param, `` `user-${id}` ``, or a reactive key. Calls sharing one key must agree on `handler`, `deep`, `transform`, `pick`, `getCachedData`, and `default`.

## `useAsyncData("cart", () => { store.load(); })`

`warning`. The handler must be side-effect free and return a truthy value, or the request may run again on the client. Return the data, and trigger side effects with `callOnce`.

## `useRequestFetch()` or forwarded headers sent to a third-party URL

`failure`. Headers, cookie and authorization included, are forwarded to every URL `useRequestFetch` gets. Call it only with URLs you trust, use `$fetch` with explicit headers for third-party APIs, and forward only the headers you need.

## `export const user = ref(null)` in a composable or plugin

`failure`. A ref defined outside setup is shared across requests on the server and can leak memory. Use `useState`, `const useUser = () => useState("user", () => null)`.

## `useState("client", () => new ApiClient())`

`failure`. `useState` values are serialized into the payload, so classes, functions, and symbols can't go in it. Keep instances out of state, in a plugin or a composable.

## A runtime config secret rendered or passed to `useState`

`failure`. Either exposes it to the client. Keep secrets in the top-level `runtimeConfig`, read them on the server, and expose only `runtimeConfig.public`.

## `import { db } from "~~/server/utils/db"` in a component or composable

`failure`. App code mustn't import server-only code, and server code mustn't import Vue app code. Call a `server/api` route with `useFetch` instead.

## `Math.random()`, `localStorage`, or `window.innerWidth` in rendered output

`warning`. Server and client render differently, and hydration warnings mark real bugs. Share a random value through `useState`, read cookies with `useCookie`, and render browser-only output in `<ClientOnly>` with a fallback or after `onMounted`.

## `useCookie("token", { secure: true })` on plain `http` in development

`warning`. Compliant clients won't send a `secure` cookie back over `http`, which can cause hydration errors. Set `secure` from the environment.

## `<NuxtErrorBoundary>` expected to catch a `useFetch` failure

`warning`. It doesn't catch errors that bypass the component tree: a direct `showError`, route middleware errors, and `useFetch` or `useAsyncData` failures. Handle those through `error` or `createError`.

## `useHead({ script: [{ innerHTML: userInput }] })`

`failure`. Head content from a user or another untrusted source needs `useHeadSafe`, which allows only safe attributes.
