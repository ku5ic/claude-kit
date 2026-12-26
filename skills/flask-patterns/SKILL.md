---
name: flask-patterns
description: Flask views, blueprints, and templates. Load before any edit or answer about a Flask app, however small, with python-patterns.
---

# Flask patterns

Default assumption: Flask 3.1 on Werkzeug 3.1, per the Flask changelog. 3.2 is unreleased.

A row applies when the Flask or Werkzeug version the project pins, in `pyproject.toml`, a requirements file, or the lockfile, is at least the row's version.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Writing, changing, or reviewing Flask code, templates, or deployment, or raising the Flask or Werkzeug version | [reference/upgrades.md](reference/upgrades.md), [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Configuring ruff for a Flask app | [reference/tooling.md](reference/tooling.md) |
