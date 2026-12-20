# flask-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Changes: https://flask.palletsprojects.com/en/stable/changes/, source at https://raw.githubusercontent.com/pallets/flask/3.1.3/CHANGES.rst
- PyPI: https://pypi.org/project/Flask/
- Unreleased changes: https://raw.githubusercontent.com/pallets/flask/main/CHANGES.rst
- Werkzeug changes: https://raw.githubusercontent.com/pallets/werkzeug/3.1.9/CHANGES.rst
- Docs source: https://raw.githubusercontent.com/pallets/flask/3.1.3/docs/

### Version notes

Checked: 2026-12-20 against https://flask.palletsprojects.com/en/stable/changes/, https://pypi.org/pypi/Flask/json and https://werkzeug.palletsprojects.com/en/stable/changes/

- 3.1.3 (2026-02-18 in the changelog, uploaded to PyPI 2026-02-19), on Werkzeug 3.1.9 (2026-09-27): the session is marked accessed on `in` and `len`; Werkzeug's `safe_join` blocks Windows device names, and urlencoded forms are limited by `max_content_length` only.
- 3.1.0 (2024-11-13): `SECRET_KEY_FALLBACKS`, form limits, `TRUSTED_HOSTS`, `SERVER_NAME` no longer restricts requests.
- 3.2.0 is unreleased: drops Python 3.9 and 3.10, removes `__version__`, `redirect` answers 303, `RequestContext` merges into `AppContext`.

### Claims

- Default 3.1 on Werkzeug 3.1, 3.2 unreleased: https://pypi.org/pypi/Flask/json, https://raw.githubusercontent.com/pallets/flask/main/CHANGES.rst

## reference/upgrades.md

### Claims

- Flask rows: https://raw.githubusercontent.com/pallets/flask/3.1.3/CHANGES.rst, the sections for 3.1.3, 3.1.1, 3.1.0, and 2.3.0; removed keys ignored: https://raw.githubusercontent.com/pallets/flask/3.1.3/src/flask/config.py
- Werkzeug rows: https://raw.githubusercontent.com/pallets/werkzeug/3.1.9/CHANGES.rst, the sections for 3.1.9, 3.1.4 to 3.1.6, and 3.1.0
- Form limits: https://flask.palletsprojects.com/en/stable/config/

## reference/anti-patterns.md

### Claims

- Debugger and development server: https://flask.palletsprojects.com/en/stable/debugging/, https://flask.palletsprojects.com/en/stable/deploying/
- Secret key: https://flask.palletsprojects.com/en/stable/config/
- Escaping: https://flask.palletsprojects.com/en/stable/templating/
- Attributes and `href`, CSRF, cookies, `TRUSTED_HOSTS`, uploaded HTML: https://flask.palletsprojects.com/en/stable/web-security/; CSRF severity: kit rule, `skills/security-patterns`
- `send_file`: https://raw.githubusercontent.com/pallets/flask/3.1.3/src/flask/helpers.py
- Upload names and extensions: https://flask.palletsprojects.com/en/stable/quickstart/, https://flask.palletsprojects.com/en/stable/patterns/fileuploads/, https://werkzeug.palletsprojects.com/en/stable/utils/
- SQL: https://flask.palletsprojects.com/en/stable/patterns/sqlite3/
- `SESSION_COOKIE_DOMAIN`, `MAX_CONTENT_LENGTH`, `from_prefixed_env`: https://flask.palletsprojects.com/en/stable/config/
- `ProxyFix`: https://flask.palletsprojects.com/en/stable/deploying/proxy_fix/
- `g`: https://flask.palletsprojects.com/en/stable/appcontext/
- `request` across threads: https://flask.palletsprojects.com/en/stable/reqcontext/
- Background tasks in async views: https://flask.palletsprojects.com/en/stable/async-await/
- Rules: https://docs.astral.sh/ruff/rules/flask-debug-true/, https://docs.astral.sh/ruff/rules/hardcoded-password-string/, https://docs.astral.sh/ruff/rules/unsafe-markup-use/, https://docs.astral.sh/ruff/rules/suspicious-sql-string-construction/

## reference/practices.md

### Claims

- Factory and CLI discovery: https://flask.palletsprojects.com/en/stable/patterns/appfactories/, https://flask.palletsprojects.com/en/stable/cli/
- `--debug`: https://flask.palletsprojects.com/en/stable/config/
- Blueprints: https://flask.palletsprojects.com/en/stable/blueprints/
- Config, instance folder, fallbacks: https://flask.palletsprojects.com/en/stable/config/
- `.env` and `.flaskenv`: https://flask.palletsprojects.com/en/stable/cli/
- Teardown: https://flask.palletsprojects.com/en/stable/appcontext/, https://flask.palletsprojects.com/en/stable/reqcontext/, https://flask.palletsprojects.com/en/stable/patterns/sqlite3/
- Error handlers: https://flask.palletsprojects.com/en/stable/errorhandling/
- Logging: https://flask.palletsprojects.com/en/stable/logging/
- Security headers: https://flask.palletsprojects.com/en/stable/web-security/
- Async views: https://flask.palletsprojects.com/en/stable/async-await/
- Tests: https://flask.palletsprojects.com/en/stable/testing/, https://flask.palletsprojects.com/en/stable/tutorial/tests/

## reference/tooling.md

### Claims

- ruff 0.17.8 and its defaults: https://github.com/astral-sh/ruff/releases/tag/0.17.8, https://docs.astral.sh/ruff/default-rules/
