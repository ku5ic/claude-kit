# django-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Release notes: https://docs.djangoproject.com/en/stable/releases/
- Download and supported versions: https://www.djangoproject.com/download/
- Docs: https://docs.djangoproject.com/en/stable/
- pytest-django: https://pytest-django.readthedocs.io/en/latest/
- Factory Boy: https://factoryboy.readthedocs.io/en/stable/
- model_bakery: https://model-bakery.readthedocs.io/en/latest/
- django-environ: https://github.com/joke2k/django-environ

### Version notes

Checked: 2026-11-29 against https://www.djangoproject.com/download/ and the release notes at https://docs.djangoproject.com/en/stable/releases/6.1/, https://docs.djangoproject.com/en/stable/releases/6.0/, https://docs.djangoproject.com/en/stable/releases/5.2/

- 6.1 (2026-08-05; 6.1.3 current): `list_select_related` narrowed and `True` deprecated; `select_related()` with no arguments deprecated; `MAILERS`; quoted aliases; `File` always truthy. 6.2 LTS expected April 2027.
- 6.0 (2025-12-03): `DEFAULT_AUTO_FIELD` is `BigAutoField`; `URLField` assumes https; `F()` refreshed on `save()`; CSP; Python 3.12 minimum.
- 5.2 LTS (2025-04-02; 5.2.19, supported to April 2028, the default here): `utf8mb4` on MySQL; `alters_data` on create methods. pytest-django 4.14.0, Factory Boy 3.3.3, django-environ 0.14.0 on PyPI and GitHub.

### Claims

- Default 5.2 LTS, 6.1 current, support dates: https://www.djangoproject.com/download/

## reference/upgrades.md

### Claims

- 6.1 rows: https://docs.djangoproject.com/en/stable/releases/6.1/
- 6.0 rows: https://docs.djangoproject.com/en/stable/releases/6.0/. `F()` refreshed on `save()`: https://docs.djangoproject.com/en/stable/ref/models/expressions/. CSP: https://docs.djangoproject.com/en/stable/topics/security/
- 5.2 rows: https://docs.djangoproject.com/en/stable/releases/5.2/
- 5.1 rows: https://docs.djangoproject.com/en/stable/releases/5.1/
- 5.0 rows: https://docs.djangoproject.com/en/stable/releases/5.0/
- 4.2, 4.1, 4.0 rows: https://docs.djangoproject.com/en/stable/releases/4.2/, https://docs.djangoproject.com/en/stable/releases/4.1/, https://docs.djangoproject.com/en/stable/releases/4.0/

## reference/anti-patterns.md

### Claims

- `F()` updates and races: https://docs.djangoproject.com/en/stable/ref/models/expressions/
- Bulk methods skip `save()` and signals, overridden methods not called: https://docs.djangoproject.com/en/stable/ref/models/querysets/, https://docs.djangoproject.com/en/stable/topics/db/models/
- Filtering a prefetched relation: https://docs.djangoproject.com/en/stable/ref/models/querysets/#prefetch-related
- `get_or_create` race: https://docs.djangoproject.com/en/stable/ref/models/querysets/#get-or-create
- `extra()`, `RawSQL` and injection: https://docs.djangoproject.com/en/stable/topics/security/, https://docs.djangoproject.com/en/stable/ref/models/expressions/. `S608`, `S610`, `S611`: https://docs.astral.sh/ruff/rules/
- `Sum` on no rows, ordering guarantees: https://docs.djangoproject.com/en/stable/ref/models/querysets/
- `JSONField` lookups, `Q` before keywords: https://docs.djangoproject.com/en/stable/topics/db/queries/. `B026`: https://docs.astral.sh/ruff/rules/star-arg-unpacking-after-keyword-arg/
- `Host` from `request.META`, uploads: https://docs.djangoproject.com/en/stable/topics/security/, https://docs.djangoproject.com/en/stable/howto/deployment/checklist/

## reference/practices.md

### Claims

- `select_related`, `prefetch_related`, `only`, `defer`, slicing, `iterator`, `count`: https://docs.djangoproject.com/en/stable/ref/models/querysets/, https://docs.djangoproject.com/en/stable/topics/db/queries/
- Profiling, bulk methods: https://docs.djangoproject.com/en/stable/topics/db/optimization/
- `F()` and `Q()`, `^` since 4.1: https://docs.djangoproject.com/en/stable/ref/models/expressions/, https://docs.djangoproject.com/en/stable/releases/4.1/
- Signals: https://docs.djangoproject.com/en/stable/topics/signals/
- Business logic in the model: https://docs.djangoproject.com/en/stable/topics/db/models/
- A base manager that filters rows: https://docs.djangoproject.com/en/stable/topics/db/managers/
- `request` in a model method: could not verify, no primary source found on 2026-11-29

## reference/models.md

### Claims

- `null`, `blank`, defaults, `on_delete`, `help_text`, `auto_now`, `unique_for_date`, `FileField`, `db_constraint`, `related_name`, `choices`, `db_index`: https://docs.djangoproject.com/en/stable/ref/models/fields/. `DJ001`: https://docs.astral.sh/ruff/rules/django-nullable-model-string-field/. `fields.E320`: https://docs.djangoproject.com/en/stable/ref/checks/
- Constraints: https://docs.djangoproject.com/en/stable/ref/models/constraints/
- Indexes after profiling: https://docs.djangoproject.com/en/stable/topics/db/optimization/
- Managers: https://docs.djangoproject.com/en/stable/topics/db/managers/
- `save()` overrides, field names, `ManyToManyField` placement, abstract `related_name`: https://docs.djangoproject.com/en/stable/topics/db/models/

## reference/views-and-forms.md

### Claims

- `csrf_exempt`: https://docs.djangoproject.com/en/stable/topics/security/
- `fields = "__all__"` and `exclude`: https://docs.djangoproject.com/en/stable/topics/forms/modelforms/. `DJ006`, `DJ007`: https://docs.astral.sh/ruff/rules/
- Safe `GET`: https://docs.djangoproject.com/en/stable/ref/csrf/, https://docs.djangoproject.com/en/stable/topics/forms/
- `clean()`, `clean_<field>()`: https://docs.djangoproject.com/en/stable/ref/forms/validation/
- `save_m2m`, reusing an instance, declared fields: https://docs.djangoproject.com/en/stable/topics/forms/modelforms/
- `cleaned_data`, redirect after POST: https://docs.djangoproject.com/en/stable/topics/forms/
- Constraints: https://docs.djangoproject.com/en/stable/ref/models/constraints/
- `get_object_or_404`: https://docs.djangoproject.com/en/stable/topics/http/shortcuts/
- Class-based views: https://docs.djangoproject.com/en/stable/topics/class-based-views/intro/
- View size threshold: `skills/engineering-fundamentals/reference/metric-thresholds.md`

## reference/templates.md

### Claims

- `safe`, `mark_safe`, unquoted attributes, untrusted authors: https://docs.djangoproject.com/en/stable/topics/security/, https://docs.djangoproject.com/en/stable/ref/templates/builtins/. `S308`: https://docs.astral.sh/ruff/rules/suspicious-mark-safe-usage/
- `escapejs`, `url` quotes, `add`, `block`, `include`, `extends`: https://docs.djangoproject.com/en/stable/ref/templates/builtins/, https://docs.djangoproject.com/en/stable/ref/templates/language/
- `csrf_token` and external URLs: https://docs.djangoproject.com/en/stable/howto/csrf/
- Template callables and queries: https://docs.djangoproject.com/en/stable/topics/db/optimization/
- Auto-escaped characters, `string_if_invalid`, method arguments, context processors: https://docs.djangoproject.com/en/stable/ref/templates/language/, https://docs.djangoproject.com/en/stable/topics/templates/

## reference/settings.md

### Claims

- `DEBUG`, `SECRET_KEY`, `ALLOWED_HOSTS`, `SECURE_PROXY_SSL_HEADER`, HSTS, `MEDIA_ROOT`, `AUTH_USER_MODEL`: https://docs.djangoproject.com/en/stable/ref/settings/
- Deploy checklist, private settings module: https://docs.djangoproject.com/en/stable/howto/deployment/checklist/
- HSTS rollout and `SecurityMiddleware`: https://docs.djangoproject.com/en/stable/ref/middleware/
- `security.W0xx` checks: https://docs.djangoproject.com/en/stable/ref/checks/. `S105`: https://docs.astral.sh/ruff/rules/hardcoded-password-string/
- django-environ 0.14.0 and its quick start: https://github.com/joke2k/django-environ/releases, https://django-environ.readthedocs.io/en/latest/quickstart.html (the docs' changelog still lists 0.13.0)

## reference/testing.md

### Claims

- `TestCase`, test client CSRF, `override_settings`, `TransactionTestCase`, caches, `ALLOWED_HOSTS`, import-time queries: https://docs.djangoproject.com/en/stable/topics/testing/overview/, https://docs.djangoproject.com/en/stable/topics/testing/tools/, https://docs.djangoproject.com/en/stable/topics/testing/advanced/
- pytest-django 4.14.0, `django_db`, `--reuse-db`, `--no-migrations`: https://pytest-django.readthedocs.io/en/latest/database.html, https://pytest-django.readthedocs.io/en/latest/changelog.html
- Factory Boy 3.3.3: https://factoryboy.readthedocs.io/en/stable/orms.html, https://factoryboy.readthedocs.io/en/stable/changelog.html
- model_bakery: https://model-bakery.readthedocs.io/en/latest/basic_usage.html
- Framework defaults: `skills/test-patterns/reference/coverage-and-skip.md`

## reference/migrations.md

### Claims

- Historical models, transactions, editing by hand, squashing, dependencies: https://docs.djangoproject.com/en/stable/topics/migrations/
- `RunPython`, `noop`, `RunSQL`, `SeparateDatabaseAndState`, `AddField`, `RenameModel`: https://docs.djangoproject.com/en/stable/ref/migration-operations/
- Unique fields, `through` models, PostgreSQL `RunPython`, `atomic = False`: https://docs.djangoproject.com/en/stable/howto/writing-migrations/
- `CONCURRENTLY` outside a transaction: https://docs.djangoproject.com/en/stable/ref/contrib/postgres/operations/
- `--name`: https://docs.djangoproject.com/en/stable/ref/django-admin/#makemigrations

## reference/admin.md

### Claims

- `@admin.register` and a `ModelAdmin`, permissions, `lookup_allowed`, `save_model`, `get_*` hooks, escaping, `get_urls`, `list_select_related`, `search_fields`, `show_facets`, `show_full_result_count`, `readonly_fields`, internal use: https://docs.djangoproject.com/en/stable/ref/contrib/admin/

## reference/tooling.md

### Claims

- ruff 0.17.6 and its defaults: https://github.com/astral-sh/ruff/releases/latest, https://docs.astral.sh/ruff/default-rules/, https://docs.astral.sh/ruff/linter/
- ruff format: https://docs.astral.sh/ruff/formatter/
- System checks and `--deploy`: https://docs.djangoproject.com/en/stable/topics/checks/, https://docs.djangoproject.com/en/stable/ref/checks/
- `makemigrations --check`: https://docs.djangoproject.com/en/stable/ref/django-admin/
