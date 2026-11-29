# Anti-patterns

Severity levels: the report-format skill.

Contents: the server and client boundary (server modules and secrets in client code, props, context, heavy libraries), request data and caching (per-user cache entries, `force-static`, dynamic layouts, sync IO, mutations in render), navigation (`redirect` and `notFound` in `try`), data access, and assets (`<img>`, `ssr: false`).

## A module that imports `next/headers`, a database client, or `server-only`, reached from a `"use client"` file

`failure`. Every import of a client file joins the client bundle. A module marked `import "server-only"` fails the build when a Client Component imports it, so mark every module with secrets or server logic that way.

## `process.env.API_KEY` in a Client Component

`failure`. Only `NEXT_PUBLIC_` variables reach the client bundle, and any other is replaced with an empty string, with no error. Read secrets on the server, ideally only in the Data Access Layer.

## `process.env[name]` or `const env = process.env` for a `NEXT_PUBLIC_` value

`warning`. Dynamic lookups aren't inlined, and inlined `NEXT_PUBLIC_` values are frozen at build. Read each by its full name, and read a value that changes per deployment on the server after `await connection()`.

## `<ClientChart onPointClick={handlePoint} data={new Series(rows)} />` from a Server Component

`failure`. Props to a Client Component must be serializable by React, so a plain function, a class instance, or an object with a null prototype fails. Pass plain data, and Server Functions for callbacks.

## `createContext` or a context provider in a Server Component

`failure`. React context isn't supported in Server Components. Render the provider in a Client Component, as deep in the tree as it can go.

## A syntax highlighter, chart, or markdown parser rendered in a Client Component

`warning`. The library ships to the client in full. Render it in a Server Component and pass the output down.

## `"use cache"` around a function that reads `cookies()`, or a cache entry for per-user data

`failure`. A cached function returns the same output for the same arguments across requests, and on a dynamic route `cookies()` inside it can pass `next build` and fail under `next start`. Read request data outside the cached scope and pass the user-specific value as an argument, which joins the cache key, or use `"use cache: private"`. `unstable_cache` doesn't support request data either.

## `export const dynamic = "force-static"` over a page that reads `cookies()`

`failure`. Without Cache Components, `force-static` makes `cookies()`, `headers()`, and `useSearchParams()` return empty values, so the page renders with no session and no error. Use `dynamic = "error"` to fail on request data instead.

## `export const dynamic = "force-dynamic"` on a shared layout

`warning`. Without Cache Components, it renders every route under the layout per request; with them, any `dynamic` export fails the build. Leave shared layouts on `"auto"`, and set it on the page that needs it.

## `cookies()` or `searchParams` read in the root layout

`warning`. Without Cache Components, a request-time API opts the whole route into dynamic rendering, so in the root layout it makes the whole app dynamic. Read it in the page or component that needs it, inside `<Suspense>`.

## `Date.now()`, `Math.random()`, or `crypto.randomUUID()` in a prerendered component

`failure`. With Cache Components, these calls during prerender are a build error. Call `await connection()` first and wrap the component in `<Suspense>`, or move the value into a cached function.

## `cookies().set(...)` or `revalidatePath(...)` in a Server Component's render

`failure`. Next.js blocks setting cookies and revalidating during render, and mutations as a render side effect. Do them in a Server Action or a Route Handler.

## `try { redirect("/done") } catch {}`

`failure`. `redirect` and `notFound` throw to work, so a `catch` swallows them, and code after `redirect` never runs. Call them outside the `try` block, or rethrow with `unstable_rethrow`. A `notFound()` left in an un-awaited promise renders no not-found UI.

## `fetch("/api/user")` from a Server Component to the app's own Route Handler

`warning`. It adds a server request. Call the data function directly.

## Database access outside a `server-only` Data Access Layer

`warning`. Scattered access spreads authorization checks across the code. Put queries and `process.env` reads in one `server-only` module that checks authorization and returns only what callers need.

## `<img src="/hero.png" />`

`warning`. A raw image skips optimization, lazy loading, and size reservation. Use `next/image`.

Enforced by: `@next/next/no-img-element`, on by default as a warning in `eslint-config-next`.

## `dynamic(() => import("./Map"), { ssr: false })` in a Server Component

`failure`. `ssr: false` isn't allowed with `next/dynamic` in Server Components, and the build fails. Move the dynamic import into a Client Component.
