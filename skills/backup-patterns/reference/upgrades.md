# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| rsync 3.5.2 | Fixes CVE-2026-119741. 3.2.8 (2026-11-15), the first 3.2 LTS release, backports the fixes from 3.4.3, 3.5.0, and 3.5.2 | Run 3.5.2 or later, or 3.2.8 where protocol 31 has to stay |
| rsync 3.5.0 | Fixes 33 security issues in path handling and the daemon protocol, CVE-2026-53791 rated critical | Upgrade both ends; an rsync daemon is the exposed side |
| rsync 3.5.0 | A non-daemon receiver follows a symlinked destination directory only when root or the running user owns the symlink; one owned by another uid is refused. `--insecure-links` restores the old follow | Point the job at the real directory, or own the symlink; `--insecure-links` only as a last step |
| rsync 3.4.0 | Fixes six CVEs, CVE-2024-12084 to CVE-2024-12088 and CVE-2024-12747, including file leaks from a malicious server and writes outside the destination | Never run an older rsync against a host you don't control |
| restic 0.20.0 | Restore fixes two security issues: `--ownership-by-name` set a file's owner to uid 0 when a name didn't resolve, and a snapshot could write outside the target through a symlink and directory of the same name | Upgrade before restoring a snapshot from a repository others can write to |
| restic 0.19.0 | `prune --repack-small` is deprecated, since `prune` repacks small packs by default | Drop the flag |
| restic 0.19.0 | Paths named on the `backup` command line are no longer matched by excludes; their contents still are | Don't name a path you meant to exclude |
| restic 0.19.0 | `backup` exits 3 when a source path is missing, and `forget` exits 3 when it fails to remove snapshots | Treat exit 3 as a failed run in the job |
| restic 0.17.1 | Exit code 12 means a wrong password | Alert on it as a failure |
| restic 0.17.0 | `backup --stdin-from-command` runs the dump itself and cancels the backup on a non-zero exit | Replace a `dump \| restic backup --stdin` pipe with it |
| restic 0.17.0 | `forget` refuses a policy that would remove every snapshot in a group; `--unsafe-allow-remove-all`, with a host, path, or tag filter, allows it | Never add the flag to a scheduled job |
| restic 0.17.0 | A repository with an empty password needs `--insecure-no-password` | Set a password |
| restic 0.17.0 | Exit code 10 means the repository doesn't exist, and 11 that it's locked | Alert on both; 11 often means a prune is running |
| restic 0.16.4 | 0.16.3 could corrupt data at the maximum compression level; the default `auto` level wasn't affected | A repository written by 0.16.3 with `--compression max` gets `restic check --read-data` |
