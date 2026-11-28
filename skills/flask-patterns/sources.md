# flask-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Changes: https://flask.palletsprojects.com/en/stable/changes/
- PyPI: https://pypi.org/project/Flask/
- Unreleased changes: https://raw.githubusercontent.com/pallets/flask/main/CHANGES.rst

### Version notes

Checked: 2026-11-28 against https://flask.palletsprojects.com/en/stable/changes/

- 3.1.3 (2026-02-18 in the changelog, uploaded to PyPI 2026-02-19): marks the session accessed on `in` and `len`.
- 3.1.0 (2024-11-13): `SECRET_KEY_FALLBACKS`, form limits, `TRUSTED_HOSTS`.
- 3.2.0 is unreleased: drops Python 3.9 and 3.10, removes `__version__`, `redirect` answers 303, `RequestContext` merges into `AppContext`.

## reference/app.md

### Claims

- Factory: https://flask.palletsprojects.com/en/stable/patterns/appfactories/
- CLI discovery and `--debug`: https://flask.palletsprojects.com/en/stable/cli/
- `DEBUG` in config: https://flask.palletsprojects.com/en/stable/config/
- Blueprints: https://flask.palletsprojects.com/en/stable/blueprints/ and, for 2.3, https://flask.palletsprojects.com/en/stable/changes/
- Config: https://flask.palletsprojects.com/en/stable/config/
- `.env` and `.flaskenv`: https://flask.palletsprojects.com/en/stable/cli/
- Contexts: https://flask.palletsprojects.com/en/stable/appcontext/
- Async views: https://flask.palletsprojects.com/en/stable/async-await/
- Tests: https://flask.palletsprojects.com/en/stable/testing/ and https://flask.palletsprojects.com/en/stable/tutorial/tests/

## reference/upgrades.md

### Claims

- 3.1, 3.0, and 2.3: https://flask.palletsprojects.com/en/stable/changes/
- `__version__` and `escape`/`Markup` in 3.1.3: https://raw.githubusercontent.com/pallets/flask/3.1.3/src/flask/__init__.py

## reference/anti-patterns.md

### Claims

- Debugger: https://flask.palletsprojects.com/en/stable/debugging/ and https://flask.palletsprojects.com/en/stable/deploying/
- Secret key: https://flask.palletsprojects.com/en/stable/config/
- Escaping: https://flask.palletsprojects.com/en/stable/templating/
- Attributes and `href`, CSRF, session cookies, `TRUSTED_HOSTS`: https://flask.palletsprojects.com/en/stable/web-security/
- `send_file`: https://raw.githubusercontent.com/pallets/flask/3.1.3/src/flask/helpers.py
- Upload names: https://flask.palletsprojects.com/en/stable/quickstart/
- SQL: https://flask.palletsprojects.com/en/stable/patterns/sqlite3/
- `MAX_CONTENT_LENGTH`: https://flask.palletsprojects.com/en/stable/config/
- `ProxyFix`: https://flask.palletsprojects.com/en/stable/deploying/proxy_fix/
