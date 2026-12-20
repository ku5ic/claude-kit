# Upgrades

A body-parser or path-to-regexp row applies to the version the lockfile resolves, since Express takes both as ranges.

| Since | Change | Do instead |
| --- | --- | --- |
| body-parser 2.4.0, 1.20.9 | Before them, a request with a `Content-Encoding` and trailing bytes after the compressed body crashes the process (CVE-2026-111181) | A patched body-parser in the lockfile, or `inflate: false` until then |
| 5.3 | An invalid body-parser `limit`, such as an unparseable string, throws when the parser is created. Before, it turned the size check off (CVE-2026-12590) | A number of bytes or a `bytes` string |
| 5.3 | Requires `qs` 6.16 and `proxy-addr` 2.0.8, which fix CVE-2026-2391, CVE-2026-82417, CVE-2026-82562, and CVE-2026-90711 | 5.3 or later, with both versions in the lockfile |
| 5.3 | `res.download()`, `res.attachment()`, and `res.sendFile()` no longer quote a filename that is a valid HTTP token, and `res.redirect()`'s HTML body is a full document | Update tests that assert the header or the body |
| 5.2 | `res.redirect()` with an undefined argument logs a deprecation warning | A defined URL |
| path-to-regexp 8.4.0 | Before it, a 5.x route with several wildcards and a param, or sequential optional groups such as `{a}{b}{c}:z`, compiles to a ReDoS-prone regexp (CVE-2026-4923, CVE-2026-4926) | path-to-regexp 8.4.0 or later in the lockfile |
| 4.21.2, 4.22.3 | path-to-regexp 0.1.12 and 0.1.13 fix ReDoS in routes with two or more params in one segment separated by something other than `.`, such as `/:a-:b-:c` (CVE-2024-52798, CVE-2026-4867) | 4.22.3 or later |
| 4.21 | `res.redirect('back')` and `res.location('back')` are deprecated, and 5.0 removes them | `res.redirect(req.get('Referrer') \|\| '/')` |
| 4.20 | `express.urlencoded()` `depth` defaults to 32. Before, nesting was unlimited | Raise `depth` only for a form that nests deeper |
| 4.20 | `res.clearCookie()` `maxAge` and `expires` are deprecated, and 5.0 ignores them | Drop them |
| 4.20, 5.0 | Fixes XSS through `res.redirect()` (CVE-2024-43796) | 4.20 or 5.0 or later |
| 4.19.2, 5.0.0-beta.3 | Fixes malformed URLs bypassing a redirect allow list in `res.location()` and `res.redirect()` (CVE-2024-29041) | 4.19.2 or later |
| 5.0 | Node 18 or later | Upgrade Node first |
| 5.0 | Route paths use path-to-regexp 8, so `/*` doesn't match | `/*splat`, or `/{*splat}` to match `/` as well |
| 5.0 | `?` no longer marks an optional part, as in `/:file.:ext?` | Braces, `/:file{.:ext}` |
| 5.0 | Regexp characters in a string path aren't supported, so `/[discussion\|page]/:slug` and `/:id(\d+)` fail | An array of paths, or a `RegExp` |
| 5.0 | `?`, `+`, `*`, `[]`, `()`, and `!` are reserved, and braces mark optional segments | `\` before one to match it literally |
| 5.0 | A param name is a JavaScript identifier, or quoted | `:"this"` for any other name |
| 5.0 | A wildcard param is an array of segments, an unmatched param is left out of `req.params`, and `req.params` has a null prototype for string paths | Join a wildcard's segments, and check a param is present before reading it |
| 5.0 | A rejected promise or a throw in a handler that returns a promise reaches the error handler as if `next(err)` were called | Drop `.catch(next)` and wrapper packages from `async` handlers |
| 5.0 | `app.del()` is removed | `app.delete()` |
| 5.0 | `req.param(name)` is removed | `req.params`, `req.body`, or `req.query` |
| 5.0 | `res.sendfile()` is removed | `res.sendFile()` |
| 5.0 | `res.json(obj, status)`, `res.jsonp(obj, status)`, and `res.send(body, status)` are removed | `res.status(201).json(obj)` |
| 5.0 | `res.send(status)` with a number is removed | `res.sendStatus(200)` |
| 5.0 | `res.redirect(url, status)` is removed | `res.redirect(302, '/u')` |
| 5.0 | The `hidden` and `from` options of `express.static()` and `res.sendFile()` are removed | `dotfiles` and `root` |
| 5.0 | `express.static.mime` is removed | The `mime-types` package, `mime.lookup('json')` |
| 5.0 | `app.param(fn)` is removed, and `router.param(name, fn)` throws on an array name | One `app.param(name, fn)` call per name |
| 5.0 | `req.acceptsCharset()`, `acceptsEncoding()`, and `acceptsLanguage()` are removed | `req.acceptsCharsets()`, `acceptsEncodings()`, `acceptsLanguages()` |
| 5.0 | `req.query` is a read-only getter, parsed `"simple"` by default, not `"extended"` | `app.set('query parser', 'extended')` for nested objects; never assign to it |
| 5.0 | `express.urlencoded()` defaults `extended` to false | `{ extended: true }` for 4's parsing |
| 5.0 | `req.body` is `undefined` until a parser runs, not `{}` | Check it before reading a property |
| 5.0 | `res.status()` takes only integers from 100 to 999, and throws on anything else | Validate a status taken from an error or input |
| 5.0 | `res.vary()` throws without a field. 4 logged a warning | `res.vary('Accept')` |
| 5.0 | The `dotfiles` check covers hidden directories, so `GET /.well-known/...` from `express.static` answers 404 | `dotfiles: 'allow'` on the mount that serves `.well-known` |
| 5.0 | `req.host` keeps the port | Strip the port where code expects a bare host |
| 5.0 | `app.listen` passes a server error such as `EADDRINUSE` to its callback | Check the callback's argument |
| 5.0 | `.js` files are served as `text/javascript`, not `application/javascript` | Update tests that assert the old type |
| 5.0 | The `express:router` debug namespaces are `router`, `router:layer`, and `router:route` | `DEBUG=express:*,router,router:*` |
