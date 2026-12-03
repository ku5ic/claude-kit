# Anti-patterns

Severity rubric: `skills/report-format`.

## `= NULL`

`failure`. It's never true, since a comparison with NULL yields NULL. Write `IS NULL`.

Enforced by: SQLFluff `CV05`, on by default.

## `NOT IN` with a subquery

`warning`. When the subquery returns a NULL and nothing matches, the test yields NULL, not true, so the row drops out. Use `NOT EXISTS`. MySQL's `NOT IN` is `<> ALL`, unknown when the list holds a NULL.

## A value concatenated into dynamic SQL

`failure`. Building SQL from input is SQL injection. Pass values as parameters, and take an identifier or keyword only from an allowlist, since a parameter can stand for a value, never a name. PostgreSQL PL/pgSQL passes values with `EXECUTE ... USING $1` and names with `format('%I', name)` or `quote_ident`; dollar quoting is for fixed text only. MySQL passes them with `PREPARE ... FROM` and `EXECUTE ... USING @var`.

## `BETWEEN` on timestamps

`warning`. Both ends are included, so a range ending at midnight takes the next day's first instant too. Use `>=` and `<`. The PostgreSQL wiki lists it under "Don't Do This".

## PostgreSQL, MySQL: `LIMIT` without an `ORDER BY` on unique columns

`warning`. PostgreSQL returns an unpredictable subset, and MySQL returns tied rows in any order. Order by columns that make each row unique.

Enforced by: SQLFluff `AM09`, on by default (a missing `ORDER BY` only).

## PostgreSQL: `format('%s', ...)` for an identifier or a literal

`warning`. `%s` inserts the text as is and turns NULL into an empty string. Use `%I` for an identifier, which errors on NULL, and `%L` for a literal, which writes NULL unquoted.

## PostgreSQL: a large `OFFSET`

`info`. Kit choice. Page by the last key seen, as in `WHERE id > $1 ORDER BY id LIMIT 50`, over a large `OFFSET`, whose skipped rows are still computed.

## PostgreSQL, MySQL: `SELECT *` in a view

`info`. The view keeps the columns the table had when it was created, and PostgreSQL's `CREATE OR REPLACE VIEW` can only add columns at the end. List the columns.

Enforced by: SQLFluff `AM04`, on by default (any `*`).

## PostgreSQL: `timestamp`, `char(n)`, `money`, or `serial` in a new table

`info`. Use `GENERATED ALWAYS AS IDENTITY` (since 10) over `serial`, which is a default on a sequence, not a type. Use `timestamptz` over `timestamp`, which silently drops a zone in its input. Use `text`, with a `CHECK` for a real limit, over `varchar(n)` and `char(n)`, since there is no speed difference and `char(n)` pads and is usually the slowest. Don't use `money`, which stores no currency and formats by locale; the PostgreSQL wiki lists it under "Don't Do This".

Enforced by: Squawk `prefer-timestamptz`, `ban-char-field`, and `prefer-identity`, on by default.

## PostgreSQL: upper-case or quoted mixed-case names

`info`. Unquoted names fold to lowercase, so a quoted `"UserId"` needs its quotes on every use. Use lowercase names.

## PostgreSQL: rules, or table inheritance

`info`. Don't add either in new code. Use a trigger in place of a rule, and foreign keys in place of inheritance. The PostgreSQL wiki lists both under "Don't Do This", since a rule rewrites the query and all non-trivial rules are incorrect.

## PostgreSQL: `PGPASSWORD` for `pg_dump` or `psql`

`warning`. Some systems let other users read a process's environment. Use `~/.pgpass`, which libpq ignores unless its mode is `0600`, or a `PGSERVICE` entry in `pg_service.conf`.

## PostgreSQL: `pg_dump -F p` for a large database

`warning`. Kit choice. Over a few hundred MB, use `-F c` or `-F d`, not `-F p`. Plain SQL can't go through `pg_restore`, so it gets no selective or parallel restore.

## PostgreSQL: `pg_restore -j` reading a pipe

`warning`. `-j` takes only the custom or directory format, read from a regular file or directory, never a pipe or standard input. Restore the dump to a file first.

## MySQL: `mysqldump --single-transaction` with non-InnoDB tables or DDL running

`warning`. Only InnoDB tables come out consistent, and an `ALTER`, `CREATE`, `DROP`, `RENAME`, or `TRUNCATE TABLE` from another connection can make the dump read wrong contents or fail. Run it when no DDL runs.

## MySQL: `TIMESTAMP` for dates past 2038

`warning`. `TIMESTAMP` ends at `2038-01-19 03:14:07` UTC. Use `DATETIME`, which runs to 9999 and which MySQL stores with no zone conversion.

## MySQL: `ON DUPLICATE KEY UPDATE` on a table with several unique indexes

`warning`. When the new row matches more than one row, only one is updated. The MySQL docs advise against it.

## MySQL: table names that differ only in case

`info`. Table and database names are case-sensitive on most Unix systems and not on Windows. Write them in lowercase.

## MySQL: `utf8`, `utf8mb3`, `ZEROFILL`, integer display widths, `FLOAT(M,D)`, or `SQL_CALC_FOUND_ROWS` in new code

`info`. All are deprecated. Use `utf8mb4`, `LPAD()` for padding, and a second `COUNT(*)` query in place of `FOUND_ROWS()`.

## SQLite: foreign keys without `PRAGMA foreign_keys = ON`

`failure`. Foreign keys are off by default and turned on per connection, so every constraint is declared and never checked. Run the pragma on each connection, outside a transaction.

## SQLite: a double-quoted name that resolves to nothing

`warning`. SQLite reads it as a string literal, so a misspelled column compares against text. Its docs warn against relying on that, and `-DSQLITE_DQS=0` turns it off; the CLI has it off since 3.41.

## SQLite: a column type relied on to reject wrong values

`warning`. Any column stores any type, and a length such as `VARCHAR(255)` is ignored. Declare the table `STRICT` (since 3.37) to make the types binding.
