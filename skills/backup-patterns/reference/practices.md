# Practices

## 3-2-1

`info`. Keep three copies on two kinds of storage, one of them offsite. A copy on the same host as the data doesn't count as offsite.

## Retention

`info`. Keep backups for a fixed time, not a fixed count, so a run of bad backups in quick succession can't push out every good one. NCSC asks for at least a month.

## Restore test

`info`. On a schedule, restore to a separate location, such as a staging server, never over the live data. Check the contents (row counts, the application starting, spot checks), and record how long the restore took, so the recovery time is known before an incident.

## A missed run catches up

`info`. A job that runs only while the machine is up skips the runs it was down for. With systemd, `Persistent=true` on an `OnCalendar=` timer runs a missed job when the timer starts again.

## restic: the password from a file or a command

`info`. Pass it with `--password-file` or `--password-command` (`RESTIC_PASSWORD_COMMAND`), never inline. The password command doesn't put the password in the environment. Keep a copy of the password out of band, since without it the repository can't be read.

## restic: `check` after each backup

`info`. Plain `restic check` doesn't read the pack files, so it can't find a changed or damaged pack. Run `check --read-data-subset` after each backup, and `check --read-data` now and then, since it downloads every pack.

## restic: `self-update`

`info`. Kit choice. Check each flag against the installed version, since `reference/upgrades.md` shows flags and exit codes changing between releases. `restic self-update` updates an official binary in place.
