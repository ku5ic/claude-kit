# Practices

From the Django docs, for any file of a Django app; the area files hold those of one kind of file.

## `select_related` and `prefetch_related`

`info`. `select_related` follows a forward `ForeignKey` or `OneToOneField` in one SQL join. `prefetch_related` covers reverse foreign keys, `ManyToManyField`, and `GenericRelation` with a separate lookup per relation, joined in Python.

## `QuerySet.explain()` before optimizing a query

`info`. Profile after every change: `QuerySet.explain()`, or django-debug-toolbar in development.

## `F()` and `Q()`

`info`. `F()` compares fields or updates from the stored value, as in `.filter(num_employees__gt=F("num_chairs"))`. `Q()` objects combine with `&`, `|`, `~`, and, since 4.1, `^`.

## `.only()` and `.defer()`

`info`. Defer a field only when you can't tell at load time whether you'll need it, and profile first. A deferred field loads in a separate query on access.

## `qs[10:20]` and `qs[::2]`

`info`. Slicing an unevaluated queryset adds `LIMIT` and `OFFSET` and runs no query, unless the slice has a step. Slice or paginate a growing table on a request path instead of evaluating it whole.

## `.iterator()` over a large result

`info`. It reads rows without caching them at the queryset level, so a second loop queries again, and on an already evaluated queryset it evaluates again. Its default `chunk_size` is 2000. MySQL doesn't stream results.

## `bulk_create()` and `bulk_update()`

`info`. `bulk_create()` and `bulk_update()` cut the number of queries.

## `len(qs)` to count, or `count()` and `exists()` before using the rows

`info`. Use `count()` unless the objects are loaded anyway. If you'll need the rows, evaluate the queryset once.

## `post_save.connect(...)` between two parts of your own project

`warning`. The signals docs: "Where possible you should opt for directly calling the handling code." Signals look loosely coupled but grow hard to follow and debug.
