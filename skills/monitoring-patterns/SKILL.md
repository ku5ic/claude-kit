---
name: monitoring-patterns
description: Prometheus patterns for prometheus-client metric types, naming, labels, and health checks. Load before any edit to Python metrics or health-check code, however small, and for monitoring questions.
---

# Monitoring Patterns

Review checklist for Prometheus instrumentation. Constructor signatures are in the prometheus-client docs.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                       | Read                                                     |
| ------------------------------------------------------------ | -------------------------------------------------------- |
| Adding, picking a type for, or naming a metric               | [reference/metrics.md](reference/metrics.md)             |
| Exposing `/metrics` or adding a health endpoint              | [reference/endpoints.md](reference/endpoints.md)         |
| Writing, changing, or reviewing metrics or health-check code | [reference/anti-patterns.md](reference/anti-patterns.md) |
