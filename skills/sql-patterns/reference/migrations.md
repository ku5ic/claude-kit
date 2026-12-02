# Migrations

For migration files, whatever tool runs them.

## PostgreSQL: `CREATE INDEX` on a busy table without `CONCURRENTLY`

`warning`. A plain `CREATE INDEX` takes SHARE, which blocks inserts, updates, and deletes until it ends; reads go on. Build it `CONCURRENTLY`, which takes SHARE UPDATE EXCLUSIVE, scans the table twice, and can't run inside a transaction block. A failed concurrent build leaves an INVALID index that still costs every write: drop it and retry, or `REINDEX INDEX CONCURRENTLY`. A partitioned table can't take `CONCURRENTLY`; build the index on each partition concurrently, then on the parent without it.

Enforced by: Squawk `require-concurrent-index-creation`, on by default; SQLFluff `PG01`, off by default.

## PostgreSQL: a constraint added in one step on a large table

`warning`. Most `ADD CONSTRAINT` forms take ACCESS EXCLUSIVE and scan the table, and `ADD FOREIGN KEY` takes SHARE ROW EXCLUSIVE on both tables. Add it `NOT VALID` to skip the scan, then `VALIDATE CONSTRAINT`, which takes only SHARE UPDATE EXCLUSIVE. `SET NOT NULL` scans unless a valid `CHECK (col IS NOT NULL)` already proves it; since 18 a NOT NULL constraint can be `NOT VALID` too.

Enforced by: Squawk `constraint-missing-not-valid`, on by default; SQLFluff `PG02` (foreign keys), off by default.

## PostgreSQL: a volatile default in `ADD COLUMN`

`warning`. A volatile default, a stored generated column, an identity column, or a domain with constraints rewrites the table and its indexes under ACCESS EXCLUSIVE. Since 11, a constant default only writes metadata, and a virtual generated column never rewrites. Add the column with no default or a constant one, then backfill.

Enforced by: Squawk `adding-field-with-default`, on by default.

## PostgreSQL: `ALTER TABLE` locks

`info`. `ALTER TABLE` takes ACCESS EXCLUSIVE unless its docs say otherwise, the only lock that blocks a plain `SELECT`. With several subcommands, the strictest applies. A lock request waits behind any conflicting lock, so keep transactions short.

## PostgreSQL: changing a column type

`info`. A type change usually rewrites the table. It doesn't when the `USING` clause leaves the value as is and the old type is binary coercible to the new one, as between `varchar` and `text`; indexes are still rebuilt unless they'd come out the same.

Enforced by: Squawk `changing-column-type`, on by default.

## MySQL: a migration that relies on rolling back DDL

`warning`. Kit choice. Each DDL statement in its own step, safe to rerun, over one transaction wrapped around several. `ALTER TABLE`, `CREATE INDEX`, `DROP TABLE`, and other DDL commit the open transaction first, so a failed migration can't roll back the DDL before it.

## MySQL: online DDL that falls back to a table copy

`warning`. Changing a column's type takes `ALGORITHM=COPY`, which blocks writes. Name `ALGORITHM=INSTANT` or `INPLACE` and `LOCK=NONE` on the statement, so it fails with an error instead of copying.

## MySQL: DDL while a long transaction holds the table

`warning`. DDL waits for the metadata lock of every open transaction on the table, and while it waits, its pending exclusive lock blocks every later transaction on that table. End long transactions before running it.

## SQLite: `ALTER TABLE` beyond what it supports

`info`. `ALTER TABLE` renames a table or column, adds or drops a column, and since 3.53 adds or drops NOT NULL and CHECK constraints. Any other change uses the documented rebuild: turn `foreign_keys` off, then in one transaction create the new table, copy the rows, drop the old table, rename the new one, and run `PRAGMA foreign_key_check` before committing. Don't rename the old table first. `DROP COLUMN` fails on a key, unique, or indexed column, or one a constraint, generated column, trigger, or view uses.
