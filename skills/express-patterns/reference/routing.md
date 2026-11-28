# Routing and middleware

## Middleware

- Middleware runs in the order it's registered. One that doesn't end the response calls `next()`, or the request hangs. `next('route')` and `next('router')` skip ahead.
- An error handler takes four arguments, `(err, req, res, next)`, and is registered after the routes. When `res.headersSent` is true, it calls `next(err)`.
- In 5, a rejected promise or a throw in an async handler reaches the error handler as if `next(err)` were called.
- The default error handler hides the stack trace only when `NODE_ENV` is `production`.

## Routers

- `express.Router()` is a mini-app, mounted with `app.use('/path', router)`.
- `mergeParams` defaults to false, so a sub-router can't see its parent path's params.

## Body parsing

- `express.json()` limits the body to 100kb by default. `express.urlencoded()` also limits to 100kb, with `parameterLimit` 1000 and `depth` 32.
- From 5.3, an invalid `limit` throws instead of turning the size check off.

## Static files

- `express.static` ignores dotfiles by default, hidden directories included. Its options include `maxAge`, `etag`, `immutable`, and `setHeaders`.

## Behind a proxy

- `trust proxy` is off by default, and it sets `req.ip`, `req.ips`, `req.protocol`, and `req.hostname`. Set it to the proxy's address, subnet, or hop count.
- With `trust proxy` set to `true`, the last trusted proxy must overwrite `X-Forwarded-For`, `X-Forwarded-Host`, and `X-Forwarded-Proto`, or a client can supply any value.

## Locals

- `res.locals` lasts one request, and `app.locals` the app's lifetime. The docs say not to use keys from user input, which can affect the view engine or lead to XSS.
