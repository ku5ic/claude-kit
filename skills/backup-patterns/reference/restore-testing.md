# Restore testing

On a schedule:

1. Restore to a separate location, such as `/tmp/restore` or a staging server.
2. Verify integrity: row counts, application startup, spot checks.
3. Record the restore duration, so the RTO is known before an incident.
