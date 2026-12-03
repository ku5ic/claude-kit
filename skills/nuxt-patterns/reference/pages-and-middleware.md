# Pages, layouts, and route middleware

For files under `pages/`, `layouts/`, and `middleware/`, in `app/` on Nuxt 4 or at the root on a v3 layout.

## `useRoute()` inside route middleware

`warning`. Read the next and previous routes from the `to` and `from` arguments, and avoid `useRoute()` there altogether. Check `to.path` before redirecting, or the redirect can loop.

## `navigateTo("/login")` without `return` in middleware

`failure`. `navigateTo` must be returned or awaited, or it runs without taking effect.

## Route middleware as the guard for `/api/*`

`failure`. Route middleware runs in the Vue part of the app, not for server routes. Guard server routes in the handler (`server.md`).

## `definePageMeta({ title: route.params.slug })`

`warning`. `definePageMeta` is extracted at build time, so it can't reference reactive data or functions with side effects. Use composables only inside its `middleware` and `validate`.

Enforced by: `nuxt/no-page-meta-runtime-values`, on by default in `@nuxt/eslint-config`.

## A page or layout with two root elements

`warning`. Pages and layouts need a single root element for route transitions, and an HTML comment counts as one. A `<NuxtLayout>` inside a page mustn't be its root.

## `app/middleware/auth.global.ts`

`info`. Inline middleware in `definePageMeta` covers one page, a named file in `app/middleware/` is opted into by name, and a `.global` suffix runs on every navigation. Only top-level files, or `index` files in subfolders, are registered. Route middleware runs on server and client, so scope a side effect with `import.meta.server` or `import.meta.client`.

Enforced by: `nuxt/prefer-import-meta`, on by default in `@nuxt/eslint-config`, for `process.server` and `process.client`.

## `definePageMeta({ validate: (route) => /^\d+$/.test(route.params.id) })`

`info`. `validate` runs before the page renders, and `false` falls through to another match or a 404. `app/layouts/default.vue` wraps every page unless `layout` names another or is `false`.
