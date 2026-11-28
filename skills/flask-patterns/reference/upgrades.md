# Upgrades

## 3.1

- Python 3.9 or later, Werkzeug 3.1, ItsDangerous 2.2, and Blinker 1.9.
- `SECRET_KEY_FALLBACKS` rotates signing keys. Extensions need their own support for it. 3.1.1 fixed the order keys are tried in.
- `MAX_FORM_MEMORY_SIZE`, 500,000 bytes by default, and `MAX_FORM_PARTS`, 1,000 by default, limit forms. `Request.max_content_length` can be set per request.
- `TRUSTED_HOSTS` and `Request.trusted_hosts` check the host during routing.
- `SERVER_NAME` no longer restricts requests to its domain, except with `host_matching` or `subdomain_matching`.
- `SESSION_COOKIE_PARTITIONED` sets a partitioned cookie, which implies `Secure`.
- A file passed with `-e` takes precedence over `.env` and `.flaskenv`.

## 3.0

- Werkzeug 3.0 or later. `__version__` is deprecated: use `importlib.metadata.version("flask")`.

## Removed in 2.3

- `JSON_AS_ASCII`, `JSON_SORT_KEYS`, `JSONIFY_MIMETYPE`, and `JSONIFY_PRETTYPRINT_REGULAR`. JSON goes through the `app.json` provider, since 2.2.
- `json_encoder` and `json_decoder`, `flask.json.JSONEncoder` and `JSONDecoder`, and `htmlsafe_dumps`.
- `before_first_request` and `before_app_first_request`.
- `FLASK_ENV`, the `ENV` config key, and `app.env`. Use `--debug`.
- `flask.escape` and `flask.Markup`, deprecated in 2.3, aren't in 3.1.3.
