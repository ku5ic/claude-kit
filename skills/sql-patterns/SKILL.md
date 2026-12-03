---
name: sql-patterns
description: SQL on PostgreSQL, MySQL, and SQLite, with NULLs, injection, upserts, migration locks, and dumps. Load before any edit to a .sql file or a dump job, however small, and for SQL questions.
---

# SQL patterns

Default assumption: PostgreSQL 19, per the PostgreSQL versioning policy; MySQL 8.4 LTS and 9.7 LTS, per the MySQL release notes; SQLite 3.54, per the SQLite release log. PostgreSQL 15 to 18 are still supported, and MySQL 8.0 reached end of life in April 2026.

An entry with no engine name holds on all three engines. An entry or row named for an engine applies to that engine only, at or above its version. Code that builds SQL in an application language also follows that language's pattern skill.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                    | Read                                                     |
| ------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing SQL, or raising the engine version                                | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing SQL, a dump, or a PostgreSQL restore      | [reference/anti-patterns.md](reference/anti-patterns.md) |
| Choosing a type, key, index, upsert, isolation level, or dump method      | [reference/practices.md](reference/practices.md)         |
| Writing a migration that alters a table or builds an index                | [reference/migrations.md](reference/migrations.md)       |
| Running or configuring SQLFluff, Squawk, or the MySQL Shell upgrade check | [reference/tooling.md](reference/tooling.md)             |
