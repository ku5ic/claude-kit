# sql-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- PostgreSQL versioning policy: https://www.postgresql.org/support/versioning/
- PostgreSQL release notes: https://www.postgresql.org/docs/release/
- PostgreSQL wiki, Don't Do This: https://wiki.postgresql.org/wiki/Don't_Do_This
- MySQL 8.4 comments and literals: https://dev.mysql.com/doc/refman/8.4/en/comments.html, https://dev.mysql.com/doc/refman/8.4/en/string-literals.html
- SQLite expressions and keywords: https://www.sqlite.org/lang_expr.html, https://www.sqlite.org/lang_keywords.html

### Version notes

Checked: 2026-11-28 against https://www.postgresql.org/support/versioning/

- 19.0 (2026-11-19) is current. 18.7, 17.12, 16.16, and 15.20 are the other supported minors.
- 18: `BUFFERS` on by default under `EXPLAIN ANALYZE`, `OLD` and `NEW` in `MERGE ... RETURNING`, NOT NULL constraints can be `NOT VALID`.
- 17: `MERGE ... RETURNING` with `merge_action()`, `WHEN NOT MATCHED BY SOURCE`.
- 15: `MERGE`, `NULLS NOT DISTINCT`.
- Not yet guidance here: PostgreSQL 19's `ON CONFLICT DO SELECT`, whose release version wasn't confirmed.

## reference/schema.md

### Claims

- Column types, `serial` and identity: https://www.postgresql.org/docs/current/datatype-numeric.html, https://www.postgresql.org/docs/current/ddl-identity-columns.html, https://www.postgresql.org/docs/release/10.0/
- Column types, `timestamptz`: https://www.postgresql.org/docs/current/datatype-datetime.html
- Column types, `text`: https://www.postgresql.org/docs/current/datatype-character.html
- Column types, `money`: https://wiki.postgresql.org/wiki/Don't_Do_This
- Names, case folding: https://www.postgresql.org/docs/current/sql-syntax-lexical.html
- Names, MySQL: https://dev.mysql.com/doc/refman/8.4/en/identifiers.html
- Names, SQLite: https://www.sqlite.org/lang_keywords.html
- Indexes, partial: https://www.postgresql.org/docs/current/indexes-partial.html
- Indexes, expression: https://www.postgresql.org/docs/current/indexes-expressional.html
- Indexes, `NULLS NOT DISTINCT`: https://www.postgresql.org/docs/release/15.0/

## reference/migrations.md

### Claims

- Locks, `ALTER TABLE`, adding a column, adding a constraint, changing a type: https://www.postgresql.org/docs/current/sql-altertable.html
- Locks, lock modes and waiting: https://www.postgresql.org/docs/current/explicit-locking.html
- Adding a column, since 11: https://www.postgresql.org/docs/release/11.0/
- Adding a constraint, NOT NULL `NOT VALID` in 18: https://www.postgresql.org/docs/release/18.0/
- Building an index: https://www.postgresql.org/docs/current/sql-createindex.html

## reference/queries.md

### Claims

- NULL, comparisons: https://www.postgresql.org/docs/current/functions-comparison.html
- NULL, `NOT IN`: https://www.postgresql.org/docs/current/functions-subquery.html
- NULL, aggregates: https://www.postgresql.org/docs/current/functions-aggregate.html
- Paging: https://www.postgresql.org/docs/current/queries-limit.html
- Upserts, `ON CONFLICT`: https://www.postgresql.org/docs/current/sql-insert.html, https://www.postgresql.org/docs/release/9.5.0/
- Upserts, `MERGE`: https://www.postgresql.org/docs/current/sql-merge.html, https://www.postgresql.org/docs/release/15.0/, https://www.postgresql.org/docs/release/17.0/, https://www.postgresql.org/docs/release/18.0/
- CTEs: https://www.postgresql.org/docs/release/12.0/, https://www.postgresql.org/docs/current/queries-with.html
- `LATERAL`: https://www.postgresql.org/docs/current/queries-table-expressions.html
- Windows: https://www.postgresql.org/docs/current/tutorial-window.html
- Plans: https://www.postgresql.org/docs/current/sql-explain.html, https://www.postgresql.org/docs/release/18.0/
- Isolation: https://www.postgresql.org/docs/current/transaction-iso.html
- Dialects, MySQL: https://dev.mysql.com/doc/refman/8.4/en/comments.html, https://dev.mysql.com/doc/refman/8.4/en/string-literals.html
- Dialects, PostgreSQL strings and comments: https://www.postgresql.org/docs/current/sql-syntax-lexical.html
- Dialects, SQLite: https://www.sqlite.org/lang_comment.html, https://www.sqlite.org/lang_expr.html

## reference/anti-patterns.md

### Claims

- A value concatenated into `EXECUTE`, dollar quoting: https://www.postgresql.org/docs/current/plpgsql-statements.html
- `format('%s')`, `%I`, `%L`: https://www.postgresql.org/docs/current/functions-string.html
- `NOT IN`, `BETWEEN`, upper-case names, rules and inheritance: https://wiki.postgresql.org/wiki/Don't_Do_This
- `= NULL`: https://www.postgresql.org/docs/current/functions-comparison.html
- `CREATE INDEX` without `CONCURRENTLY`: https://www.postgresql.org/docs/current/sql-createindex.html
- A constraint added in one step, a volatile default: https://www.postgresql.org/docs/current/sql-altertable.html
- `SELECT *` in a view: https://www.postgresql.org/docs/current/sql-createview.html
- A large `OFFSET`: https://www.postgresql.org/docs/current/queries-limit.html
