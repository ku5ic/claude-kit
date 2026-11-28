# Metrics

## Picking a metric type

| Type      | Use for                                                           | Goes down? |
| --------- | ----------------------------------------------------------------- | ---------- |
| Counter   | Requests, errors, bytes: totals that only increase                | No         |
| Gauge     | Queue depth, active connections, memory: current state            | Yes        |
| Histogram | Latency, payload size: distribution matters                       | No         |
| Summary   | Avoid; the Python client exposes only count and sum, no quantiles | No         |

- A distribution: use a Histogram, not a Summary.

## Naming

`namespace_subsystem_name_unit`, snake_case, base units only.

- A counter: end its name in `_total`, as in `myapp_errors_total`.
- Units: `_seconds` and `_bytes`, never `_milliseconds` or `_megabytes`.
- Name what's measured, not the measurement: `http_request_duration_seconds`, not `http_request_time`.
