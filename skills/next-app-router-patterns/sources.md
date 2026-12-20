# next-app-router-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Next.js App Router docs: https://nextjs.org/docs/app
- Next.js blog: https://nextjs.org/blog
- Upgrading to 16: https://nextjs.org/docs/app/guides/upgrading/version-16
- Upgrading to 15: https://nextjs.org/docs/app/guides/upgrading/version-15
- npm dist-tags: https://registry.npmjs.org/-/package/next/dist-tags

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/-/package/next/dist-tags, https://nextjs.org/blog/next-16-4, https://nextjs.org/blog/next-16-3, https://nextjs.org/docs/app/guides/upgrading/version-16

- 16.5 (2026-12-02, latest 16.5.3 on 2026-12-17): `latest` on npm, with the security release in 16.5.2. Next.js 15 gets security fixes until 2027-01-31. Turbopack's garbage collector on by default; no deprecation or removal. https://nextjs.org/blog/next-16-5
- 16.4 (2026-10-06, last 16.4.6): Cache Components recommended for every app and the `create-next-app` default; `ensureStatic`, `navigation()`, `prefetch()`; `next analyze export`.
- 16.3 (2026-08-03): Instant Navigations and `instant`, `retry` stable in `error.tsx`, TypeScript 7 type checking. Older guidance removed 2026-12-02; see git history.

### Claims

- 16.5.3 latest: https://registry.npmjs.org/-/package/next/dist-tags
- `cacheComponents` and the previous model: https://nextjs.org/docs/app/api-reference/config/next-config-js/cacheComponents, https://nextjs.org/docs/app/guides/caching-without-cache-components
- Row gating: the Version lines in `skills/meta-skill/reference/pattern-skill-content.md`. Pages Router out of scope, react-patterns on top: kit choice, 909e23e9

## reference/upgrades.md

### Claims

- 16.5.2 and 15.5.31: https://nextjs.org/blog/december-2026-security-release. webpack removed in 17: https://nextjs.org/blog/deprecating-webpack-support-as-nextjs-moves-to-turbopack. Next.js 15 support: https://nextjs.org/support-policy
- 16.4 rows: https://nextjs.org/blog/next-16-4, https://nextjs.org/docs/app/getting-started/caching
- 16.3 rows (`retry`, `instant`): https://nextjs.org/blog/next-16-3, https://nextjs.org/docs/app/api-reference/file-conventions/error
- 16.0 rows: https://nextjs.org/docs/app/guides/upgrading/version-16, https://nextjs.org/blog/next-16, https://nextjs.org/docs/app/api-reference/functions/revalidateTag, https://nextjs.org/docs/app/guides/migrating-to-cache-components, https://nextjs.org/docs/app/api-reference/components/image
- 15.5 and 15.3 rows: https://nextjs.org/blog/next-15-5, https://nextjs.org/blog/next-15-3
- 15.0 rows: https://nextjs.org/blog/next-15, https://nextjs.org/docs/app/guides/upgrading/version-15
- 14.1 `useSearchParams` row: https://nextjs.org/blog/next-14-1

## reference/anti-patterns.md

### Claims

- `server-only`, the client module graph, empty env values: https://nextjs.org/docs/app/getting-started/server-and-client-components
- Dynamic env lookups, frozen `NEXT_PUBLIC_`, `connection()`: https://nextjs.org/docs/app/guides/environment-variables
- Secrets only in the Data Access Layer: https://nextjs.org/docs/app/guides/data-security
- Serializable props: https://react.dev/reference/rsc/use-client, https://nextjs.org/docs/app/getting-started/server-and-client-components
- Context in Server Components, deep providers: https://nextjs.org/docs/app/getting-started/server-and-client-components
- Heavy client libraries: https://nextjs.org/docs/app/guides/package-bundling
- Request data and `"use cache"`, the cache key, `use cache: private`: https://nextjs.org/docs/app/api-reference/directives/use-cache, https://nextjs.org/docs/app/getting-started/caching. `unstable_cache` and request data: https://nextjs.org/docs/app/api-reference/functions/unstable_cache
- `force-static`, `force-dynamic`, `dynamic = "error"`, shared layouts: https://nextjs.org/docs/app/guides/caching-without-cache-components
- Request-time APIs in the root layout: https://nextjs.org/docs/app/guides/production-checklist
- Sync IO in prerender: https://nextjs.org/docs/app/guides/migrating-to-cache-components
- Mutations in render: https://nextjs.org/docs/app/guides/data-security, https://nextjs.org/docs/app/api-reference/functions/cookies
- `redirect` and `notFound` in `try`: https://nextjs.org/docs/app/api-reference/functions/redirect, https://nextjs.org/docs/app/api-reference/functions/not-found
- Route Handlers from Server Components: https://nextjs.org/docs/app/guides/production-checklist
- Data Access Layer: https://nextjs.org/docs/app/guides/data-security
- `no-img-element`: https://nextjs.org/docs/messages/no-img-element, https://raw.githubusercontent.com/vercel/next.js/v16.5.3/packages/eslint-plugin-next/src/index.ts
- `ssr: false` in Server Components: https://nextjs.org/docs/app/guides/lazy-loading

## reference/practices.md

### Claims

- Server Components by default, `"use client"` placement, providers: https://nextjs.org/docs/app/getting-started/server-and-client-components, https://nextjs.org/docs/app/api-reference/directives/use-client
- Client-only features, `use` for `params`: https://nextjs.org/docs/app/getting-started/server-and-client-components, https://nextjs.org/docs/app/api-reference/file-conventions/page. `no-async-client-component`: https://nextjs.org/docs/messages/no-async-client-component
- `server-only` optional install: https://nextjs.org/docs/app/getting-started/server-and-client-components
- Serializable props, `children` slots: https://react.dev/reference/rsc/use-client, https://nextjs.org/docs/app/getting-started/server-and-client-components
- `"use cache"`, `cacheLife`, cache keys, deploys, `unstable_cache`: https://nextjs.org/docs/app/api-reference/directives/use-cache, https://nextjs.org/docs/app/getting-started/caching
- Runtime data and the blocking route: https://nextjs.org/docs/app/getting-started/caching, https://nextjs.org/docs/messages/blocking-route
- The previous model: https://nextjs.org/docs/app/guides/caching-without-cache-components
- `revalidatePath` and `revalidateTag`: https://nextjs.org/docs/app/api-reference/functions/revalidatePath, https://nextjs.org/docs/app/api-reference/functions/revalidateTag
- Suspense per section: https://nextjs.org/docs/app/api-reference/file-conventions/loading, https://nextjs.org/docs/app/getting-started/fetching-data
- `next/image`: https://nextjs.org/docs/app/api-reference/components/image
- `next/font`: https://nextjs.org/docs/app/guides/production-checklist. `google-font-display`: https://nextjs.org/docs/messages/google-font-display
- `next/dynamic`: https://nextjs.org/docs/app/guides/lazy-loading
- Bundle analysis: https://nextjs.org/docs/app/guides/package-bundling
- Runtimes: https://nextjs.org/docs/app/api-reference/file-conventions/route-segment-config/runtime, https://nextjs.org/docs/app/guides/caching-without-cache-components, https://nextjs.org/docs/app/api-reference/edge

## reference/server-actions.md

### Claims

- Reachable by `POST`, auth and authorization in each, IDOR: https://nextjs.org/docs/app/getting-started/mutating-data, https://nextjs.org/docs/app/guides/data-security
- Auth from cookies, not parameters: https://nextjs.org/docs/app/api-reference/directives/use-server, https://react.dev/reference/rsc/use-server
- Input validation and ownership, return values, 1 MB, sequential dispatch, stale action IDs: https://nextjs.org/docs/app/guides/server-actions
- Closure encryption: https://nextjs.org/docs/app/guides/data-security
- Expected errors as return values: https://nextjs.org/docs/app/getting-started/error-handling
- `"use server"` exports, Client Components, mutations only: https://nextjs.org/docs/app/getting-started/mutating-data, https://react.dev/reference/rsc/use-server
- Revalidation after a mutation, `updateTag`, `refresh`: https://nextjs.org/docs/app/getting-started/mutating-data, https://nextjs.org/docs/app/guides/server-actions, https://nextjs.org/docs/app/guides/migrating-to-cache-components

## reference/proxy.md

### Claims

- Rename, Node.js only, Edge in `middleware.ts`: https://nextjs.org/docs/app/guides/upgrading/version-16, https://nextjs.org/docs/app/api-reference/file-conventions/proxy
- `runtime` in Proxy fails the build: https://nextjs.org/docs/messages/middleware-to-proxy
- Matchers, `_next/data`, Server Functions, shared modules, keeping Proxy fast: https://nextjs.org/docs/app/api-reference/file-conventions/proxy, https://nextjs.org/docs/app/api-reference/file-conventions/loading
- Directives in Proxy: https://nextjs.org/docs/app/api-reference/directives/use-server, https://nextjs.org/docs/app/api-reference/directives/use-cache. `revalidatePath` in Proxy: https://nextjs.org/docs/app/api-reference/functions/revalidatePath

## reference/segment-files.md

### Claims

- `error.tsx`, `global-error.tsx`, narrowing `error`: https://nextjs.org/docs/app/api-reference/file-conventions/error
- `loading.tsx` scope, status 200, 1024 bytes: https://nextjs.org/docs/app/api-reference/file-conventions/loading. `noindex`: https://nextjs.org/docs/app/api-reference/functions/not-found
- Slots run regardless, dynamic slots: https://nextjs.org/docs/app/api-reference/file-conventions/parallel-routes
- Conflicting route groups: https://nextjs.org/docs/app/api-reference/file-conventions/route-groups
- `params`, `searchParams`, `PageProps`: https://nextjs.org/docs/app/api-reference/file-conventions/page
- `generateStaticParams`: https://nextjs.org/docs/app/api-reference/functions/generate-static-params
- `metadata` and `generateMetadata`: https://nextjs.org/docs/app/api-reference/functions/generate-metadata, https://nextjs.org/docs/app/api-reference/file-conventions/loading
- `route.ts` beside `page.ts`, `"use cache"` in handlers: https://nextjs.org/docs/app/getting-started/route-handlers
- Intercepting routes and modals: https://nextjs.org/docs/app/api-reference/file-conventions/intercepting-routes, https://nextjs.org/docs/app/api-reference/file-conventions/parallel-routes

## reference/next-config.md

### Claims

- `partialPrefetching`: https://nextjs.org/docs/app/getting-started/caching
- `remotePatterns`, `localPatterns`: https://nextjs.org/docs/app/api-reference/components/image. `images.domains`, local IPs: https://nextjs.org/docs/app/guides/upgrading/version-16
- `optimizePackageImports` defaults: https://nextjs.org/docs/app/api-reference/config/next-config-js/optimizePackageImports
- Taint: https://nextjs.org/docs/app/guides/data-security

## reference/tooling.md

### Claims

- eslint-config-next 16.5.3 and `core-web-vitals`: https://registry.npmjs.org/eslint-config-next/latest, https://raw.githubusercontent.com/vercel/next.js/v16.5.3/packages/eslint-plugin-next/src/index.ts, https://nextjs.org/docs/app/api-reference/config/eslint
- `next build` checks: https://raw.githubusercontent.com/vercel/next.js/v16.5.3/crates/next-custom-transforms/src/transforms/react_server_components.rs, https://raw.githubusercontent.com/vercel/next.js/v16.5.3/crates/next-custom-transforms/src/transforms/server_actions.rs, https://nextjs.org/docs/messages/slot-missing-default, https://nextjs.org/docs/app/api-reference/cli/next
- TypeScript in `next build`, `next typegen`, `typedRoutes`: https://nextjs.org/docs/app/api-reference/config/next-config-js/useTypeScriptCli, https://nextjs.org/docs/app/api-reference/config/typescript
- `next analyze`, @next/bundle-analyzer 16.5.3: https://nextjs.org/docs/app/guides/package-bundling, https://registry.npmjs.org/@next/bundle-analyzer/latest
