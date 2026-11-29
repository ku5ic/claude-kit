# Anti-patterns

Severity levels: the report-format skill. Traps that apply in any file of a Django app; the area files hold those of one kind of file.

## `obj.views += 1; obj.save()` under concurrent writes

`failure`. Two requests read the same value and one increment is lost. An `F()` update uses the value in the database when `save()` or `update()` runs.

```python
article.views += 1; article.save()                            # wrong
Article.objects.filter(pk=pk).update(views=F("views") + 1)    # right
```

## `update()`, `delete()`, `bulk_create()`, or `bulk_update()` where logic lives in `save()` or a signal

`warning`. `update()` and the bulk methods call no `save()` and send no `pre_save` or `post_save`, and `QuerySet.delete()` calls no model `delete()`, though it sends `pre_delete` and `post_delete`. Overridden model methods aren't called on bulk operations, and there's no workaround. Put the logic in a function the caller runs.

## `pizza.toppings.filter(...)` after `prefetch_related("toppings")`

`warning`. The filter is a new query: the prefetched cache can't help, and it hurts performance. Filter at prefetch time with `Prefetch("toppings", queryset=...)`.

## `get_or_create()` or `update_or_create()` without a database unique constraint

`warning`. They're atomic only when the database enforces uniqueness, so concurrent calls can create duplicate rows. Use them only in `POST` requests.

## User input in the SQL of `extra()`, `RawSQL`, or `raw()`

`failure`. SQL injection. Pass user values through `params`, and don't quote the placeholders. Use `extra()` only when no other queryset method expresses the query; it gets no more fixes.

Enforced by: `ruff` `S608`, `S610`, `S611`, off by default.

## `aggregate(total=Sum("amount"))` on an empty queryset

`warning`. `Sum` over no rows returns `None`, not 0.

## A typo in a `JSONField` lookup

`warning`. A lookup Django doesn't list is read as a key lookup, and no error is raised.

## `filter(name="x", Q(...))`

`failure`. A `Q` object must precede every keyword argument.

Enforced by: `ruff` `B026`, for `*args` unpacked after a keyword argument, on by default.

## `request.META["HTTP_HOST"]`

`warning`. Reading the `Host` header directly bypasses the `ALLOWED_HOSTS` check. Use `request.get_host()`, which raises `SuspiciousOperation` on an unknown host.

## `order_by("created")` on a column that isn't unique

`info`. A particular ordering is guaranteed only when the fields ordered by identify each row uniquely. Order by a set of fields that does.

## `request.FILES["upload"]` trusted as is

`failure`. Validate every uploaded file. Don't rely on `DATA_UPLOAD_MAX_MEMORY_SIZE` or `FILE_UPLOAD_MAX_MEMORY_SIZE` alone, and make sure the web server never interprets media files.
