# Practices

From the Prometheus docs, the OpenTelemetry specification and semantic conventions, and the Kubernetes probe docs.

## `Counter`, `UpDownCounter`, `Gauge`, or `Histogram`

`info`. A counter for values that only increase, such as requests, errors, and bytes. An UpDownCounter for an additive value that goes up and down. A gauge for a non-additive current value, such as a room's noise level. A histogram for something timed or sized whose distribution matters.

## `myapp_http_request_duration_seconds` in a Prometheus client

`info`. A single-word application prefix, then what's measured, then the base unit in plural. A counter ends in `_total` after the unit.

## `http.server.request.duration` in OpenTelemetry

`info`. Dot-delimited namespaces, snake_case inside each component, and no unit in the name, since the unit goes in the instrument, in UCUM (`s`, `By`, `{request}`). Counters don't append `_total`. The Prometheus exporter adds the unit suffix and `_total`, and turns dots into underscores.

## `myapp_jobs_total` with no labels

`info`. Keep a metric's cardinality below 10, start with no labels, and add them over time.

## `queue_depth{queue="email"}`, not `email_queue_depth`

`info`. As a rule of thumb, no part of a metric name is generated at run time; use a label instead.

## `last_success_timestamp_seconds`

`info`. Export the Unix timestamp at which an event happened, not the time since it happened, so no update logic can get stuck.

## `scrape_native_histograms: true` and a native histogram

`info`. The histograms page prefers native histograms over classic histograms and summaries.

## `/health/live` and `/health/ready`

`info`. Liveness passes when the app itself is healthy; readiness also checks each back-end the pod can't serve without. The kubelet counts 200 to 399 as success and reads at most 10KiB of the body, so keep the response minimal. One low-cost endpoint can serve both when readiness checks no dependency, with a higher `failureThreshold` for liveness.

## `startupProbe` for a slow start

`info`. When a container usually starts in more than `initialDelaySeconds + failureThreshold × periodSeconds`, add a startup probe on the liveness endpoint. Liveness and readiness wait until it succeeds.
