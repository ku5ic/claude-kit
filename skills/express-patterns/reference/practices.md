# Practices

Contents: middleware and errors, routers, body parsing, static files, proxies, locals, and sessions.

## `app.use(mw)` in the order requests need it

`info`. Middleware runs in the order it's registered, so a parser or a guard comes before the routes that rely on it. `next('route')` skips to the next route, and works only in handlers loaded with `app.METHOD()` or `router.METHOD()`; `next('router')` leaves the router.

## `app.use(errorHandler)` after every route

`info`. Define error handlers last, after the other `app.use()` calls and the routes, so errors from all of them reach it.

```js
app.use((err, req, res, next) => {
  if (res.headersSent) return next(err);
  res.status(500).send("Something went wrong.");
});
```

## `express.Router()` for a group of routes

`info`. A router is a complete middleware and routing system, mounted on a path with `app.use('/birds', router)`.

## `express.json()` and `express.urlencoded()` limits

`info`. Both cap a body at `limit`, 100kb by default. `express.urlencoded()` also caps `parameterLimit` at 1000 and, when `extended` is true, nesting `depth` at 32, which the docs say to keep as low as possible.

## `express.static('public', { immutable: true, maxAge: '1y' })`

`info`. `immutable` enables caching only when `maxAge` is set too. Changes made in `setHeaders` must be synchronous.

## `app.set('trust proxy', 'loopback')`

`info`. `trust proxy` is off by default, so `req.ip`, `req.ips`, `req.protocol`, and `req.hostname` come from the socket. Behind a proxy, set it to the proxy's address, subnet, or hop count, matched to how the proxy runs. `express-session` with `secure: true` needs it set to send the cookie.

## `res.locals` for per-request data

`info`. `res.locals` lasts one request and isn't shared, while `app.locals` lasts the app's lifetime.

## `req.session.regenerate()` on login

`warning`. Regenerating the session at login guards against session fixation.
