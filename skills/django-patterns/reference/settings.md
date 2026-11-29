# Settings

Traps and practices for settings modules.

## `DEBUG = True` in production

`failure`. Never deploy with `DEBUG` on. It leaks source excerpts, local variables, and settings, and it keeps every SQL query in memory.

Enforced by: `manage.py check --deploy` `security.W018`, off by default.

## `SECRET_KEY` in code or source control

`failure`. A known `SECRET_KEY` defeats many of Django's protections and can lead to privilege escalation and remote code execution. Read it from the environment: `os.environ["DJANGO_SECRET_KEY"]`. Remove old keys from `SECRET_KEY_FALLBACKS` promptly. `check --deploy`'s `security.W009` reports only a weak key.

Enforced by: `ruff` `S105`, off by default.

## `ALLOWED_HOSTS = ["*"]`, or an empty list in production

`failure`. With `"*"` you must validate the `Host` header yourself, and with `DEBUG = False` and no value Django answers every request with 400. List the hosts, such as `os.environ["DJANGO_ALLOWED_HOSTS"].split(",")`. With `DEBUG = True` and an empty list, it validates against `['.localhost', '127.0.0.1', '[::1]']`.

Enforced by: `manage.py check --deploy` `security.W020`, off by default.

## `SECURE_PROXY_SSL_HEADER` behind a proxy that passes the header through

`failure`. Set it only when the proxy strips `X-Forwarded-Proto` from incoming requests and sets it only for HTTPS. Otherwise it opens CSRF holes. The setting is `("HTTP_X_FORWARDED_PROTO", "https")`.

## `SECURE_HSTS_SECONDS` set high on the first deploy

`warning`. A wrong HSTS setting can break the site for as long as its value. Start at 3600, then raise it to the common 31536000 once HTTPS works. Turn on `SECURE_HSTS_INCLUDE_SUBDOMAINS` only when every subdomain is HTTPS-only. `SECURE_HSTS_PRELOAD` adds the `preload` directive and does nothing unless `SECURE_HSTS_SECONDS` is non-zero.

Enforced by: `manage.py check --deploy` `security.W004`, `W005`, `W021`, off by default.

## `SECURE_SSL_REDIRECT`, `SESSION_COOKIE_SECURE`, and `CSRF_COOKIE_SECURE`

`info`. Set `SECURE_SSL_REDIRECT`, `SESSION_COOKIE_SECURE`, and `CSRF_COOKIE_SECURE` to `True`, with `SecurityMiddleware` installed, since without it the HTTPS settings have no effect. Doing the redirect outside Django is preferable.

Enforced by: `manage.py check --deploy` `security.W001`, `W008`, `W012`, `W016`, off by default.

## `MEDIA_ROOT` and `STATIC_ROOT` the same

`failure`. They must differ.

## Changing `AUTH_USER_MODEL` after the first migration

`failure`. It can't change once migrations depend on it.

## One `settings.py` for every environment

`info`. Use a private settings module for production, selected with `DJANGO_SETTINGS_MODULE`.

## `environ.Env()` for typed values and database URLs

`info`. django-environ (0.14.0): `env = environ.Env(DEBUG=(bool, False))`, `environ.Env.read_env(".env")`, `DATABASES = {"default": env.db()}`. Keep `.env` out of version control.

## `TEMPLATES["OPTIONS"]["context_processors"]`

`info`. For data shared by all templates. View-specific data goes in that view's context.
