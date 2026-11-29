# Anti-patterns

Severity rubric: `skills/report-format`.

## The development server or the debugger in production

`failure`. The debugger runs arbitrary Python from the browser, and the docs say its pin isn't security. The docs say never to deploy the development server.

## A secret key that's short, guessable, or committed

`failure`. The docs want long random bytes, such as from `secrets.token_hex()`, and say never to reveal the key in committed code.

## `Markup`, `|safe`, or `{% autoescape false %}` around user data

`failure`. They switch escaping off. Autoescaping covers `.html`, `.htm`, `.xml`, `.xhtml`, and `.svg` templates, and every `render_template_string` string.

## A user value in an unquoted attribute, or in `href`

`warning`. Quote attributes. An `href` can hold `javascript:`, which needs a Content Security Policy.

## A file path from the request passed to `send_file`

`failure`. The docs say never to. Use `send_from_directory`, whose `directory` must not come from the client either.

## An uploaded file saved under its own `filename`

`failure`. The docs say it can be forged. Use `secure_filename`.

## SQL built with string formatting

`failure`. Use placeholders.

## A form with no CSRF protection

`failure` when a session cookie authenticates the endpoint, as `skills/security-patterns` rates it, else `warning`. Flask has none built in.

## Session cookies left at the defaults in production

`warning`. `SESSION_COOKIE_SECURE` defaults to false and `SAMESITE` to none. The docs show `Secure`, `HttpOnly`, and `Lax`.

## No `MAX_CONTENT_LENGTH`

`warning`. It defaults to none. An oversized request then gets no 413.

## `ProxyFix` without a proxy, or with the wrong counts

`failure`. The docs call a wrong setting a security issue. Apply it only behind a proxy, with the number of proxies for each header.

## No `TRUSTED_HOSTS` in a deployment

`warning`. The security page says to set it when deploying.
