# Anti-patterns

Severity rubric: `skills/report-format`.

- A backup stored only on the same server as the data: `failure`. Keep an offsite copy, per 3-2-1.
- A backup never tested with a restore: `failure`. Restore-test it on a schedule.
- Plain SQL format (`-F p`) for a large database: `warning`. Use `-F c` or `-F d`.
- A pg_dump password in a shell script, as in `PGPASSWORD=secret pg_dump ...`: `warning`. Use `~/.pgpass` or a `PGSERVICE` entry in `pg_service.conf`.
- A restic password in the crontab or alongside the repo: `warning`. Keep it in a password or secret manager; in cron, source it from a protected env file, never inline.
- No retention policy on backups: `info`. Define and automate `forget`/`prune` retention from day one.
