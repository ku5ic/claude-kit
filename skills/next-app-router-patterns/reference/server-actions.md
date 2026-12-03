# Server Functions and Server Actions

A Server Function is an async function the client calls over the network, as a `POST`. A Server Action is one used for a mutation, passed to `<form action={fn}>` or `<button formAction={fn}>`, which React runs in a Transition.

## `export async function deletePost(id)` with no auth check inside

`failure`. Every exported Server Function is reachable by a direct `POST`, even one nothing imports, and a page-level, layout-level, or Proxy check doesn't cover it. Verify authentication, and authorization for the specific resource, inside every Server Function, which also blocks insecure direct object references.

## `export async function update(token, data)` with the token as a parameter

`failure`. Arguments are fully client-controlled. Read authentication from cookies or headers inside the function.

## `const title = formData.get("title")` written straight to the database

`failure`. `FormData`, query parameters, and headers are untrusted. Validate every field with a schema library such as Zod, and check ownership too, since a well-formed object can still name a row the caller doesn't own.

## `return await db.user.findUnique({ where: { id } })`

`warning`. Return values are serialized to the client. Return only the fields the UI renders, shaped in a Data Access Layer.

## `async function save() { "use server"; use(apiKey) }` closing over a secret

`warning`. Next.js encrypts closed-over values, but the docs advise against relying on encryption alone. Read the secret inside the action on the server.

## `throw new Error("Email taken")` for an expected validation failure

`warning`. Model expected errors as return values and show them with `useActionState`, and keep `throw` for unexpected failures, which go to the nearest error boundary.

## `await Promise.all([saveA(), saveB()])` to run Server Actions in parallel

`warning`. Next.js dispatches Server Actions one at a time per client. Do the work in one action.

## `formData.get("file")` for an upload over 1 MB

`info`. Action requests are capped at 1 MB by default. Raise `serverActions.bodySizeLimit` where larger bodies are expected.

## "Failed to find Server Action" after a deploy

`info`. A client still on the previous build can call an action ID that no longer exists, which fails with "Failed to find Server Action".

## `"use server"` at the top of a file or of an async function

`info`. At the top of a file, every export must be an async function. A Client Component can't define an inline Server Function, and imports one from a `"use server"` file. Server Functions are for mutations, not data fetching.

## `revalidatePath`, `updateTag`, `redirect`, and `refresh` after a mutation

`info`. Revalidate before `redirect`, since nothing after `redirect` runs. `updateTag(tag)` gives read-your-writes and throws outside a Server Action. `revalidateTag(tag, "max")` refreshes in the background and doesn't re-render in the action's response. `refresh()` refetches the current route without revalidating tagged data.
