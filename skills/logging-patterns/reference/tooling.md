# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| CodeQL | The `<lang>-code-scanning.qls` suite: `py/clear-text-logging-sensitive-data`, `js/clear-text-logging`, `go/clear-text-logging`, `rb/clear-text-logging-sensitive-data`, `cs/log-forging` | The `<lang>-security-extended.qls` suite, which adds `py/log-injection`, `js/log-injection`, `java/log-injection`, `go/log-injection`, `rb/log-injection`, and `java/sensitive-log` | `codeql database analyze`, or code scanning's `security-extended` setting |
