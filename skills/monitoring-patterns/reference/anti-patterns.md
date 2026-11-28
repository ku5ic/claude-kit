# Anti-patterns

Severity rubric: `skills/report-format`.

- A label value with unbounded cardinality, such as a user ID, request ID, or email address: `failure`. Keep label values bounded and low-cardinality.
- A Counter for a value that can decrease, such as queue depth or active sessions: `failure`. Use a Gauge.
- A metric name in `_milliseconds`: `warning`. Convert to seconds and use `_seconds`.
- A metric with no namespace prefix: `warning`. Set `namespace="yourapp"`.
- One health endpoint for both liveness and readiness: `warning`. Keep them separate.
- The default Histogram buckets (.005 to 10, tuned for HTTP latency) taken without review: `info`. Define buckets that match the operation's real distribution.
