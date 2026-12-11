# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| SQLFluff 4.5 | `rules = all`, every rule, not only `core`. Correctness rules among them: `CV05` (`= NULL`), `AM09` (`LIMIT` without `ORDER BY`), `AM04` (`*`), `RF01`, `ST03`, `AL04`. The dialect is unset until configured | `PG01` and `PG02` with `force_enable = True`, for PostgreSQL | `sqlfluff lint <path>`, with `dialect = postgres`, `mysql`, or `sqlite` under `[sqlfluff]` in `.sqlfluff` |
| Squawk 2.74 | PostgreSQL migrations only. Every rule but the opt-in ones, including `require-concurrent-index-creation`, `constraint-missing-not-valid`, `adding-field-with-default`, `changing-column-type`, `prefer-timestamptz`, `ban-char-field`, `prefer-identity`, and `require-lock-timeout` | None | `squawk 'migrations/*.sql'`, configured in `.squawk.toml`; `pg_version` sets the server version |
| MySQL Shell upgrade checker | Checks a 5.7 or 8.x server for what a target version rejects: deprecated syntax in routines and triggers, obsolete `sql_mode` flags, zero dates, old temporal types | None | `mysqlsh -- util checkForServerUpgrade user@host:3306 --target-version=8.4.0` |
