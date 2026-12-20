# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 16.5.2, 15.5.31 | Security release of 2026-12-15, with five high-severity fixes: credentials disclosed through Server Action redirects, a `distDir` served as static files, and denial of service in streaming `GET` handlers and Image Optimization. 16.4 and earlier 16.x get no patch | 16.5.2 or later, or 15.5.31 or later on 15 |
| 16.4 | Cache Components is recommended for every app, on by default in new `create-next-app` apps, and slated to become the default in 17 | Plan the move to `cacheComponents: true` with `partialPrefetching: true` (`next-config.md`) |
| 16.3 | `retry` is stable in `error.tsx`, after `unstable_retry` in 16.2 | `retry()` to re-fetch and re-render; `reset()` only clears the error state (`segment-files.md`) |
| 16.3 | `export const instant` opts a route into Instant Navigations, and `instant = false` allows a blocking route | Set `instant = false` on a route that must block |
| 16.0 | Synchronous `cookies()`, `headers()`, `draftMode()`, `params`, and `searchParams` are removed, and metadata image `params` and `id` are Promises | `await` each; run `npx @next/codemod@canary next-async-request-api .`, which the upgrade codemod doesn't run |
| 16.0 | `revalidateTag(tag)` with one argument is deprecated and a TypeScript error; `updateTag` and `refresh` are new, Server Actions only | `revalidateTag(tag, "max")`, `updateTag(tag)` for read-your-writes, `refresh()` for uncached data |
| 16.0 | `middleware` is renamed `proxy`, and Proxy runs on Node.js only | Rename with `npx @next/codemod@canary middleware-to-proxy .`; keep `middleware.ts` only where the Edge runtime is needed |
| 16.0 | Cache Components replaces `experimental.dynamicIO`, `experimental.useCache`, and the PPR flags; `cacheLife` and `cacheTag` drop the `unstable_` prefix; a segment exporting `dynamic`, `revalidate`, `fetchCache`, `dynamicParams`, or `runtime` fails the build with it on | Top-level `cacheComponents`, `cacheLife`, `cacheTag`, and no route segment config but `instant` |
| 16.0 | Turbopack is the default for `next dev` and `next build`, and a custom `webpack` config fails the build | Move the config to top-level `turbopack`. `--webpack` works only until 17, which removes webpack and is due in early 2027 |
| 16.0 | Every parallel route slot needs a `default.js`, or the build fails | Add `default.tsx` to each slot, returning `notFound()` where the slot has no fallback |
| 16.0 | `next lint` and the `eslint` config option are removed, and `next build` no longer lints | `eslint .` with `eslint-config-next` in a flat config (`tooling.md`) |
| 16.0 | `serverRuntimeConfig`, `publicRuntimeConfig`, AMP, and `unstable_rootParams` are removed | Environment variables in place of runtime config |
| 16.0 | `next/image`: `priority` is deprecated, `qualities` defaults to `[75]`, `minimumCacheTTL` to 4 hours, `maximumRedirects` to 3, local IPs are blocked, a local `src` with a query string needs `images.localPatterns` | `preload` or `loading="eager"`, and `images.remotePatterns` (`next-config.md`) |
| 16.0 | Node.js 20.9, TypeScript 5.1, and Safari 16.4 are the minimums | Raise `engines.node` and the toolchain before upgrading |
| 15.5 | `next lint` is deprecated; Node.js middleware and `typedRoutes` are stable; `next typegen` and the global `PageProps`, `LayoutProps`, and `RouteContext` helpers are new | `PageProps<"/blog/[slug]">` for page props, and `next typegen && tsc --noEmit` in CI |
| 15.3 | Turbopack config moves from `experimental.turbo` to top-level `turbopack` | Top-level `turbopack` |
| 15.0 | `cookies()`, `headers()`, `draftMode()`, `params`, and `searchParams` are async, with sync access warned | `await` them |
| 15.0 | `fetch`, `GET` Route Handlers, and the client router cache for page segments are no longer cached by default | `cache: "force-cache"`, `dynamic = "force-static"`, or `experimental.staleTimes` to opt back in |
| 15.0 | React 19 is the minimum for the App Router, and `useFormState` is `useActionState` | `useActionState` (react-patterns `reference/upgrades.md`) |
| 15.0 | `revalidatePath` or `revalidateTag` during render throws | Revalidate in a Server Action or Route Handler |
| 15.0 | `runtime = "experimental-edge"` errors, `serverComponentsExternalPackages` is `serverExternalPackages`, `@next/font` and `NextRequest` `geo` and `ip` are removed | `"edge"`, `serverExternalPackages`, and `next/font` |
| 14.1 | `useSearchParams` outside a `<Suspense>` boundary fails the build | Wrap the component that reads it in `<Suspense>` |
