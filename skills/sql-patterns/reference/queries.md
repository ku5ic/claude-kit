# Queries

## NULL

- `x = NULL` is never true, since `7 = NULL` yields NULL. Write `IS NULL`, or `IS [NOT] DISTINCT FROM` for a comparison that treats NULLs as equal.
- `NOT IN (subquery)` yields NULL, not true, when the subquery returns a NULL and nothing matches. Use `NOT EXISTS`.
- `count(*)` counts rows and `count(col)` counts non-NULL values. `sum` and the other aggregates return NULL over zero rows, so wrap them in `coalesce` where 0 is meant.

## Paging

- Rows skipped by `OFFSET` are still computed, so a large offset is slow. Page by the last key seen (`WHERE id > $1 ORDER BY id LIMIT 50`).
- `LIMIT` with no `ORDER BY` returns an unpredictable subset.

## Upserts

- `INSERT ... ON CONFLICT` (since 9.5) gives an atomic insert-or-update under concurrency. `DO UPDATE` needs a conflict target and reads the proposed row as `excluded`. One statement can't touch the same row twice.
- `MERGE` (since 15) is batch-oriented. 17 added `RETURNING` with `merge_action()` and `WHEN NOT MATCHED BY SOURCE`, and 18 added `OLD` and `NEW` in `RETURNING`. It doesn't run on materialized views, foreign tables, or with `WITH RECURSIVE`, and the docs say it isn't interchangeable with `ON CONFLICT`.

## CTEs, `LATERAL`, and windows

- Since 12, a CTE with no side effects, used once and not recursive, is inlined into the query. `MATERIALIZED` and `NOT MATERIALIZED` override that. Before 12, every CTE was materialized.
- A data-modifying CTE always runs to completion.
- `LATERAL` lets a subquery in `FROM` read the items before it. `LEFT JOIN LATERAL ... ON true` keeps rows with no match.
- A window function keeps every row, and runs only in the select list and `ORDER BY`. Filter on its result from an outer query. With `ORDER BY`, the default frame runs from the partition start to the current row's peers.

## Plans

- `EXPLAIN ANALYZE` runs the statement. Wrap an `INSERT`, `UPDATE`, `DELETE`, or `MERGE` in `BEGIN; ... ROLLBACK;`.
- Since 18, `ANALYZE` includes `BUFFERS`. On 17 and earlier, write `EXPLAIN (ANALYZE, BUFFERS)`.

## Isolation

- Read Committed is the default, and Read Uncommitted behaves as Read Committed.
- PostgreSQL's Repeatable Read also prevents phantom reads.
- Under Repeatable Read or Serializable, retry a transaction that fails with SQLSTATE 40001.

## Dialects

- MySQL reads `#` as a line comment, and `--` only when a space or control character follows. `/*! ... */` and `/*+ ... */` run as SQL or optimizer hints there.
- MySQL quotes strings with `'` or `"`, and a backslash escapes unless `NO_BACKSLASH_ESCAPES` is set. SQLite and plain PostgreSQL strings have no backslash escapes. PostgreSQL's `E'...'` does.
- PostgreSQL block comments nest. SQLite's don't, and MySQL deprecates nesting.
