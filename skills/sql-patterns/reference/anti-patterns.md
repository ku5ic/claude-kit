# Anti-patterns

Severity rubric: `skills/report-format`.

## A value concatenated into `EXECUTE`

`failure`. Dynamic SQL in PL/pgSQL built from input is SQL injection. Pass values with `EXECUTE ... USING $1`, which needs no quoting, and put identifiers in with `format('%I', name)` or `quote_ident`. Dollar quoting is for fixed text only, never for input.

## `format('%s', ...)` for an identifier or a literal

`warning`. `%s` inserts the text as is and turns NULL into an empty string. Use `%I` for an identifier, which errors on NULL, and `%L` for a literal, which writes NULL unquoted.

## `NOT IN` with a subquery

`warning`. A NULL in the subquery makes the whole test NULL. Use `NOT EXISTS`.

## `= NULL`

`failure`. Never true. Use `IS NULL`.

## `CREATE INDEX` on a busy table without `CONCURRENTLY`

`warning`. It blocks every write until the build ends. Build it `CONCURRENTLY`, outside a transaction block.

## A constraint added in one step on a large table

`warning`. The validating scan runs under a strong lock. Add it `NOT VALID`, then `VALIDATE CONSTRAINT`.

## A volatile default in `ADD COLUMN`

`warning`. It rewrites the table under ACCESS EXCLUSIVE. Add the column with no default or a constant one, then backfill.

## `BETWEEN` on timestamps

`warning`. The PostgreSQL wiki lists it under "Don't Do This". Use `>=` and `<`.

## `SELECT *` in a view

`info`. The view keeps the columns the table had when it was created, and `CREATE OR REPLACE VIEW` can only add columns at the end. List the columns.

## A large `OFFSET`

`info`. The skipped rows are still computed. Page by key.

## `timestamp`, `char(n)`, `money`, or `serial` in a new table

`info`. See Column types in `reference/schema.md`.

## Upper-case or quoted mixed-case names

`info`. Every use needs the quotes. Use lowercase names.

## Rules, or table inheritance

`info`. The PostgreSQL wiki lists both under "Don't Do This".
