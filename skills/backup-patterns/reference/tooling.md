# Tooling

No linter checks a backup's design. These catch some of the Traps in `reference/anti-patterns.md` in the script or unit that runs the job.

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ShellCheck 0.11 | Every non-optional check: SC2164 (`cd` without `\|\| exit`) and SC2115 (`rm -rf "$var/"` with an empty variable) among them. No check reports a missing `set -o pipefail` or a password on a command line | None | `shellcheck <script>`, configured in `.shellcheckrc` |
| `systemd-analyze verify` | Unknown sections and directives, missing dependencies, and commands in `ExecStart=` that are missing or not executable. Exits 0 even with warnings | `--recursive-errors=yes`, so a warning fails the run | `systemd-analyze verify <unit>.service <unit>.timer` |
| gitleaks 8.30 | `generic-api-key` flags `PGPASSWORD=` or `RESTIC_PASSWORD=` only for a value of 10 or more high-entropy characters; nothing flags `MYSQL_PWD=`. A `$VAR` value is allowed. Catching the rest needs a custom rule | None | `gitleaks dir <path>`; it reads files, not the installed crontab |
| trufflehog 3.100 | No default detector matches `PGPASSWORD=`, `RESTIC_PASSWORD=`, or `MYSQL_PWD=`; the `postgres` detector matches only a `postgres://` URI with a password. Catching the rest needs a custom detector, an alpha feature | None | `trufflehog filesystem <path>` |
