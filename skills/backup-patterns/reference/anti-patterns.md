# Anti-patterns

Severity rubric: `skills/report-format`.

## A backup kept only on the host that holds the data

`failure`. One failure or one intruder takes the data and its backup together. Keep a copy offsite, per 3-2-1 in `reference/practices.md`.

## A backup never restored

`failure`. A backup that was never restored isn't known to work. Restore-test it on a schedule, per `reference/practices.md`.

## A file copy of a database that is running

`failure`. The copy can hold some old and some new content, and so be corrupt. Stop the server first, take a filesystem snapshot that includes the WAL or journal files, or use the engine's own dump or online-backup tool, which sql-patterns lists by engine. PostgreSQL needs the server shut down, InnoDB tables can't be copied as files, and SQLite is safe to copy only with no transaction in progress and its `-journal` or `-wal` file copied with it.

## A backup host whose credentials can delete or overwrite its backups

`warning`. An intruder on that host can wipe the backups along with the data. Give backups separate credentials, or a store that blocks deletion and changes once a backup is written, such as restic's rest-server in `--append-only` mode.

## A backup job with no alert when it fails or stops

`warning`. A job that stops quietly leaves a gap found only at restore time. Alert on a failed run and on a backup older than its schedule allows. With systemd, `OnFailure=` on the service starts a unit when the job fails.

## A password inline in a backup script, crontab, or command line

`warning`. A password on the command line or in an exported variable can show up in the process list to other users. Use the tool's password file or password command: `~/.pgpass` for PostgreSQL, an option file or `--login-path` for `mysqldump`, and `--password-file` or `--password-command` for restic.

```bash
RESTIC_PASSWORD=s3cret restic -r "$REPO" backup /srv/data                 # wrong
restic -r "$REPO" --password-file /etc/restic/pass backup /srv/data     # right
```

## An unencrypted offsite copy, or a key stored only with the backups

`warning`. CISA's guidance is offline, encrypted backups, and NCSC's is a key backup kept out of band. Encrypt the copy, and keep the key somewhere the backup store can't lose with it.

## A single rolling backup, or no retention policy

`info`. A corrupted or encrypted backup overwrites the only good one. Keep backups for a period of time, per Retention in `reference/practices.md`.

## restic: a pipe into `restic backup --stdin`

`warning`. restic can't tell a truncated stream from a complete one, and a pipe without `pipefail` hides the dump command's failure, so a partial dump is stored as a good snapshot. Use `--stdin-from-command`, which cancels the backup on a non-zero exit. Where a pipe can't be avoided, run it under `set -o pipefail` and check its exit code.

```bash
dump-db | restic -r "$REPO" backup --stdin --stdin-filename db.dump                    # wrong
restic -r "$REPO" backup --stdin-filename db.dump --stdin-from-command -- dump-db      # right
```

## restic: `forget --prune` run without `--dry-run` first

`warning`. A wrong policy deletes snapshots for good. Run it with `--dry-run`, read the list, then run it for real. The repository is locked during a prune, so backups can't finish while it runs, and `restic check` after a prune is advised.

## rsync: `--delete` on a first run without `--dry-run`

`warning`. `--delete` removes destination files missing from the source, so a wrong path empties the destination. Run it once with `-n`, and cap it with `--max-delete=NUM`.

## rsync: a source path with or without its trailing slash, by accident

`warning`. `src/` copies the contents of `src`; `src` copies the directory itself, one level deeper, so files land in a different place than the script meant.

## rsync: a relative `--link-dest` path

`info`. A relative `--link-dest` DIR is relative to the destination directory, not the working directory, so a path written relative to the working directory points somewhere else. Use an absolute path.
