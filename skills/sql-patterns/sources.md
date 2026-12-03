# sql-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- PostgreSQL versioning policy and release notes: https://www.postgresql.org/support/versioning/, https://www.postgresql.org/docs/release/
- PostgreSQL wiki, Don't Do This: https://wiki.postgresql.org/wiki/Don't_Do_This
- MySQL 8.4 and 9.x release notes and end-of-life notice: https://dev.mysql.com/doc/relnotes/mysql/8.4/en/, https://dev.mysql.com/doc/relnotes/mysql/9.0/en/, https://www.mysql.com/support/eol-notice.html
- SQLite release log: https://www.sqlite.org/changes.html
- OWASP SQL Injection Prevention Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html

### Version notes

Checked: 2026-12-02 against https://www.postgresql.org/support/versioning/, https://dev.mysql.com/doc/relnotes/mysql/9.0/en/, https://www.sqlite.org/changes.html

- PostgreSQL 19.0 (2026-11-19) is current; 18.7, 17.12, 16.16, and 15.20 (2026-11-12) are the other supported minors, and 14 ended 2026-11-12. MySQL 8.4.13.1 and 9.7.4.1 (2026-11-24); 8.4 and 9.7 are LTS, and 8.0 reached end of life in April 2026. SQLite 3.54.1 (2026-10-16).
- 2026-12-02: rewritten to the pattern skill standard and made engine agnostic. Rules that hold on PostgreSQL, MySQL, and SQLite carry no engine name; every other entry names its engine. `queries.md` and `schema.md` went into the four standard files; `migrations.md` stays as the area file for migration files. The pg_dump entries came from backup-patterns, and MySQL and SQLite dump entries were added beside them.
- 18: `BUFFERS` on by default under `EXPLAIN ANALYZE`, `OLD` and `NEW` in `RETURNING`, NOT NULL constraints can be `NOT VALID`.

### Claims

- PostgreSQL 19 current, 15 to 18 supported: https://www.postgresql.org/support/versioning/
- MySQL 8.0 end of life, 8.4 and 9.7 LTS: https://www.mysql.com/support/eol-notice.html, https://dev.mysql.com/doc/refman/9.7/en/mysql-releases.html
- SQLite 3.54.1: https://www.sqlite.org/changes.html

## reference/anti-patterns.md

### Claims

- `= NULL`: https://www.postgresql.org/docs/current/functions-comparison.html, https://dev.mysql.com/doc/refman/8.4/en/working-with-null.html, https://www.sqlite.org/lang_expr.html; SQLFluff `CV05`: https://docs.sqlfluff.com/en/stable/reference/rules/convention.html
- `NOT IN`: https://www.postgresql.org/docs/current/functions-subquery.html, https://wiki.postgresql.org/wiki/Don't_Do_This, https://dev.mysql.com/doc/refman/8.4/en/all-subqueries.html ("NOT IN is an alias for <> ALL"), https://www.sqlite.org/lang_expr.html (the IN and NOT IN table)
- Dynamic SQL: https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html ("strict allow-list"), https://www.postgresql.org/docs/current/plpgsql-statements.html, https://dev.mysql.com/doc/refman/8.4/en/prepare.html, https://dev.mysql.com/doc/refman/8.4/en/execute.html
- `BETWEEN`: https://wiki.postgresql.org/wiki/Don't_Do_This, https://dev.mysql.com/doc/refman/8.4/en/comparison-operators.html, https://www.sqlite.org/lang_expr.html
- `LIMIT` without a unique `ORDER BY`: https://www.postgresql.org/docs/current/queries-limit.html, https://dev.mysql.com/doc/refman/8.4/en/limit-optimization.html; SQLFluff `AM09`: https://docs.sqlfluff.com/en/stable/reference/rules/ambiguous.html. SQLite: could not verify (lang_select.html fetch cut off)
- `format('%s')`, `%I`, `%L`: https://www.postgresql.org/docs/current/functions-string.html
- A large `OFFSET`: https://www.postgresql.org/docs/current/queries-limit.html; the keyset form is a kit choice, kept from the earlier version
- `SELECT *` in a view: https://www.postgresql.org/docs/current/sql-createview.html, https://dev.mysql.com/doc/refman/8.4/en/create-view.html ("frozen"); SQLFluff `AM04`: https://docs.sqlfluff.com/en/stable/reference/rules/ambiguous.html
- Column types: https://www.postgresql.org/docs/current/datatype-numeric.html, https://www.postgresql.org/docs/release/10.0/, https://www.postgresql.org/docs/current/datatype-datetime.html, https://www.postgresql.org/docs/current/datatype-character.html, https://www.postgresql.org/docs/current/datatype-money.html, https://wiki.postgresql.org/wiki/Don't_Do_This; Squawk rules: https://squawkhq.com/docs/prefer-timestamptz, https://squawkhq.com/docs/ban-char-field, https://squawkhq.com/docs/prefer-identity
- Upper-case names: https://www.postgresql.org/docs/current/sql-syntax-lexical.html
- Rules and inheritance, trigger and foreign keys instead: https://wiki.postgresql.org/wiki/Don't_Do_This
- `PGPASSWORD`, `~/.pgpass` mode: https://www.postgresql.org/docs/current/libpq-envars.html, https://www.postgresql.org/docs/current/libpq-pgpass.html; `pg_service.conf` as a place for the password: could not verify, https://www.postgresql.org/docs/current/libpq-pgservice.html doesn't say
- `pg_dump -F p`: https://www.postgresql.org/docs/current/app-pgdump.html; the size threshold is a kit choice, kept from the earlier version
- `pg_restore -j` from a pipe: https://www.postgresql.org/docs/current/app-pgrestore.html
- `mysqldump --single-transaction`: https://dev.mysql.com/doc/refman/8.4/en/mysqldump.html
- MySQL `TIMESTAMP` range: https://dev.mysql.com/doc/refman/8.4/en/datetime.html
- `ON DUPLICATE KEY UPDATE` with several unique indexes: https://dev.mysql.com/doc/refman/8.4/en/insert-on-duplicate.html
- MySQL name case: https://dev.mysql.com/doc/refman/8.4/en/identifier-case-sensitivity.html
- MySQL deprecations: https://dev.mysql.com/doc/refman/8.4/en/charset-unicode-utf8mb3.html, https://dev.mysql.com/doc/refman/8.4/en/numeric-type-attributes.html, https://dev.mysql.com/doc/refman/8.4/en/floating-point-types.html, https://dev.mysql.com/doc/refman/8.4/en/information-functions.html
- SQLite foreign keys: https://www.sqlite.org/foreignkeys.html
- SQLite double-quoted strings: https://www.sqlite.org/lang_keywords.html, https://www.sqlite.org/quirks.html
- SQLite flexible typing, `STRICT`: https://www.sqlite.org/datatype3.html, https://www.sqlite.org/stricttables.html

## reference/practices.md

### Claims

- NULL-safe comparison: https://www.postgresql.org/docs/current/functions-comparison.html, https://dev.mysql.com/doc/refman/8.4/en/comparison-operators.html, https://www.sqlite.org/lang_expr.html, https://www.sqlite.org/releaselog/3_39_0.html
- `count` and aggregates: https://www.postgresql.org/docs/current/functions-aggregate.html, https://dev.mysql.com/doc/refman/8.4/en/aggregate-functions.html, https://www.sqlite.org/lang_aggfunc.html
- Unique indexes and NULLs: https://www.postgresql.org/docs/current/indexes-unique.html, https://www.postgresql.org/docs/release/15.0/, https://dev.mysql.com/doc/refman/8.4/en/create-table.html, https://www.sqlite.org/nulls.html
- Names: https://www.postgresql.org/docs/current/sql-syntax-lexical.html, https://dev.mysql.com/doc/refman/8.4/en/identifiers.html, https://www.sqlite.org/lang_keywords.html
- Strings and comments: https://www.postgresql.org/docs/current/sql-syntax-lexical.html, https://dev.mysql.com/doc/refman/8.4/en/comments.html, https://dev.mysql.com/doc/refman/8.4/en/string-literals.html, https://www.sqlite.org/lang_expr.html, https://www.sqlite.org/lang_comment.html
- Timestamps (UTC throughout is a kit choice): https://www.postgresql.org/docs/current/datatype-datetime.html, https://dev.mysql.com/doc/refman/8.4/en/datetime.html, https://www.sqlite.org/datatype3.html, https://www.sqlite.org/lang_datefunc.html
- Window functions: https://www.postgresql.org/docs/current/tutorial-window.html, https://dev.mysql.com/doc/refman/8.4/en/window-functions-usage.html, https://www.sqlite.org/windowfunctions.html
- Foreign key indexes: https://www.postgresql.org/docs/current/ddl-constraints.html, https://www.sqlite.org/foreignkeys.html, https://dev.mysql.com/doc/refman/8.4/en/create-table-foreign-keys.html
- Isolation and retries: https://www.postgresql.org/docs/current/transaction-iso.html, https://dev.mysql.com/doc/refman/8.4/en/innodb-transaction-isolation-levels.html, https://dev.mysql.com/doc/refman/8.4/en/innodb-deadlocks-handling.html, https://www.sqlite.org/isolation.html, https://www.sqlite.org/lang_transaction.html
- `EXPLAIN ANALYZE`: https://www.postgresql.org/docs/current/sql-explain.html, https://dev.mysql.com/doc/refman/8.4/en/explain.html, https://www.sqlite.org/eqp.html
- MySQL strict mode: https://dev.mysql.com/doc/refman/8.4/en/sql-mode.html
- PostgreSQL identity columns: https://www.postgresql.org/docs/current/ddl-identity-columns.html, https://www.postgresql.org/docs/current/datatype-numeric.html, https://www.postgresql.org/docs/current/sql-createtable.html
- Partial and expression indexes: https://www.postgresql.org/docs/current/indexes-partial.html, https://www.postgresql.org/docs/current/indexes-expressional.html, https://www.sqlite.org/partialindex.html, https://www.sqlite.org/expridx.html, https://dev.mysql.com/doc/refman/8.4/en/create-index.html
- Upserts: https://www.postgresql.org/docs/current/sql-insert.html, https://www.postgresql.org/docs/release/9.5.0/, https://www.sqlite.org/lang_upsert.html, https://dev.mysql.com/doc/refman/8.4/en/insert-on-duplicate.html
- `MERGE`: https://www.postgresql.org/docs/current/sql-merge.html, https://www.postgresql.org/docs/release/15.0/
- CTEs and `LATERAL`: https://www.postgresql.org/docs/release/12.0/, https://www.postgresql.org/docs/current/queries-with.html, https://www.sqlite.org/lang_with.html, https://www.postgresql.org/docs/current/queries-table-expressions.html, https://dev.mysql.com/doc/refman/8.4/en/lateral-derived-tables.html
- Dumps: https://www.postgresql.org/docs/current/app-pgdump.html, https://www.postgresql.org/docs/current/backup-dump.html, https://www.postgresql.org/docs/current/app-pg-dumpall.html, https://dev.mysql.com/doc/refman/8.4/en/mysqldump.html, https://www.sqlite.org/backup.html, https://www.sqlite.org/lang_vacuum.html

## reference/migrations.md

### Claims

- `CREATE INDEX`, `CONCURRENTLY`, INVALID index, partitions: https://www.postgresql.org/docs/current/sql-createindex.html, https://www.postgresql.org/docs/current/explicit-locking.html; Squawk: https://squawkhq.com/docs/require-concurrent-index-creation; SQLFluff `PG01`: https://docs.sqlfluff.com/en/stable/reference/rules/postgres.html
- Constraints, `NOT VALID`, `SET NOT NULL`: https://www.postgresql.org/docs/current/sql-altertable.html, https://www.postgresql.org/docs/release/18.0/; Squawk: https://squawkhq.com/docs/constraint-missing-not-valid; SQLFluff `PG02`
- `ADD COLUMN` defaults, virtual columns: https://www.postgresql.org/docs/current/sql-altertable.html, https://www.postgresql.org/docs/release/11.0/; Squawk: https://squawkhq.com/docs/adding-field-with-default
- `ALTER TABLE` locks: https://www.postgresql.org/docs/current/sql-altertable.html, https://www.postgresql.org/docs/current/explicit-locking.html, https://www.postgresql.org/docs/current/sql-lock.html
- Type change: https://www.postgresql.org/docs/current/sql-altertable.html; Squawk: https://squawkhq.com/docs/changing-column-type
- MySQL implicit commit: https://dev.mysql.com/doc/refman/8.4/en/implicit-commit.html; one statement per step is a kit choice
- MySQL online DDL: https://dev.mysql.com/doc/refman/8.4/en/innodb-online-ddl-operations.html, https://dev.mysql.com/doc/refman/8.4/en/alter-table.html
- MySQL metadata locks: https://dev.mysql.com/doc/refman/8.4/en/innodb-online-ddl-performance.html, https://dev.mysql.com/doc/refman/8.4/en/metadata-locking.html
- SQLite `ALTER TABLE` and the rebuild: https://www.sqlite.org/lang_altertable.html

## reference/upgrades.md

### Claims

- PostgreSQL 19 rows: https://www.postgresql.org/docs/release/19.0/
- PostgreSQL dump and restore CVEs: https://www.postgresql.org/support/security/
- PostgreSQL 18 rows: https://www.postgresql.org/docs/release/18.0/
- PostgreSQL 17 rows: https://www.postgresql.org/docs/release/17.0/
- MySQL 9.0 rows: https://dev.mysql.com/doc/relnotes/mysql/9.0/en/news-9-0-0.html
- MySQL 9.6 and 9.4 hashing: https://dev.mysql.com/doc/relnotes/mysql/9.6/en/news-9-6-0.html, https://dev.mysql.com/doc/relnotes/mysql/9.4/en/news-9-4-0.html
- MySQL 8.4 rows: https://dev.mysql.com/doc/relnotes/mysql/8.4/en/news-8-4-0.html
- SQLite rows: https://www.sqlite.org/changes.html

## reference/tooling.md

### Claims

- SQLFluff 4.5.0, `rules = all`, dialects, PG rules: https://github.com/sqlfluff/sqlfluff/releases/tag/4.5.0, https://docs.sqlfluff.com/en/stable/configuration/default_configuration.html, https://docs.sqlfluff.com/en/stable/configuration/rule_configuration.html, https://docs.sqlfluff.com/en/stable/reference/rules/postgres.html
- Squawk 2.74.0 rules and opt-in list: https://github.com/sbdchd/squawk/releases/tag/v2.74.0, https://squawkhq.com/docs/rules, https://github.com/sbdchd/squawk/blob/v2.74.0/crates/squawk_linter/src/lib.rs
- MySQL Shell upgrade checker: https://dev.mysql.com/doc/mysql-shell/8.4/en/mysql-shell-utilities-upgrade.html
