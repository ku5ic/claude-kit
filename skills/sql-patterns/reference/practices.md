# Practices

## NULL-safe comparison

`info`. To compare with NULLs treated as equal, write PostgreSQL's `IS [NOT] DISTINCT FROM`, MySQL's `<=>`, or SQLite's `IS` and `IS NOT` (`IS [NOT] DISTINCT FROM` since 3.39).

## `count(*)` and aggregates over no rows

`info`. `count(*)` counts rows and `count(col)` counts non-NULL values. `sum` and `avg` return NULL over zero rows, so wrap them in `coalesce` where 0 is meant; SQLite's `total()` returns 0.0.

## Unique indexes and NULLs

`info`. A unique index allows many NULLs on every engine. PostgreSQL 15 and later treat them as equal with `NULLS NOT DISTINCT`.

## Names

`info`. Write names in lowercase and never quote them. PostgreSQL folds unquoted names to lowercase. MySQL quotes with backticks, and reads `"..."` as a name only under `ANSI_QUOTES`. SQLite takes `"x"`, `[x]`, and backticks.

## Strings and comments

`info`. Write strings in single quotes with a quote inside doubled as `''`, and comments as `--` and `/* */`, the forms every engine reads. MySQL also reads `#` as a comment, and `--` only when whitespace follows; `/*! ... */` and `/*+ ... */` run there as SQL or optimizer hints. A backslash escapes in MySQL strings unless `NO_BACKSLASH_ESCAPES` is set, and only in PostgreSQL's `E'...'` strings; SQLite has no backslash escapes. PostgreSQL block comments nest, SQLite's don't, and MySQL deprecates nesting.

## Timestamps

`info`. Kit choice. Store and compare times in UTC, not a session or server zone. PostgreSQL's `timestamptz` stores UTC and shows the session zone. MySQL converts `TIMESTAMP` from the session zone to UTC and leaves `DATETIME` as written. SQLite has no date type, and its date functions work in UTC.

## Window functions

`info`. A window function keeps every row and runs only in the select list and `ORDER BY`. Filter on its result from an outer query. With `ORDER BY`, the default frame runs from the partition start to the current row's peers.

## Foreign key indexes

`info`. PostgreSQL and SQLite don't index the referencing columns of a foreign key, so add the index; MySQL creates one.

## Isolation and retries

`info`. Retry a transaction the engine aborts. PostgreSQL defaults to Read Committed, its Read Uncommitted behaves as Read Committed, and its Repeatable Read also prevents phantom reads; under Repeatable Read or Serializable, retry on SQLSTATE 40001. MySQL InnoDB defaults to Repeatable Read; re-run a transaction that fails on a deadlock. SQLite transactions are serializable with one writer at a time; a read transaction that turns into a write can fail with `SQLITE_BUSY`, and `BEGIN IMMEDIATE` starts the write at once, so it can fail there instead.

## PostgreSQL, MySQL: `EXPLAIN ANALYZE` runs the statement

`info`. In PostgreSQL, wrap an `INSERT`, `UPDATE`, `DELETE`, or `MERGE` in `BEGIN; ... ROLLBACK;`. MySQL's runs `SELECT`, multi-table `UPDATE` and `DELETE`, and `TABLE`. SQLite has `EXPLAIN QUERY PLAN`, whose output format may change between releases.

## MySQL: strict SQL mode

`info`. Keep `STRICT_TRANS_TABLES`, in the 8.4 default mode. Without strict mode, MySQL stores an adjusted value for invalid or missing input and only warns.

## PostgreSQL: identity columns

`info`. `GENERATED ALWAYS` accepts a value from an insert only with `OVERRIDING SYSTEM VALUE`, and `BY DEFAULT` accepts one any time. Neither identity nor `serial` adds a unique or primary key constraint, so declare the key.

## Partial and expression indexes

`info`. A partial index covers the rows its `WHERE` matches, as in `CREATE UNIQUE INDEX ON runs (task_id) WHERE success`, on PostgreSQL and SQLite. An expression index, such as one on `lower(email)`, serves queries that write the expression the same way, and costs more on every insert and update. MySQL builds one from a functional key part, as a hidden virtual generated column.

## Upserts

`info`. PostgreSQL's `INSERT ... ON CONFLICT` (since 9.5) is an atomic insert-or-update under concurrency. `DO UPDATE` needs a conflict target, reads the proposed row as `excluded`, and can't touch the same row twice in one statement. SQLite's `ON CONFLICT` (since 3.24) takes `excluded` too, and needs a conflict target on every clause but the last. MySQL's `ON DUPLICATE KEY UPDATE` names the new row with a row alias, `VALUES (...) AS new ... c = new.a`, since `VALUES()` there is deprecated.

## PostgreSQL: `MERGE` (since 15)

`info`. It's batch-oriented, and the docs say it isn't interchangeable with `ON CONFLICT`. It doesn't run on a materialized view, a foreign table, or a table with rules, or with `WITH RECURSIVE`.

## CTEs and `LATERAL`

`info`. Since PostgreSQL 12, a CTE with no side effects, used once and not recursive, is inlined, and `MATERIALIZED` and `NOT MATERIALIZED` override that; a data-modifying CTE always runs to completion. Since SQLite 3.35, a CTE used more than once is materialized by default, and the two keywords are hints. `LATERAL` lets a subquery in `FROM` read the items before it, on PostgreSQL and as MySQL's lateral derived table; `LEFT JOIN LATERAL ... ON true` keeps rows with no match.

## Dumps

`info`. PostgreSQL's `pg_dump` takes a consistent snapshot without blocking other work, but dumps one database and no roles or tablespaces; add `pg_dumpall --globals-only` for those. Only the directory format dumps in parallel. MySQL's `mysqldump --single-transaction` dumps InnoDB tables without locks; add `--quick` for large tables, and a physical backup suits large data better, since the docs say `mysqldump` isn't a fast or scalable backup. Back up a live SQLite database with the online backup API, the CLI's `.backup`, or `VACUUM INTO`, whose target must not exist or be empty, and which can leave a corrupt file if interrupted.
