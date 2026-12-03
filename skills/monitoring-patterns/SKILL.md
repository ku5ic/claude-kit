---
name: monitoring-patterns
description: Metrics and health checks for any language: instruments, Prometheus and OpenTelemetry naming, cardinality, histograms, probes. Load before any edit to metrics or probe code, however small.
---

# Monitoring patterns

Default assumption: Prometheus 3.16 and OpenTelemetry semantic conventions 1.45, per the Prometheus download page and the semantic-conventions releases.

A Prometheus row applies when the Prometheus that scrapes the service is at least the row's version, and a semantic-conventions row when the conventions version the service's OpenTelemetry instrumentation emits is. The Python metrics client, prometheus-client, is in python-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                             | Read                                                     |
| ---------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Querying or naming a semantic-conventions metric, or raising Prometheus or semconv | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing metrics, health-check, or probe code               | [reference/anti-patterns.md](reference/anti-patterns.md) |
| Adding or naming a metric, choosing an instrument, or adding a health endpoint     | [reference/practices.md](reference/practices.md)         |
| Linting a metrics endpoint, a probe config, or OpenTelemetry output                | [reference/tooling.md](reference/tooling.md)             |
