---
name: backup-patterns
description: Backup patterns for the 3-2-1 rule, rsync, pg_dump, restic, retention, and restore tests. Load before any edit to a backup script or job, however small, and for backup questions.
---

# Backup Patterns

Review checklist and the choices that are expensive to get wrong. Flag tables for `pg_dump`, `rsync`, and `restic` are in their man pages.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                         | Read                                                           |
| -------------------------------------------------------------- | -------------------------------------------------------------- |
| Choosing where copies go, a dump format, or a retention policy | [reference/copies-and-dumps.md](reference/copies-and-dumps.md) |
| Writing or scheduling a restore test                           | [reference/restore-testing.md](reference/restore-testing.md)   |
| Writing, changing, or reviewing a backup script or job         | [reference/anti-patterns.md](reference/anti-patterns.md)       |
