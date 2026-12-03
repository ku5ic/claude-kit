# proxy.ts

The rename from `middleware` is in `upgrades.md`.

## `export const runtime = "nodejs"` in `proxy.ts`

`failure`. Route segment config isn't allowed in a Proxy file, and the build fails, even for `"nodejs"`.

## `proxy.ts` with no `matcher`

`warning`. Proxy then runs on every request, `_next/static`, `_next/image`, and `public/` assets included, so auth logic or redirects can block CSS, JS, and images. Exclude those paths with a negative matcher, and expect Proxy to run on `_next/data` regardless.

## `matcher: [prefix + "/:path*"]`

`warning`. Matcher values must be constants, analyzed at build, and dynamic values are ignored. Each `source` starts with `/` and matches from the start of the path.

## `if (!session) return NextResponse.redirect(login)` in Proxy as the only check

`failure`. Server Functions are `POST` requests to the route that uses them, so a matcher that excludes a path also skips its Server Functions, and a refactor can drop coverage silently. Authorize inside every Server Function (`server-actions.md`).

## A module-level `Map` or global shared with the app

`warning`. Don't rely on modules or globals shared between Proxy and the app.

## `"use cache"`, `"use server"`, or `revalidatePath` in `proxy.ts`

`warning`. Proxy applies no directive transforms, so both directives do nothing there, and `revalidatePath` and `revalidateTag` can't be called from it.

## `await fetch(cmsUrl)` inside `proxy.ts`

`info`. Keep Proxy fast. Use it for checks that set the response status before streaming, such as a 404 rewrite, and fetch content in the page.
