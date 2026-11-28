# The application

## Factory and CLI

- `flask --app hello run` finds a `create_app` or `make_app` factory. Arguments pass as `--app 'hello:create_app(local_auth=True)'`.
- With no `--app`, the CLI imports `app` or `wsgi`, and looks for an `app` or `application` instance, then a factory.
- Run the development server with `flask --app hello run --debug`. The docs discourage setting `DEBUG` in config or code.

## Blueprints

- `Blueprint(name, __name__, template_folder=...)`, registered with `app.register_blueprint(bp, url_prefix=...)`. Blueprints nest.
- Since 2.3, calling a setup method on a blueprint after it's registered raises an error.

## Config

- `app.config.from_prefixed_env()` reads `FLASK_`-prefixed variables, parses each with `json.loads`, and sets nested keys from `__`.
- Keep the default config in version control and the deployment's own config apart, in the instance folder.
- `.env` stays out of the repository. `.flaskenv` holds public variables only.

## Contexts

- `g` lasts as long as the app context. Data that must outlive a request goes in `session` or a database.
- Release a resource in `@app.teardown_appcontext`, as with `g.pop('db', None)`.

## Async views

- They need `flask[async]`. Each request still holds a worker, so async isn't faster on its own.
- A task started with `asyncio.create_task` is cancelled when the view returns. Older extensions may not support async views.

## Tests

- `app.test_client()` makes requests, and `app.test_cli_runner()` runs commands with `runner.invoke(args=...)`.
- `with client:` keeps the context for reading `session` after a request. `client.session_transaction()` sets the session before one.
- The tutorial's `conftest.py` has `app`, `client`, and `runner` fixtures, the app built with `create_app({'TESTING': True, ...})` and a temporary database.
