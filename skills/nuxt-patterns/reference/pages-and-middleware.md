# Pages, layouts, and route middleware

For files under `pages/`, `layouts/`, and `middleware/`, in `app/` on Nuxt 4 or at the root on a v3 layout.

## `useRoute()` inside route middleware

`warning`. Read the next and previous routes from the `to` and `from` arguments, and avoid `useRoute()` there altogether. Check `to.path` before redirecting, or the redirect can loop.

## `navigateTo("/login")` without `return` in middleware

`failure`. `navigateTo` must be returned or awaited, or it runs without taking effect.

## Route middleware as the guard for `/api/*`

`failure`. Route middleware runs in the Vue part of the app, not for server routes. Guard server routes in the handler (`server.md`).

## A page or layout with two root elements

`warning`. Pages and layouts need a single root element for route transitions, and an HTML comment counts as one. A `<NuxtLayout>` inside a page mustn't be its root.

## `definePageMeta({ validate: (route) => /^\d+$/.test(route.params.id) })`

`info`. `validate` runs before the page renders, and `false` falls through to another match or a 404. `app/layouts/default.vue` wraps every page unless `layout` names another or is `false`.
