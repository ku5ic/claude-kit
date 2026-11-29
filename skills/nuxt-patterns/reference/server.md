# server/

For files under `server/`: `server/api`, `server/routes`, `server/middleware`, `server/plugins`, and `server/utils`.

## `const body = await readBody(event)` written to the database unchecked

`failure`. Kit choice. Treat unvalidated input as a failure, not a warning. Validate the body, query, and params at the top of every handler with `readValidatedBody`, `getValidatedQuery`, or `getValidatedRouterParams` and a schema such as Zod or Valibot. `readBody` in a `GET` handler throws a 405.

## `throw createError({ statusCode: 400, message: "id required" })` in an API route

`warning`. A `message` passed to `createError` on an API route doesn't reach the client, so put the client-facing text in a short status text. On 4.3+, write `createError({ status: 400, statusText: "ID required" })`, since `statusCode` and `statusMessage` are deprecated there. Any uncaught error returns a 500.

## `server/middleware/auth.ts` that returns a response, or is the only access check

`failure`. Server middleware should only inspect or extend the request context or throw, since returning a value closes the request. Middleware and route rules aren't a security boundary, so enforce access control in each handler.

## `navigateTo("/login")` in a server route

`failure`. `navigateTo` doesn't work in Nitro routes. Use `sendRedirect`.

## `process.env.API_SECRET` in a handler

`warning`. Kit choice. Read it with `useRuntimeConfig(event).apiSecret`, passing the `event`, so the `NUXT_` environment override applies.

## `users.get.ts` and `users.post.ts` in `server/api/`

`info`. A file becomes a route under `/api/`, a method suffix matches only that method, and the file exports a `defineEventHandler`. `server/utils/` is auto-imported into server code, the `#server` alias works only inside `server/`, and types shared with the app go in `shared/types/`.

## `server/plugins/db.ts`

`info`. Nitro plugins run once at startup. Don't `await` a request to the app itself inside one, since requests wait for the plugin. On platforms that forbid I/O outside a request, such as Cloudflare Workers, open connections lazily.
