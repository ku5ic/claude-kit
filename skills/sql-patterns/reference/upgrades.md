# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| PostgreSQL 19 | `standard_conforming_strings` is always on, so a backslash is an ordinary character in `'...'`; a dump made with it off won't load | `E'...'` where a backslash escape is meant; redo old dumps with it on |
| PostgreSQL 19 | `INSERT ... ON CONFLICT DO SELECT ... RETURNING` returns the conflicting row | `DO SELECT` to return the existing row |
| PostgreSQL 19 | `json_array()` over no rows returns `[]`, not NULL | Check callers that tested the result for NULL |
| PostgreSQL 19 | `REPACK`, and `REPACK (CONCURRENTLY)` without blocking reads and writes | `REPACK` in place of `VACUUM FULL` or `CLUSTER` |
| PostgreSQL 18.7 | The current minors (18.7, 17.12, 16.16, 15.20) fix `pg_restore` running code from a crafted archive (CVE-2026-116314) and a `pg_dump` tar `restore.sql` psql injection (CVE-2026-116330) | Run `pg_dump` and `pg_restore` from the current minor of the major |
| PostgreSQL 18 | A generated column is virtual by default | Write `STORED` where the value has to be stored |
| PostgreSQL 18 | A `RESTRICT` foreign key violation reports SQLSTATE 23001 (`restrict_violation`), not 23503 | Catch both codes |
| PostgreSQL 18 | `OLD` and `NEW` in `RETURNING` for `INSERT`, `UPDATE`, `DELETE`, and `MERGE` | Read the before and after values in `RETURNING` |
| PostgreSQL 18 | `EXPLAIN ANALYZE` includes `BUFFERS` | On 17 and earlier, write `EXPLAIN (ANALYZE, BUFFERS)` |
| PostgreSQL 17 | Maintenance commands (`ANALYZE`, `CREATE INDEX`, `REINDEX`, `REFRESH MATERIALIZED VIEW`, `VACUUM`, and others) run functions with a safe `search_path` | A function an expression index or materialized view uses sets its `search_path` when created |
| PostgreSQL 17 | `MERGE ... RETURNING` with `merge_action()`, and `WHEN NOT MATCHED BY SOURCE` | Use them in place of a second query after `MERGE` |
| MySQL 9.6 | `MD5()` and `SHA1()` move to the `classic_hashing` component; 9.4 deprecated them | Install the `classic_hashing` component, or stop calling them |
| MySQL 9.0 | An inline `REFERENCES` clause on a column is enforced; before, it was parsed and ignored | Check that each inline `REFERENCES` in a migration is meant as a foreign key |
| MySQL 9.0 | The server's `mysql_native_password` plugin is removed; 8.4 disabled it by default | Move accounts off `mysql_native_password` before upgrading |
| MySQL 8.4 | `restrict_fk_on_non_standard_key` is on, so a foreign key on a non-unique or partial key is rejected | Reference a primary or unique key |
| MySQL 8.4 | `mysqlpump` is removed | `mysqldump` or the MySQL Shell dump utilities |
| SQLite 3.55 | A DDL statement is blocked while another statement on the same connection is part-way through writing to its table | Finish or reset the write before the `ALTER` or `DROP` |
| SQLite 3.55 | `ALTER TABLE RENAME COLUMN` errors on a column used in a `USING` clause or `NATURAL JOIN` where it can't be renamed correctly | Rewrite the join with `ON` first |
| SQLite 3.54 | `ALTER TABLE` errors on adding, dropping, or renaming a column named `ROWID`, `_ROWID_`, or `OID` | Pick another name |
| SQLite 3.53 | `ALTER TABLE` adds and drops NOT NULL and CHECK constraints | Use it in place of the table rebuild for those |
| SQLite 3.53 | Floating-point to text conversion rounds to 17 significant digits, not 15 | Check output that formats floats as text |
