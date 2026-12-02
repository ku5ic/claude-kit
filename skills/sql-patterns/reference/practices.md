# Practices

## Timestamps

`info`. Kit choice. Store and compare times in UTC, not a session or server zone. PostgreSQL's `timestamptz` stores UTC and shows the session zone. MySQL converts `TIMESTAMP` from the session zone to UTC and leaves `DATETIME` as written. SQLite has no date type, and its date functions work in UTC.
