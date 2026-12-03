# Practices

From the Flask docs.

Contents: the factory and CLI, blueprints, config, contexts, error handling, security headers, async views, and tests.

## `def create_app(test_config=None):`

`info`. Build the app in a factory, register blueprints on it, and bind extensions with `init_app`, so blueprints reach the app through `current_app`. `flask --app hello run` finds a `create_app` or `make_app` factory, and arguments pass as `--app 'hello:create_app(local_auth=True)'`.

## `flask --app hello run --debug`

`info`. Turn debug mode on with `--debug`; setting `DEBUG` in config or code is strongly discouraged. With no `--app`, the CLI imports `app` or `wsgi` and looks for an `app` or `application` instance, then a factory.

## `app.register_blueprint(bp, url_prefix="/pages")`

`info`. A `Blueprint(name, __name__, template_folder=...)` registers with a prefix, and blueprints nest. A blueprint's templates rank below the app's, so give them a path no other template uses.

## `app.config.from_prefixed_env()`

`info`. It reads `FLASK_`-prefixed variables, parses each with `json.loads`, and sets nested keys from `__`. Load config early, before extensions' `init_app`, and write no code that needs config at import time.

## Config in version control, secrets in the instance folder

`info`. Keep the default config in version control. The instance folder is deployment-specific and stays out of it.

## `.flaskenv` for public variables, `.env` uncommitted

`info`. `.flaskenv` holds public variables such as `FLASK_APP`; `.env` holds private ones and is never committed. In production, call `load_dotenv()` yourself to load them.

## `SECRET_KEY_FALLBACKS = [old_key]`

`info`. Rotate the signing key by moving the old one to the fallbacks, which Flask tries last-first, so list them oldest to newest. Remove a key after a while, since each one adds a check, and check that extensions support fallbacks.

## `@app.teardown_appcontext` with `g.pop("db", None)`

`info`. Release a resource stored on `g` in a teardown handler. Teardown runs even after an unhandled exception, so write it to never fail and to check the resource exists.

## `@app.errorhandler(NotFound)`, not `@app.errorhandler(Exception)`

`info`. A handler for `Exception` catches more than you expect; register specific exceptions, and return the status code yourself. The docs recommend Sentry for production errors.

## Logging configured before `Flask(__name__)`

`info`. Configure logging before creating the app. If `app.logger` is read first, Flask adds its default handler.

## `response.headers["Content-Security-Policy"] = "default-src 'self'"`

`info`. Set security headers: a Content Security Policy wherever possible, `Strict-Transport-Security`, `X-Content-Type-Options: nosniff`, and `X-Frame-Options: SAMEORIGIN`.

## `async def` views with `flask[async]`

`info`. Async views need the `async` extra. Each request still holds a worker, so async isn't faster on its own, and extensions older than Flask's async support may not expect async views.

## `app.test_client()` and `app.test_cli_runner()`

`info`. The client makes requests, and the runner runs commands with `runner.invoke(args=...)`. With a factory, define an `app` fixture built with `create_app({"TESTING": True, ...})` and a temporary database, plus `client` and `runner` fixtures.

## `with client:` and `client.session_transaction()`

`info`. `with client:` keeps the context after a request, for reading `session`; `session_transaction()` sets the session before one.
