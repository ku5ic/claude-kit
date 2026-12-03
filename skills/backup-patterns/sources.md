# backup-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- CISA, Back up business data: https://www.cisa.gov/audiences/small-and-medium-businesses/secure-your-business/back-up-business-data
- CISA #StopRansomware Guide: https://www.cisa.gov/stopransomware/ransomware-guide
- NCSC 10 Steps, data security: https://www.ncsc.gov.uk/collection/10-steps/data-security
- NCSC, Principles for ransomware-resistant cloud backups: https://www.ncsc.gov.uk/guidance/principles-for-ransomware-resistant-cloud-backups
- restic docs and changelog: https://restic.readthedocs.io/en/stable/, https://github.com/restic/restic/blob/master/CHANGELOG.md
- rsync man page and NEWS: https://download.samba.org/pub/rsync/rsync.1, https://download.samba.org/pub/rsync/NEWS

### Version notes

Checked: 2026-12-02 against https://github.com/restic/restic/releases and https://download.samba.org/pub/rsync/NEWS

- restic 0.20.0 (2026-11-19) and rsync 3.5.2 (2026-11-04) are current. rsync 3.2.8 (2026-11-15) starts the 3.2 LTS line.
- 2026-12-02: rewritten to the pattern skill standard and made tool agnostic. `copies-and-dumps.md` and `restore-testing.md` went into the four standard files. The PostgreSQL dump entries moved to sql-patterns, and the restic and rsync entries stayed, each named for its tool. The legacy pipe block became the restic 0.17.0 row in `upgrades.md`. The NIST SP 800-34 and SP 800-209 PDFs couldn't be read, so no entry cites them.
- restic 0.19.1 (2026-07-05): the docs warn `--stdin` "cannot detect if data read from stdin is complete"; the streaming example switched to `--stdin-from-command`.

## reference/anti-patterns.md

### Claims

- Only on the data's host, 3-2-1 offsite: https://www.cisa.gov/audiences/small-and-medium-businesses/secure-your-business/back-up-business-data ("1 copy stored off-site"), https://www.ncsc.gov.uk/collection/10-steps/data-security
- Never restored: https://www.ncsc.gov.uk/collection/10-steps/data-security ("Test your backups regularly"), https://www.cisa.gov/stopransomware/ransomware-guide
- A file copy of a running database: https://www.postgresql.org/docs/current/backup-file.html ("must be shut down in order to get a usable backup", "be sure to include the WAL files"), https://dev.mysql.com/doc/refman/8.4/en/backup-methods.html ("table file copying methods do not work if your database contains InnoDB tables"), https://www.sqlite.org/howtocorrupt.html ("no transactions in progress", journal and WAL "copied together with the database file itself")
- Credentials that can delete backups: https://www.ncsc.gov.uk/guidance/principles-for-ransomware-resistant-cloud-backups ("make destructive requests without compromising another separate system", "Blocking any deletion or alteration requests"), https://www.ncsc.gov.uk/collection/10-steps/data-security ("Restrict access to credentials and servers used for backups"), https://github.com/restic/rest-server (`--append-only`)
- No alert: https://www.ncsc.gov.uk/guidance/principles-for-ransomware-resistant-cloud-backups ("backups stopping"), https://www.postgresql.org/docs/current/continuous-archiving.html ("You are advised to monitor the archiving process"), https://www.freedesktop.org/software/systemd/man/latest/systemd.unit.html (`OnFailure=`)
- A password inline: https://www.postgresql.org/docs/current/libpq-envars.html (`PGPASSWORD` "not recommended for security reasons"), https://dev.mysql.com/doc/refman/8.4/en/mysqldump.html ("Specifying a password on the command line should be considered insecure", `--login-path`), https://restic.readthedocs.io/en/stable/faq.html ("might expose the credentials in the process list"), https://restic.readthedocs.io/en/stable/030_preparing_a_new_repo.html (`--password-file`, `--password-command`)
- Unencrypted offsite copy, key out of band: https://www.cisa.gov/stopransomware/ransomware-guide ("Maintain offline, encrypted backups"), https://www.ncsc.gov.uk/guidance/principles-for-ransomware-resistant-cloud-backups ("out-of-band key backup")
- A single rolling backup: https://www.ncsc.gov.uk/collection/10-steps/data-security ("rather than just have a single rolling backup"); severity `info` is a kit choice, kept from the earlier version
- restic pipe into `--stdin`: https://restic.readthedocs.io/en/stable/040_backup.html ("cannot detect if data read from stdin is complete", "A non-zero exit code from the command causes restic to cancel the backup", `set -o pipefail`)
- restic `forget --prune` dry run, lock, check after: https://restic.readthedocs.io/en/stable/060_forget.html
- rsync `--delete` dry run, `--max-delete`, trailing slash, relative `--link-dest`: https://download.samba.org/pub/rsync/rsync.1

## reference/practices.md

### Claims

- 3-2-1: https://www.cisa.gov/audiences/small-and-medium-businesses/secure-your-business/back-up-business-data
- Retention by time, at least a month: https://www.ncsc.gov.uk/guidance/principles-for-ransomware-resistant-cloud-backups ("rather than a fixed number of backups"), https://www.ncsc.gov.uk/collection/10-steps/data-security ("at least a month")
- Restore test, separate location, contents, duration: https://www.ncsc.gov.uk/guidance/principles-for-ransomware-resistant-cloud-backups, https://www.postgresql.org/docs/current/continuous-archiving.html ("Inspect the contents of the database", "consider how long you are prepared to spend recovering")
- `Persistent=`: https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html ("catch up on missed runs")
- restic password file or command: https://restic.readthedocs.io/en/stable/030_preparing_a_new_repo.html, https://restic.readthedocs.io/en/stable/faq.html (`RESTIC_PASSWORD_COMMAND`)
- restic `check`: https://restic.readthedocs.io/en/stable/045_working_with_repos.html
- restic `self-update`: https://restic.readthedocs.io/en/stable/020_installation.html ("Official binaries can be updated in place"); checking flags against the installed version is a kit choice, kept from the earlier version

## reference/upgrades.md

### Claims

- rsync 3.5.2, 3.5.0 CVEs and behavior change, 3.4.0 CVEs: https://download.samba.org/pub/rsync/NEWS
- rsync 3.2.8 LTS: https://github.com/RsyncProject/rsync/blob/v3.2.8/NEWS.md
- restic 0.16.4 to 0.20.0 rows: https://github.com/restic/restic/blob/master/CHANGELOG.md

## reference/tooling.md

### Claims

- ShellCheck 0.11.0, optional checks, SC2164, SC2115: https://github.com/koalaman/shellcheck/releases/tag/v0.11.0, https://github.com/koalaman/shellcheck/wiki/Optional, https://www.shellcheck.net/wiki/SC2164, https://www.shellcheck.net/wiki/SC2115
- `systemd-analyze verify`, `--recursive-errors`: https://www.freedesktop.org/software/systemd/man/latest/systemd-analyze.html
- gitleaks `generic-api-key`: https://github.com/gitleaks/gitleaks/blob/v8.30.1/cmd/generate/config/rules/generic.go
- trufflehog default detectors, custom detectors as an alpha feature: https://github.com/trufflesecurity/trufflehog/blob/v3.100.1/README.md, https://github.com/trufflesecurity/trufflehog/blob/v3.100.1/pkg/engine/defaults/defaults.go, https://github.com/trufflesecurity/trufflehog/blob/v3.100.1/pkg/detectors/postgres/postgres.go
