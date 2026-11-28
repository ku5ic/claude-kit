---
name: flask-patterns
description: Flask patterns for app factories, blueprints, the debugger, secret keys, escaping, sessions, file serving, and 3.1 changes. Load before any edit in a Flask app, however small, and for Flask questions.
---

# Flask patterns

Default assumption: Flask 3.1, the 3.1.3 release of February 2026, on Python 3.9 or later.

- 3.2 is unreleased. It drops Python 3.9 and 3.10, removes `__version__`, and makes `redirect` answer 303. Don't suggest those until the app's `flask` is on 3.2.
- Python itself is python-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                            | Read                                                     |
| --------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing the app factory, a blueprint, config, a context, an async view, or a test | [reference/app.md](reference/app.md)                     |
| Raising the Flask version, or using an API 2.2 or 2.3 removed                     | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Flask code, templates, or deployment              | [reference/anti-patterns.md](reference/anti-patterns.md) |
