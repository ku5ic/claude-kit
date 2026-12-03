# Anti-patterns

Severity levels: the report-format skill.

## A password, access token, session ID, or connection string in a log call

`failure`. CWE-532. The OWASP cheat sheet lists authentication passwords, access tokens, session identifiers, database connection strings, encryption keys, payment card data, and sensitive personal data as values to remove, mask, hash, or encrypt before logging. Replace a session ID with a hash; never log the raw ID or bearer token.

Enforced by: CodeQL `py/clear-text-logging-sensitive-data`, `js/clear-text-logging`, `go/clear-text-logging`, and `rb/clear-text-logging-sensitive-data`, on by default; `java/sensitive-log`, off by default.

## A request value written into a log message unsanitized

`warning`. CWE-117. A CR or LF in the value forges a log entry. Sanitize event data from other trust zones, limit its length, and encode it for the log format; parameterized logging alone doesn't stop CR/LF injection.

Enforced by: CodeQL `cs/log-forging`, on by default; `py/log-injection`, `js/log-injection`, `java/log-injection`, `go/log-injection`, and `rb/log-injection`, off by default.

## A plain-text log format in production

`warning`. The OWASP cheat sheet says not to use unstructured text formats, which CR/LF can forge, and OpenTelemetry says unstructured logs are hard to parse and analyze at scale. Use a structured format such as JSON.

## An error log with no interaction identifier

`warning`. Each event records when, where, who, and what, and the interaction identifier links every event of one user interaction. Without it the error can't be traced to its request.

## Debug logging, or a debug log file, shipped to production

`warning`. CWE-532: remove debug log files before deploying, and adjust the configuration when software moves from debug to production.

## Log files under a web-served directory

`warning`. The OWASP cheat sheet says logs should not be exposed in web-accessible locations, and where they are, to restrict access and serve them as plain text, not HTML.
