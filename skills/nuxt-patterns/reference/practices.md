# Practices

## `useFetch(url, { lazy: true })`

`info`. Kit choice. Fetch data the first paint doesn't need, such as comments or recommendations, with `lazy: true` or `useLazyFetch`, and render the `status === "pending"` state. Awaiting a lazy call doesn't wait for the data.

## `useState("counter")` with an explicit key, in a composable

`info`. Kit choice. Pass an explicit key rather than relying on the call-site key, and use `useState` in a composable for state a few components share, before reaching for Pinia.

## `npx nuxt add pinia`

`info`. Kit choice. Use Pinia for state many components read across the route tree, or that needs getters, shared actions, or devtools. Install it as the Nuxt module.

## Two Nuxt apps where one with `routeRules` would do

`info`. Kit choice. Mix rendering modes per route with `routeRules` before splitting the app into several projects.
