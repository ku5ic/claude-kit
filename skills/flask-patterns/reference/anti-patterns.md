# Anti-patterns

Severity levels: the report-format skill.

Contents: deployment, secrets, escaping, files, SQL, sessions and cookies, request limits, proxies, config, and contexts.

## `app.run(debug=True)` or the development server in production

`failure`. The debugger runs arbitrary Python from the browser, and its pin shouldn't be relied on for security. The development server is for local development only; production runs a WSGI server.

Enforced by: `ruff` `S201`, off by default, for `app.run(debug=True)` only.

## `app.secret_key = "dev"`

`failure`. The key must be long random bytes, such as from `secrets.token_hex()`, and never committed. Read it from the environment or the instance config.

Enforced by: `ruff` `S105`, off by default.

## `Markup(user_input)`, `|safe`, or `{% autoescape false %}`

`failure`. Each switches escaping off for what it wraps. Autoescaping covers `.html`, `.htm`, `.xml`, and `.xhtml` templates, `.svg` through `render_template()`, and every `render_template_string()` string.

Enforced by: `ruff` `S704`, off by default, for `Markup()` on a non-literal; no rule reads templates.

## `<a href="{{ url }}">` or `<input value={{ name }}>`

`warning`. Quote every attribute that holds a Jinja expression. An `href` can still carry a `javascript:` URI, which only a Content Security Policy stops.

## `send_file(request.args["path"])`

`failure`. `send_file` trusts its path, so a crafted one reads any file. Serve user-named files with `send_from_directory()`, whose `directory` must not come from the client either.

## `file.save(os.path.join(UPLOAD_FOLDER, file.filename))`

`failure`. The client's filename can be forged. Pass it through `secure_filename()`, and handle the empty string it returns when nothing in the name is safe.

## An upload form that accepts `.html` files

`failure`. An uploaded HTML file brings XSS with it. Allow only the extensions you need, and send uploaded files with `Content-Disposition: attachment`.

## `db.execute(f"SELECT * FROM user WHERE name = '{name}'")`

`failure`. Never format values into SQL; pass them as `?` placeholders.

Enforced by: `ruff` `S608`, off by default.

## A state-changing form with no CSRF token

`failure` when a session cookie authenticates the endpoint, as `skills/security-patterns` rates it, else `warning`. Flask has no form validation framework, so it adds no CSRF token.

## `SESSION_COOKIE_SECURE` and `SESSION_COOKIE_SAMESITE` left at their defaults

`warning`. In production, set `SESSION_COOKIE_SECURE=True` and `SESSION_COOKIE_SAMESITE="Lax"`; `HttpOnly` is already on.

## Changing `SESSION_COOKIE_DOMAIN` on a live app

`warning`. Browsers that hold the old cookie get a second one, and may send both in an undefined order.

## No `MAX_CONTENT_LENGTH`

`warning`. It defaults to `None`, so Flask enforces no body limit at the app level. Set it to what the app or view needs; it raises a 413 when exceeded.

## `ProxyFix(app.wsgi_app, x_for=2)` with the wrong count, or with no proxy

`failure`. Headers can be faked, so a wrong setting trusts values from the client. Apply it only behind a proxy, with the number of proxies that set each header.

## No `TRUSTED_HOSTS` in a deployment

`warning`. By default any `Host` header is accepted. Set `TRUSTED_HOSTS` when deploying.

## `FLASK_SIGNUP_OPEN=yes` read through `from_prefixed_env()`

`warning`. Only lowercase `true` and `false` parse as booleans; any other non-empty string is a truthy string.

## `g.user_cart` kept between requests

`warning`. `g` is lost when its context ends. Data that must outlive a request goes in `session` or a database.

## `request` passed to another thread

`warning`. The request object can't cross threads. Pass the values the thread needs.

## `asyncio.create_task(job())` in an async view

`warning`. Tasks still running when the view returns are cancelled. Start background work through a task queue.
