# drf-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- DRF docs: https://www.django-rest-framework.org/, source at https://raw.githubusercontent.com/encode/django-rest-framework/3.18.3/docs/
- Release notes: https://www.django-rest-framework.org/community/release-notes/
- simplejwt: https://django-rest-framework-simplejwt.readthedocs.io/en/latest/, source at https://raw.githubusercontent.com/jazzband/djangorestframework-simplejwt/master/docs/
- django-filter: https://django-filter.readthedocs.io/en/stable/, changes at https://raw.githubusercontent.com/carltongibson/django-filter/main/CHANGES.rst

### Version notes

Checked: 2026-12-20 against https://www.django-rest-framework.org/community/release-notes/, https://pypi.org/project/djangorestframework/ and https://raw.githubusercontent.com/carltongibson/django-filter/main/CHANGES.rst

- 3.18.3 (2026-10-06): reverts a 3.18.2 ordering change. 3.18.2 (2026-10-06) fixes `TokenProxy` deletion (GHSA-xw6w-gcfp-cf8m) and hardens content negotiation. 3.18.0 (2026-08-07) moves list-serializer errors to a dict and drops Django 4.2 to 5.1.
- 3.17.0 (2026-03-18): drops CoreAPI and Python 3.9. django-filter 26.1 (2026-07-11) requires DRF 3.18, and 26.2 (2026-10-03) escapes `LinkWidget` labels.
- 3.15.0 (2024-03-15): partial serializers lose required fields, `|` permission semantics change, `basename` must be unique.

### Claims

- Default 3.18 and its Django support: https://www.django-rest-framework.org/, https://www.django-rest-framework.org/community/release-notes/

## reference/upgrades.md

### Claims

- DRF rows: https://raw.githubusercontent.com/encode/django-rest-framework/3.18.3/docs/community/release-notes.md, the sections for 3.18.2, 3.18.1, 3.18.0, 3.17.2, 3.17.0, and 3.15.0; list error format: https://www.django-rest-framework.org/api-guide/serializers/
- django-filter rows: https://raw.githubusercontent.com/carltongibson/django-filter/main/CHANGES.rst, the sections for 26.2, 26.1, and 25.1

## reference/anti-patterns.md

### Claims

- Default `AllowAny`, creation, lists: https://www.django-rest-framework.org/api-guide/permissions/
- Raw query params: kit choice, 909e23e9
- Pagination defaults: https://www.django-rest-framework.org/api-guide/pagination/; `W001`: https://raw.githubusercontent.com/encode/django-rest-framework/master/rest_framework/checks.py
- `fields = "__all__"`, partial `validate()`: https://www.django-rest-framework.org/api-guide/serializers/
- Cached `queryset`, `get_serializer_class` and the browsable API: https://www.django-rest-framework.org/api-guide/generic-views/
- Per-item queries: https://www.django-rest-framework.org/api-guide/relations/
- `UniqueTogetherValidator`: https://www.django-rest-framework.org/api-guide/validators/
- HTTPS, `obtain_auth_token`: https://www.django-rest-framework.org/api-guide/authentication/; the tight rate: kit choice, 909e23e9
- Throttling and proxies: https://www.django-rest-framework.org/api-guide/throttling/
- `OrderingFilter`, regex search: https://www.django-rest-framework.org/api-guide/filtering/
- `.as_view()` on actions: https://www.django-rest-framework.org/api-guide/viewsets/
- `force_authenticate`: https://www.django-rest-framework.org/api-guide/testing/

## reference/practices.md

### Claims

- `fields`, validators, nested writes, `save()` arguments: https://www.django-rest-framework.org/api-guide/serializers/; the `AssertionError`: https://raw.githubusercontent.com/encode/django-rest-framework/3.18.3/rest_framework/serializers.py
- Nesting depth: kit choice, e1ccecdb
- Separate input and output serializers: kit choice, 909e23e9
- `HiddenField`, `CurrentUserDefault`: https://www.django-rest-framework.org/api-guide/validators/
- `SerializerMethodField`: https://www.django-rest-framework.org/api-guide/fields/
- `ModelViewSet` vs mixins: kit choice, 909e23e9; https://www.django-rest-framework.org/api-guide/viewsets/
- `@action`: https://www.django-rest-framework.org/api-guide/viewsets/
- Routers: kit choice, 909e23e9; `basename`: https://www.django-rest-framework.org/api-guide/routers/
- `get_queryset`, `get_serializer_class`: https://www.django-rest-framework.org/api-guide/generic-views/, https://www.django-rest-framework.org/api-guide/filtering/
- Permissions: https://www.django-rest-framework.org/api-guide/permissions/, https://www.django-rest-framework.org/api-guide/settings/
- Authentication schemes, `drf_create_token`: https://www.django-rest-framework.org/api-guide/authentication/
- simplejwt lifetimes, blacklist, signing key, stateless class: https://django-rest-framework-simplejwt.readthedocs.io/en/latest/settings.html, https://django-rest-framework-simplejwt.readthedocs.io/en/latest/blacklist_app.html, https://django-rest-framework-simplejwt.readthedocs.io/en/latest/stateless_user_authentication.html; user lookup: https://raw.githubusercontent.com/jazzband/djangorestframework-simplejwt/master/rest_framework_simplejwt/authentication.py
- Tokens or JWT: kit choice, 909e23e9
- Throttling: https://www.django-rest-framework.org/api-guide/throttling/
- Pagination: https://www.django-rest-framework.org/api-guide/pagination/
- django-filter: https://django-filter.readthedocs.io/en/stable/guide/rest_framework.html
- Search and ordering: https://www.django-rest-framework.org/api-guide/filtering/
- Versioning: https://www.django-rest-framework.org/api-guide/versioning/; status codes: https://raw.githubusercontent.com/encode/django-rest-framework/3.18.3/rest_framework/versioning.py
- Versioning pick, `BrowsableAPIRenderer`: kit choice, 909e23e9
- drf-spectacular: https://www.django-rest-framework.org/api-guide/schemas/

## reference/tooling.md

### Claims

- ruff 0.17.6 and its defaults: https://github.com/astral-sh/ruff/releases/tag/0.17.6, https://docs.astral.sh/ruff/default-rules/; `DJ007`: https://docs.astral.sh/ruff/rules/django-all-with-model-form/
- `W001`: https://raw.githubusercontent.com/encode/django-rest-framework/master/rest_framework/checks.py
