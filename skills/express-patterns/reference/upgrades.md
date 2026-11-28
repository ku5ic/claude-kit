# Express 4 to 5

Node 18 or later.

## Route paths

5 uses path-to-regexp 8.

| 4                           | 5                                              |
| --------------------------- | ---------------------------------------------- |
| `/*`                        | `/*splat`, or `/{*splat}` to match `/` as well |
| `/:file.:ext?`              | `/:file{.:ext}`                                |
| `/[discussion\|page]/:slug` | an array of paths, or a `RegExp`               |

- `(`, `)`, `[`, `]`, `?`, `+`, and `!` are reserved, and need a `\` to match literally.
- A param name is a JavaScript identifier, or quoted, `:"this"`.
- A wildcard param is an array, and an unmatched param is left out of `req.params`.

## Request and response

| 4                         | 5                                            |
| ------------------------- | -------------------------------------------- |
| `app.del`                 | `app.delete`                                 |
| `req.param('id')`         | `req.params`, `req.body`, or `req.query`     |
| `res.sendfile`            | `res.sendFile`                               |
| `res.json(obj, 201)`      | `res.status(201).json(obj)`                  |
| `res.send(200)`           | `res.sendStatus(200)`                        |
| `res.redirect('/u', 302)` | `res.redirect(302, '/u')`                    |
| `res.redirect('back')`    | `res.redirect(req.get('Referrer') \|\| '/')` |
| `express.static` `hidden` | `dotfiles`                                   |

- `req.query` is a read-only getter, parsed `"simple"` by default, not `"extended"`.
- `res.status()` takes only integers from 100 to 999, and throws on anything else.
- `express.urlencoded()` defaults `extended` to false. Pass `{ extended: true }` for 4's parsing.
- `req.body` is `undefined` until a parser runs, not `{}`.
- `req.host` keeps the port, and `res.clearCookie` ignores `maxAge` and `expires`.
- `app.listen` passes a server error to its callback.
