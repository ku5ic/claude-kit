---
name: sql-patterns
description: SQL patterns for PostgreSQL types, NULL semantics, upserts, indexes, migration locks, and dynamic SQL. Load before any edit to a .sql file, however small, and for SQL questions.
---

# SQL patterns

Default assumption: PostgreSQL 19, the current major. 15 through 18 are still supported.

- A feature applies only when the project's database version has it. The tables give the version each one landed in.
- MySQL and SQLite differences are called out where they change the rule. Code that builds SQL in an application language also follows that language's pattern skill.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                     | Read                                                     |
| ---------------------------------------------------------- | -------------------------------------------------------- |
| Choosing a column type, a key, a constraint, or an index   | [reference/schema.md](reference/schema.md)               |
| Writing a migration that alters a table or builds an index | [reference/migrations.md](reference/migrations.md)       |
| Writing a query, an upsert, a CTE, or a window function    | [reference/queries.md](reference/queries.md)             |
| Writing, changing, or reviewing SQL                        | [reference/anti-patterns.md](reference/anti-patterns.md) |
