# Anti-patterns

Severity levels: the report-format skill.

## A user ID, email, or other unbounded value as a label

`failure`. Every unique combination of label values is a new time series, with its own RAM, CPU, disk, and network cost. Prometheus says never to use labels for high-cardinality dimensions such as user IDs, email addresses, or other unbounded sets. An OpenTelemetry SDK caps each metric at 2000 attribute sets by default and folds the rest into one `otel.metric.overflow=true` series.

## A counter for a value that can decrease

`failure`. A counter only increases, or resets to zero on restart. Use a gauge, or in OpenTelemetry an UpDownCounter, for queue depth, active sessions, or running processes.

## A metric name in `_milliseconds` or `_megabytes`

`warning`. Prometheus names use the base units, seconds and bytes. OpenTelemetry records durations in `s` and sizes in `By`, not prefixed units.

Enforced by: `promtool` `check metrics`, on by default.

## Averaging a summary's quantiles across instances

`warning`. Precomputed quantiles can't be aggregated; averaging them gives statistically nonsensical values. Use a histogram when the quantile spans instances.

## Histogram buckets left at a library default

`info`. Pick buckets for the expected range of values and the queries. The OpenTelemetry SDK's default boundaries run from 0 to 10000, so a duration in seconds under 5 lands in the first bucket.

## A labelled series that appears only after its first event

`warning`. A series that's absent until something happens defeats the simple operations on it. Export 0 in advance for each label value known to exist.

## A liveness probe that fails when a dependency is down

`warning`. Liveness passes while the app itself is healthy; only readiness also checks the back-ends the pod needs. A liveness failure restarts the container, which under load cascades to the remaining pods.

## A container with no `readinessProbe`

`warning`. With no readiness probe the kubelet counts the container ready, so traffic arrives before it can serve.

Enforced by: `kube-score` `pod-probes`, on by default; `kube-linter` `no-readiness-probe`, off by default.

## A short-lived batch job that exposes metrics only for scraping

`warning`. The job can exit before a scrape. Push the outcome of a service-level batch job, such as its last success time, to a Pushgateway, the one use Prometheus recommends it for.

## An observable callback that reports the same attributes twice

`warning`. Without a duplicate check, Views may be calculated incorrectly. Report each attribute set once per callback.
