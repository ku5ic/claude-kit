# Practices

Contents: the server and client boundary (Server Components by default, where `"use client"` goes, what crosses it, `server-only`), caching (Cache Components, the previous model, revalidation), streaming, the client bundle (`next/image`, `next/font`, `next/dynamic`, bundle analysis), and runtimes.

## `"use client"` on the interactive leaf

`info`. Layouts and pages are Server Components by default and don't add to the client bundle. `"use client"` marks a module and everything it imports and renders as client code, so put it on the files that define interactive components, not on large parts of the UI, and render providers as deep as they can go.

## State, effects, event handlers, or browser APIs in a component

`info`. These need a Client Component. A Client Component can't be `async`. Read `params` or a promise in it with React's `use`.

Enforced by: `@next/next/no-async-client-component`, on by default as a warning in `eslint-config-next`, for a default-exported component only.

## `import "server-only"` at the top of a module with secrets

`info`. A Client Component import of it then fails the build. Installing the `server-only` package is optional.

## Props from a Server Component to a Client Component

`info`. They must be serializable by React: primitives, plain objects, arrays, `Map`, `Set`, typed arrays, `Date`, promises read with `use`, JSX, and Server Functions. A Server Component can be the `children` of a Client Component, such as a cart inside a modal.

## `"use cache"` with `cacheLife` and `cacheTag`

`info`. With `cacheComponents: true`, cache an async function, component, or file with `"use cache"`, pair every directive with a `cacheLife`, since the implicit `default` profile applies without one, and tag it with `cacheTag` for invalidation. A cached function's key is the build, the function, and its serializable arguments, and with the default in-memory handler, entries may not be reused across serverless instances or deploys. For non-`fetch` data that must persist across deploys, `unstable_cache` stays the documented tool.

## `cookies()` or `searchParams` read in a component under Cache Components

`info`. Cached and deterministic content goes into the prerendered shell, and anything that reads `cookies()`, `headers()`, `searchParams`, `params`, or uncached data streams at request time inside `<Suspense>`. Without a boundary, the build reports a blocking route. Read request data outside `"use cache"` and pass it in as an argument.

## `fetch(url, { cache: "force-cache" })` with `cacheComponents` off

`info`. `fetch` isn't cached on 15+, so opt in with `cache: "force-cache"` or `next: { revalidate: N }`. A `fetch` with no `cache` option, reached before any request-time API, is fetched once at `next build`. Wrap non-`fetch` work in `unstable_cache` with a key, tags, and `revalidate`. The lowest `revalidate` across a route's layouts and page wins, and it must be a literal, `600` and not `60 * 10`.

## `revalidatePath(path)` and `revalidateTag(tag, profile)`

`info`. `revalidatePath` needs the `type` argument for a dynamic pattern such as `/product/[slug]`, takes the rewrite's destination, not its source, and with `"layout"` invalidates every nested layout and page. It doesn't clear tags other pages share, so revalidate those tags too. On 16, `revalidateTag(tag, "max")` is the recommended form, and a tag over 256 characters is never assigned. Neither can be called in a Client Component or Proxy.

## `<Suspense>` around each of a page's independent async sections

`info`. Wrap each async section in its own `<Suspense>`, close to the data it awaits, so each streams in when it's ready.

## `next/image` above the fold

`info`. Set `preload` or `loading="eager"`. `priority` is deprecated on 16, and `preload` doesn't combine with `loading` or `fetchPriority`. Every image needs `width` and `height` unless it's statically imported or uses `fill`, whose parent must be positioned.

## `next/font`

`info`. Load fonts with `next/font/google` or `next/font/local`, which host the files with the app's static assets and remove external requests.

Enforced by: `@next/next/google-font-display`, on by default as a warning in `eslint-config-next`, for a raw Google Fonts `<link>` only.

## `dynamic(() => import("./Chart"))`

`info`. `next/dynamic` defers a component until it renders. `ssr: false` works only in a Client Component, and a Server Component that dynamically imports a Client Component gets no automatic code splitting.

## `npx next analyze` before assuming a bundle is small

`info`. Run it under Turbopack, or `@next/bundle-analyzer` under webpack, and ask of the largest block whether it belongs on the client.

## `export const runtime = "edge"`

`info`. Node.js is the default and `"edge"` is deprecated, and with Cache Components the `runtime` export goes entirely, `"nodejs"` included. The `revalidate` segment config isn't available with `"edge"`. The Edge Runtime supports only part of the Node.js APIs, no ISR, and no `require`, and packages that use native Node.js APIs may not work, so use Node.js for a database driver, the file system, or a large package.
