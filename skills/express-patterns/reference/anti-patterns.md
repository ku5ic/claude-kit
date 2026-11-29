# Anti-patterns

Severity levels: the report-format skill.

Contents: requests and responses (redirects, input, files, views, locals), errors and middleware, proxies and routers, sessions and cookies, uploads, and production (Helmet, ReDoS, sync calls, CPU work, logging, crashes, `NODE_ENV`, state).

## `res.redirect(req.query.url)`

`failure`. An open redirect to a phishing page. `res.location()` and `res.redirect()` put the URL in the `Location` header without validation, so check its host first.

```js
res.redirect(req.query.url); // wrong
if (new URL(req.query.url).host !== "example.com") return res.status(400).end(); // right, inside a try
```

## ``db.query(`SELECT * FROM users WHERE id = ${req.params.id}`)``, or unfiltered input in HTML

`failure`. The security guide says always to filter and sanitize input against XSS and command injection, and to use parameterized queries or prepared statements against SQL injection.

## `req.body.name.toString()` on an unvalidated body

`warning`. `req.body` and `req.query` take their shape from user input, so every property is untrusted and can be missing or of another type. Validate before use.

## `res.sendFile(req.params.name)` or `res.download(...)` with a user path

`failure`. Path traversal outside the intended directory. Pass the `root` option, which keeps a relative path, `..` included, inside that directory.

```js
res.sendFile(path.join(__dirname, "files", req.params.name)); // wrong
res.sendFile(req.params.name, { root: path.join(__dirname, "files") }); // right
```

## `res.render(req.query.view)`

`failure`. The `view` argument reads files and evaluates modules, so it must not come from the user.

## `res.locals[req.query.key] = value`

`warning`. Keys of `res.locals`, `app.locals`, and render locals from user input can change the view engine's behavior or open a path to XSS.

## A promise a handler starts and doesn't return or `await`

`failure`. Express never sees its rejection, which goes unhandled and crashes the process. On 5, return or `await` it, or end it with `.catch(next)`. On 4, Express catches no rejection, so every async handler passes its errors to `next()`, with `.catch(next)` or a `try` that calls `next(err)`.

Enforced by: typescript-eslint `@typescript-eslint/no-floating-promises`, on in `recommended-type-checked`.

## `app.use((err, req, res) => { ... })` with three arguments

`failure`. Express identifies an error handler by its four arguments. With three it runs as regular middleware and never handles an error, so keep `next` in the signature even when unused.

## An error handler that doesn't check `res.headersSent`

`warning`. An error after the response started needs the default handler, which closes the connection. Start with `if (res.headersSent) return next(err)`.

## Middleware that neither ends the response nor calls `next()`

`failure`. The request hangs and isn't garbage collected. This includes an error handler that doesn't call `next` and doesn't write the response.

## `next(err)` called more than once for one request

`info`. The default error handler runs even with a custom one in place.

## `app.set('trust proxy', true)`

`warning`. Unless the last trusted proxy overwrites `X-Forwarded-For`, `X-Forwarded-Host`, and `X-Forwarded-Proto`, a client sets `req.ip`, `req.hostname`, and `req.protocol` to any value. A hop count has the same risk when a shorter path to the app exists.

## `app.use('/admin/users', requireAdmin)` guarding a sub-app mounted at `/admin`

`warning`. Apply middleware that protects a mounted sub-app to the sub-app's full mount path.

## `app.set('strict routing', true)` after the router exists

`info`. `strict routing` and `case sensitive routing` are read once, when the app creates its router. Set them first.

## `router.use(mw)` expected to run only for that router's routes

`warning`. Middleware runs by the path it's attached to, so middleware added through one router can run for another router's matching routes.

## `decodeURIComponent(req.params.id)`

`info`. Express already decodes `req.params` with `decodeURIComponent`, so a second decode throws `URIError` on a value that decoded to a bare `%`.

## A sub-router reading `req.params` from its parent's path

`warning`. `express.Router()` defaults `mergeParams` to false, so the parent's params are missing. Pass `{ mergeParams: true }`.

## `app.post('/login', ...)` with no brute-force limit

`warning`. Block by consecutive failures per username and IP, and by total failures per IP over a long period, with a library such as rate-limiter-flexible.

## A session cookie without `secure`, under the default name

`warning`. `express-session` defaults `secure` to false and `sameSite` to false, and names the cookie `connect.sid`, which fingerprints the server. Set `secure` and `httpOnly`, scope `domain`, `path`, and `expires`, and choose a generic name.

## `express-session`'s default `MemoryStore` in production

`warning`. It leaks memory under most conditions and doesn't scale past one process. Use a production session store.

## `session({ secret: 'keyboard cat' })`

`warning`. The secret signs the session ID with HMAC-256, so it needs at least 32 bytes of entropy, read from the environment, never the repository. Rotate it with an array, the new secret first and the previous ones after it.

## `session({ secret })` without `resave` and `saveUninitialized`

`info`. Their default of `true` is deprecated. Set both, usually `resave: false`.

## A secret in a signed cookie, or in `cookie-session`

`warning`. Signing prevents tampering and doesn't hide the value, and `cookie-session` data is visible to the client. Keep secret data server-side with `express-session`.

## `res.clearCookie('sid')` with options that differ from `res.cookie()`

`warning`. Browsers clear the cookie only when the options match those it was set with, `expires` and `maxAge` aside.

## `app.use(multer().any())`, or multer as global middleware

`warning`. A user can upload files to a route that never handles them. Mount multer only on routes that process the upload.

## `multer({ storage })` without `limits`

`warning`. `fileSize`, `files`, and `fields` default to Infinity. Set them against denial of service.

## `multer.memoryStorage()` for large or many uploads

`warning`. The app can run out of memory. Write large uploads to disk.

## `file.originalname` in a stored filename

`warning`. It's client-supplied, with path segments under `preservePath`. Normalize or validate it, or generate the name.

## No `app.use(helmet())`

`info`. `app.use(helmet())` sets protective headers. `app.disable('x-powered-by')` alone doesn't stop fingerprinting, nor do the default 404 and error responses, which a custom not-found and error handler replace.

## `/^(a+)+$/.test(req.query.q)` and other regexps open to ReDoS

`warning`. The security guide checks patterns with `recheck`, or its ESLint rule.

Enforced by: `eslint-plugin-redos` `redos/no-vulnerable`, off until the plugin is added; `eslint-plugin-security` `detect-unsafe-regex`, on in its `recommended`.

## A synchronous call such as `fs.readFileSync` in a request handler

`warning`. The performance guide says always to use the asynchronous version in production. Keep synchronous calls to startup, and find them with `--trace-sync-io` outside production.

Enforced by: `eslint-plugin-n` `n/no-sync` with `allowAtRootLevel: true`, off by default.

## `sharp(req.body).resize(...)` or other CPU-heavy work in a request handler

`warning`. Image processing, large payload parsing, or cryptography blocks the event loop and slows every request. Dispatch it to a fixed worker pool created at startup, with a library such as piscina.

## `console.log` for production logging

`warning`. It's synchronous to a terminal or a file. Use `debug` for debugging and a logger such as Pino for app activity.

Enforced by: ESLint `no-console`, off by default.

## A `process.on('uncaughtException')` handler that keeps the process running

`failure`. The process state is unreliable after an uncaught exception. Let it crash, and restart it with a process manager, or the init system.

## `NODE_ENV` not set to `production`

`warning`. `app.get('env')` defaults to `development`, so templates and CSS aren't cached and the default error handler sends the stack trace to the client.

## `const sessions = new Map()` at module level under cluster or several instances

`warning`. Each process has its own memory, so state kept in application code isn't shared. Keep it in a store.
