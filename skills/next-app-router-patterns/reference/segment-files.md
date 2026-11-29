# Segment files

For `page`, `layout`, `loading`, `error`, `global-error`, `default`, `not-found`, and `route` files under `app/`.

## `error.tsx` in the same folder as the `layout.tsx` that throws

`warning`. `error.tsx` must be a Client Component, and it wraps the segment's page and children, not the `layout.tsx` or `template.tsx` above it in the same segment. Catch root layout errors with `global-error.tsx`.

## `global-error.tsx` without `<html>` and `<body>`

`failure`. It replaces the root layout when active, so it renders its own `<html>` and `<body>`. Global styles aren't included, and `metadata` and `generateMetadata` exports aren't supported.

## `error.message` read in `error.tsx` without a check

`warning`. The value may not be an `Error`, and a Server Component error reaches the client as a generic message with a `digest`. Narrow `error` before reading `message` or `digest`.

## `loading.tsx` expected to cover the segment's own layout

`warning`. `loading.tsx` wraps the page and the segments below it in `<Suspense>`, not the segment's `layout.tsx`, `template.tsx`, or `error.tsx`. A layout that awaits uncached or runtime data blocks the navigation, so move that fetch into the page or into its own `<Suspense>`.

## `notFound()` inside a page that already streamed

`warning`. A streamed page response starts with status 200, and the initial headers set it for the rest of the response. Under Cache Components a request-time `notFound()` inside the page keeps 200 and adds `noindex`. Run the check before streaming starts, in Proxy or at prerender, to return a 404.

## A streamed page under 1 KB

`info`. Some browsers show nothing until the response passes 1024 bytes, which affects only very small pages.

## A layout that renders `@admin` only for admins

`failure`. Every slot renders on the server whatever the layout returns, so `@admin/page.tsx` runs its data fetches for every user. Authorize inside each slot's page or in the Data Access Layer. If one slot is dynamic, every slot at that level must be.

## `(marketing)/about/page.tsx` beside `(shop)/about/page.tsx`

`failure`. Route groups don't add to the URL, so both resolve to `/about`, which errors. Keep each URL in one group.

## `export default async function Page({ params })`

`info`. On 15+, `params` and `searchParams` are Promises, so await them, and type the props with `PageProps<"/blog/[slug]">`. `searchParams` is a request-time API that makes the page dynamic, and it's a plain object, not `URLSearchParams`. A catch-all segment's param is a `string[]`.

## `generateStaticParams` returning `[]`

`warning`. With Cache Components, a dynamic route's `generateStaticParams` must return at least one param, or the build fails, and `dynamicParams` isn't available. Without them, it must return an array, or the route renders dynamically.

## `export const metadata` beside `export async function generateMetadata`

`failure`. A segment can export only one of them, and neither from a `"use client"` file. Next.js resolves `generateMetadata` before streaming for crawlers that read static HTML, and streams it for others.

## `route.ts` in the same folder as `page.tsx`

`failure`. A segment can't have both. `GET` handlers aren't cached by default on 15+, and `"use cache"` can't sit directly in a handler body, so extract it into a helper function.

## A photo modal over the gallery that survives a refresh

`info`. Combine an intercepting route, `(.)photo`, with a parallel route slot, so a client navigation shows the modal and a refresh or direct visit renders the full page. `(..)` matches one level up and `(...)` from the root.
