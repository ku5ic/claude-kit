# Models

Traps and practices for `models.py`.

## `CharField(null=True)`

`warning`. A string field with `null=True` has two values for "no data". The Django convention is an empty string: `blank=True` without `null=True`. The exception is `unique=True` with `blank=True`, which needs `null=True`.

Enforced by: `ruff` `DJ001`, off by default.

## `default={}`, `default=[]`, or `default=lambda: ...`

`failure`. A mutable default is shared, and a lambda can't be serialized by migrations. Wrap the default in a named callable.

## `on_delete=models.SET_NULL` on a field without `null=True`

`failure`. `SET_NULL` is possible only when `null` is `True`.

Enforced by: `manage.py check` `fields.E320`, on by default.

## `on_delete=models.DO_NOTHING`

`warning`. It raises `IntegrityError` unless you add an SQL `ON DELETE` constraint yourself.

## `help_text` from untrusted users

`warning`. `help_text` isn't HTML-escaped, so untrusted text is a cross-site scripting hole. Escape it.

## `auto_now` timestamps and `QuerySet.update()`

`warning`. `auto_now` updates only through `Model.save()`, not `QuerySet.update()`.

## `unique_for_date`

`info`. `Model.validate_unique()` enforces it, the database doesn't.

## A `FileField` on a deleted model

`info`. Deleting the model doesn't delete its files.

## `ForeignKey(db_constraint=False)`

`warning`. The docs call it very bad for data integrity.

## `on_delete`

`info`. `ForeignKey` and `OneToOneField` take it. `CASCADE` deletes the children without calling their `delete()`, though it sends `pre_delete` and `post_delete`. `PROTECT` raises `ProtectedError`. `RESTRICT` is the other blocking option.

## `null` and `blank`

`info`. `null` is database-level and `blank` is validation-level. `blank=True` on a `null=False` field needs `clean()` to supply a value.

## `related_name` on an abstract model

`failure`. It must include `'%(app_label)s'` and `'%(class)s'`, or the system checks raise errors. The default reverse name is `<model>_set`.

## A cross-field rule in `clean()` alone

`info`. Add a `Meta.constraints` entry, such as `models.CheckConstraint(condition=models.Q(quantity__gte=0), name="non_negative_quantity")` or `models.UniqueConstraint(fields=["person", "group"], name="unique_person_group")`.

## `Meta.indexes` for a filtered, ordered, or excluded field

`info`. Use `Meta.indexes`, such as `models.Index(fields=["status", "created_at"])`, not `db_index`, which may be deprecated. Add it after profiling, since maintaining an index can cost more than it saves.

## `choices` that change

`info`. Reordering `choices` creates a migration. Choices that need to be dynamic belong in a table with a `ForeignKey`.

## `class ActiveManager(models.Manager)`

`info`. Subclass `models.Manager` and override `get_queryset()` for a default filter, or add methods. Manager methods hold table-level queries, and model methods hold row-level work. The first manager defined is the default, so declare `objects = models.Manager()` first when a filtering manager sits beside it.

## A `save()` override

`info`. Call `super().save(**kwargs)`, and add any field the override sets to `update_fields`.

## A field named `clean`, `save`, `delete`, or `check`, or with a double underscore

`failure`. Field names mustn't collide with model methods or contain `__`.

## A `ManyToManyField` on both models

`info`. Put it on one model only.

## `request` or `request.user` passed into a model method

`warning`. Models don't know about HTTP. Pass the values the method needs.

## Authorization inside a manager's `get_queryset()`

`warning`. Put authorization in permissions or in the view's queryset filter. A base manager that filters rows out makes Django return incomplete results.
