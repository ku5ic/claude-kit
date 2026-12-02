# Migrations

For migration files, whatever tool runs them.

## PostgreSQL: `ALTER TABLE` locks

`info`. `ALTER TABLE` takes ACCESS EXCLUSIVE unless its docs say otherwise, the only lock that blocks a plain `SELECT`. With several subcommands, the strictest applies. A lock request waits behind any conflicting lock, so keep transactions short.

## MySQL: a migration that relies on rolling back DDL

`warning`. Kit choice. Each DDL statement in its own step, safe to rerun, over one transaction wrapped around several. `ALTER TABLE`, `CREATE INDEX`, `DROP TABLE`, and other DDL commit the open transaction first, so a failed migration can't roll back the DDL before it.

## MySQL: online DDL that falls back to a table copy

`warning`. Changing a column's type takes `ALGORITHM=COPY`, which blocks writes. Name `ALGORITHM=INSTANT` or `INPLACE` and `LOCK=NONE` on the statement, so it fails with an error instead of copying.

## MySQL: DDL while a long transaction holds the table

`warning`. DDL waits for the metadata lock of every open transaction on the table, and while it waits, its pending exclusive lock blocks every later transaction on that table. End long transactions before running it.

## SQLite: `ALTER TABLE` beyond what it supports

`info`. `ALTER TABLE` renames a table or column, adds or drops a column, and since 3.53 adds or drops NOT NULL and CHECK constraints. Any other change uses the documented rebuild: turn `foreign_keys` off, then in one transaction create the new table, copy the rows, drop the old table, rename the new one, and run `PRAGMA foreign_key_check` before committing. Don't rename the old table first. `DROP COLUMN` fails on a key, unique, or indexed column, or one a constraint, generated column, trigger, or view uses.
