---
name: django-patterns
description: Django patterns for the ORM, models, views, forms, templates, settings, migrations, admin, and tests. Load before any edit in a Django app, however small, and for Django questions.
---

# Django patterns

Default assumption: Django 5.2 LTS, per the Django release notes. 6.1 is the current release.

A row applies when the Django version the project pins, in its requirements file, `pyproject.toml`, or lockfile, is at least the row's version.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                          | Read                                                         |
| ----------------------------------------------- | ------------------------------------------------------------ |
| Writing Django code, or raising its version     | [reference/upgrades.md](reference/upgrades.md)               |
| Writing, changing, or reviewing Django code     | [reference/anti-patterns.md](reference/anti-patterns.md)     |
| Writing a queryset, a signal, or business logic | [reference/practices.md](reference/practices.md)             |
| Configuring ruff or running Django's checks     | [reference/tooling.md](reference/tooling.md)                 |
| Writing or changing `models.py`                 | [reference/models.md](reference/models.md)                   |
| Writing or changing `views.py` or `forms.py`    | [reference/views-and-forms.md](reference/views-and-forms.md) |
| Writing or changing a template                  | [reference/templates.md](reference/templates.md)             |
| Changing a settings module                      | [reference/settings.md](reference/settings.md)               |
| Writing or changing a test                      | [reference/testing.md](reference/testing.md)                 |
| Writing or squashing a migration                | [reference/migrations.md](reference/migrations.md)           |
| Writing or changing `admin.py`                  | [reference/admin.md](reference/admin.md)                     |
