# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 6.1.4, 6.0.11, 5.2.20 | Security fixes: SQL injection in the `range` and `in` lookups, XSS in `truncatechars_html`, and two admin changelist leaks | The fixed patch of the installed line, or later |
| 6.1.4, 5.2.20 | The `range` lookup requires exactly two right-hand side values, and `RasterField` defaults to `editable=False` | Pass two bounds; list a `RasterField` in a `ModelForm` explicitly |
| 6.1.4, 5.2.20 | `build_absolute_uri()` with no location keeps dot segments | Clear caches keyed on its output after upgrading |
| 6.1 | `ModelAdmin.list_select_related = True` is deprecated | A list or tuple of field names |
| 6.1 | With `list_select_related = False`, the changelist selects only the `list_display` foreign keys, not all of them | List the other relations it needs |
| 6.1 | `select_related()` with no arguments is deprecated | Name the fields to fetch |
| 6.1 | `values_list(flat=True)` with no field is deprecated | Name the field |
| 6.1 | Querying a `JSONField` with `None` is deprecated | `JSONNull` |
| 6.1 | The `EMAIL_*` settings, `get_connection()`, and the `connection`, `fail_silently`, `auth_user`, and `auth_password` arguments are deprecated | `MAILERS` |
| 6.1 | `salted_hmac()` and `base64_hmac()` default to `"sha1"`, becoming `"sha256"` in Django 2028 | Pass `algorithm=` now |
| 6.1 | `first()` and `last()` no longer order by pk after `order_by()` cleared the ordering | Order explicitly |
| 6.1 | `union()`, `difference()`, and `intersection()` raise `DatabaseError` when `Meta.ordering` fields aren't selected | Select them, or clear the ordering |
| 6.1 | `annotate()`, table, and join aliases are always quoted | Check raw SQL that names mixed-case aliases |
| 6.1 | `SIGNED_COOKIE_LEGACY_SALT_FALLBACK` defaults to False, so legacy signed cookies are rejected | Expect old signed cookies to fail |
| 6.1 | `File` is always truthy | Don't test a `File` for truthiness |
| 6.1 | `{{ book..title }}` is deprecated | `{{ book.title }}` |
| 6.1 | PostgreSQL 14, MySQL below 8.4, MariaDB below 10.11, and SQLite below 3.37 are dropped | Upgrade the database first |
| 6.0 | `DEFAULT_AUTO_FIELD` defaults to `BigAutoField`, and new projects no longer set it | Set it to `AutoField` explicitly if the project relies on it |
| 6.0 | `forms.URLField` assumes https for a scheme-less URL | Expect `https://` on bare domains |
| 6.0 | `urlize` and `urlizetrunc` defaulting to http is deprecated, https in Django 2028 | `URLIZE_ASSUME_HTTPS` |
| 6.0 | A percent sign in a column alias or annotation name is deprecated, removed in Django 2028 | Rename the alias |
| 6.0 | `ADMINS` and `MANAGERS` as tuples are deprecated | Lists |
| 6.0 | `F()` assigned to a model field is refreshed from the database on `save()`. Before, it was evaluated and stored on every save | Don't rely on the old re-evaluation |
| 6.0 | `Field.pre_save()` may run more than once per save | Don't count on one call per save |
| 6.0 | Python 3.12 is the minimum | Upgrade Python to 3.12 or later first |
| 6.0 | Removed: `CheckConstraint(check=)`, positional arguments to `Model.save()`, `format_html()` with no arguments, `cx_Oracle`, the div form renderers | `condition=`, keyword arguments, `format_html(...)` with arguments, `oracledb` |
| 5.2 | `values()` and `values_list()` follow the order of the expressions given | Check code that unpacks by position |
| 5.2 | `create()`, `bulk_create()`, `get_or_create()`, `update_or_create()`, `create_user()`, and `create_superuser()` set `alters_data=True` | Templates can't call them |
| 5.2 | The `request.user` fallback in `login()` and `alogin()` is deprecated, removed in 6.1 | Pass the user |
| 5.1 | `CheckConstraint(check=)` is deprecated | `CheckConstraint(condition=)` |
| 5.1 | Positional arguments to `Model.save()` and `asave()` are deprecated | Keyword arguments |
| 5.1 | The admin's `delete_selected` writes `LogEntry` rows with `bulk_create()`, so no `LogEntry` signals fire | Don't hang logic on those signals |
| 5.1 | `FileField` raises `FieldError` when saving a file with no name | Give the file a name before saving |
| 5.1 | Removed: `Meta.index_together`, `make_random_password()`, the SHA-1 and unsalted MD5 password hashers | `Meta.indexes` |
| 5.0 | `USE_TZ` defaults to True | Set `USE_TZ` explicitly |
| 5.0 | `update_or_create()` takes `create_defaults` | `create_defaults__exact` in the lookup for a field named `create_defaults` |
| 5.0 | Filtering on an integer that overflows the column returns an empty queryset | `ExpressionWrapper()` around overflowing arithmetic |
| 5.0 | A non-UTF-8 `application/x-www-form-urlencoded` request raises `BadRequest` | Send form posts as UTF-8 |
| 5.0 | Removed: GET logout, `USE_L10N`, `pytz` support, `timezone.utc` | Log out with POST |
| 4.2 | `update_or_create()` passes `update_fields` to `save()`, so a field a custom `save()` sets isn't stored | Add that field to `update_fields` in `save()` |
| 4.0 | `DeleteView` handles POST through `FormMixin`, so a custom `delete()` is no longer the POST path | Check code that overrode `delete()` |
