# Anti-patterns

Severity levels: the report-format skill.

## A plain-text log format in production

`warning`. The OWASP cheat sheet says not to use unstructured text formats, which CR/LF can forge, and OpenTelemetry says unstructured logs are hard to parse and analyze at scale. Use a structured format such as JSON.

## An error log with no interaction identifier

`warning`. Each event records when, where, who, and what, and the interaction identifier links every event of one user interaction. Without it the error can't be traced to its request.

## Debug logging, or a debug log file, shipped to production

`warning`. CWE-532: remove debug log files before deploying, and adjust the configuration when software moves from debug to production.

## Log files under a web-served directory

`warning`. The OWASP cheat sheet says logs should not be exposed in web-accessible locations, and where they are, to restrict access and serve them as plain text, not HTML.
