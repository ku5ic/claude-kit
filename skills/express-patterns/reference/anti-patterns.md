# Anti-patterns

Severity rubric: `skills/report-format`.

## `res.redirect` to a URL from the request

`failure`. The security guide says to check the target first. Its example parses `req.query.url` with `new URL` and answers 400 when the host isn't the expected one.

## User input that isn't filtered or sanitized

`failure`. The security guide says always to filter and sanitize it, and to use parameterized queries against SQL injection.

## A login route with no brute-force limit

`warning`. The security guide blocks by consecutive failures per username and IP, and by total failures per IP, with a library such as rate-limiter-flexible.

## Session cookies without `secure` and `httpOnly`, under the default name

`warning`. The security guide sets `secure` and `httpOnly`, scopes `domain`, `path`, and `expires`, and names the cookie something generic.

## `express-session`'s default MemoryStore in production

`warning`. Its docs say it isn't designed for production.

## No Helmet

`info`. The security guide adds `app.use(helmet())`. `app.disable('x-powered-by')` alone doesn't stop fingerprinting.

## A regular expression open to ReDoS

`warning`. The security guide points to `recheck` and `eslint-plugin-redos`.

## A synchronous function in a request handler

`warning`. The performance guide keeps synchronous calls to startup. `--trace-sync-io` finds them.

## `console.log` for production logging

`warning`. It's synchronous to a terminal or file. The performance guide uses `debug` for debugging and Pino for logs.

## An `uncaughtException` handler that keeps the process running

`warning`. The performance guide says to let it crash, under a process manager or the init system that restarts it.

## `NODE_ENV` not set to `production`

`warning`. Production mode caches templates and CSS and shortens error messages.

## An async route wrapped in `.catch(next)` on 5

`info`. 5 forwards a rejected promise to the error handler itself.
