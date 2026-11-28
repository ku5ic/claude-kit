# Migrations

## Locks

- `ALTER TABLE` takes ACCESS EXCLUSIVE unless its docs say otherwise, the only lock that blocks a plain `SELECT`. With several subcommands, the strictest one applies.
- A lock request waits for as long as it takes. Keep transactions short.

## Adding a column

- Since 11, `ADD COLUMN` with a constant default only writes metadata.
- A volatile default, a stored generated column, an identity column, or a domain with constraints rewrites the whole table and its indexes.

## Adding a constraint

- `ADD FOREIGN KEY` takes SHARE ROW EXCLUSIVE on both tables. A `CHECK` and most other constraints take ACCESS EXCLUSIVE.
- Add it `NOT VALID` to skip the scan, then run `VALIDATE CONSTRAINT`, which takes only SHARE UPDATE EXCLUSIVE.
- `SET NOT NULL` scans the table unless a valid `CHECK (col IS NOT NULL)` already proves it. Since 18, a NOT NULL constraint can be `NOT VALID` too.

## Changing a column type

- A type change usually rewrites the table. It doesn't when the `USING` clause leaves the value as is and the old type is binary coercible to the new one, as `varchar` to `text` is.

## Building an index

- A plain `CREATE INDEX` takes SHARE, which blocks inserts, updates, and deletes until it finishes. Reads go on.
- `CREATE INDEX CONCURRENTLY` takes SHARE UPDATE EXCLUSIVE and doesn't block writes. It scans the table twice, takes longer, and can't run inside a transaction block.
- A failed concurrent build leaves an INVALID index that still slows every write. Drop it and retry, or `REINDEX INDEX CONCURRENTLY`.
- A partitioned table can't take `CONCURRENTLY` directly. Build the index on each partition concurrently, then on the parent without it.
