# Schema

## Column types

| Use                                       | Instead of              | Why                                                                                                 |
| ----------------------------------------- | ----------------------- | --------------------------------------------------------------------------------------------------- |
| `GENERATED ALWAYS AS IDENTITY` (since 10) | `serial`                | `serial` is a default on a sequence, not a type. Identity is the SQL standard form                  |
| `timestamptz`                             | `timestamp`             | `timestamp` silently drops a zone in its input. `timestamptz` stores UTC and shows the session zone |
| `text`, with a `CHECK` for a real limit   | `varchar(n)`, `char(n)` | No speed difference between them, and `char(n)` pads and is usually the slowest                     |

- `GENERATED ALWAYS` accepts a value from an insert only with `OVERRIDING SYSTEM VALUE`. `BY DEFAULT` accepts one any time.
- The PostgreSQL wiki lists `money` under "Don't Do This".
- Neither identity nor `serial` adds a unique or primary key constraint. Declare the key.

## Names

- Unquoted names fold to lowercase. A quoted `"UserId"` is case-sensitive and has to be quoted on every use, so write names in lowercase.
- MySQL quotes identifiers with backticks, and reads `"..."` as an identifier only under `ANSI_QUOTES`. SQLite takes `"x"`, `[x]`, and backticks.
- SQLite reads a double-quoted name it can't resolve as a string. Its docs warn against relying on that.

## Indexes

- A partial index covers the rows its `WHERE` matches. Use one to skip a common value, or to make a subset unique: `CREATE UNIQUE INDEX ON runs (task_id) WHERE success`.
- An expression index, such as one on `lower(email)`, serves queries on that expression, and costs more on every insert and update.
- A unique index allows many NULLs by default. Since 15, `NULLS NOT DISTINCT` treats them as equal.
