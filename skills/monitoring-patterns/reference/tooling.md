# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| promtool | `check metrics` runs every promlint check: help text, base units, `_total` on counters only, reserved `le` and `quantile` labels, type in the name, `:` in names, camelCase, abbreviated units, duplicates | None | `curl -s localhost:8000/metrics \| promtool check metrics` |
| kube-score | `pod-probes` and every other check | None | `kube-score score <manifest>` |
| kube-linter | `liveness-port`, `readiness-port`, `startup-port`, and the other default checks | `no-readiness-probe` | `kube-linter lint <dir>` |
| OpenTelemetry Weaver | `registry live-check` reports `missing_metric`, `unit_mismatch`, `invalid_format`, and the other findings against the semantic-conventions registry | None | `weaver registry live-check`, with the app's OTLP exporter pointed at it |
