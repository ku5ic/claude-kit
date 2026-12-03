# nuxt.config.*

## `runtimeConfig: { apiSecret: process.env.API_SECRET }`

`failure`. Values in `nuxt.config`, those read from `process.env` included, are written into the server build output, readable by anyone who can read the project files. Leave private values empty and provide them with `NUXT_` environment variables, `NUXT_API_SECRET` for `apiSecret`. A built server doesn't read `.env`.

## A `runtimeConfig` key the code reads but `nuxt.config` doesn't declare

`warning`. Custom runtime config keys must be declared, and only a matching `NUXT_` variable overrides one. Only `runtimeConfig.public` and `app` reach the client, `NUXT_PUBLIC_API_BASE` for `public.apiBase`, and keys under `app` are reserved for Nuxt.

## `routeRules: { "/admin/**": { ssr: false } }` as the admin's protection

`failure`. Route rules aren't a security measure, so don't use them for endpoints that need authorization. Check access in the server handler.

## `routeRules` with `swr`, `isr`, `prerender`, `redirect`, or `headers`

`info`. `prerender: true` builds static HTML, `ssr: false` makes a route client-only, `swr: 60` caches with stale-while-revalidate for that many seconds (`true` sends no max age), and `isr` adds the response to the CDN cache on platforms that support it. Hybrid rendering isn't available with `nuxt generate`.

## `prerender: true` on data that changes

`warning`. Kit choice. Pair it with `swr` or `isr` rather than leaving the build-time copy in place until the next deploy.
