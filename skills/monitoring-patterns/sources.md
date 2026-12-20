# monitoring-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Prometheus download: https://prometheus.io/download/
- Prometheus 3 migration: https://prometheus.io/docs/prometheus/latest/migration/
- Prometheus practices: https://prometheus.io/docs/practices/naming/, https://prometheus.io/docs/practices/instrumentation/, https://prometheus.io/docs/practices/histograms/
- OpenTelemetry metrics: https://opentelemetry.io/docs/specs/otel/metrics/
- Semantic conventions releases: https://github.com/open-telemetry/semantic-conventions/releases
- Kubernetes probes: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/

### Version notes

Checked: 2026-12-20 against https://prometheus.io/download/, https://github.com/open-telemetry/semantic-conventions/releases and https://prometheus.io/docs/introduction/release-cycle/

- Prometheus 3.17.0 (2026-12-10), LTS line 3.13 to 2027-07-31; semantic conventions 1.46.0 (2026-12-14).
- Rewritten for every language on 2026-12-02; the prometheus-client entries moved to python-patterns.
- semconv 1.39.0 (2026-01-12): RPC durations renamed and moved to seconds.

### Claims

- Default Prometheus 3.17 and semconv 1.46: https://prometheus.io/download/, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.46.0

## reference/upgrades.md

### Claims

- Prometheus 3.17 rows: https://github.com/prometheus/prometheus/releases/tag/v3.17.0
- semconv rows: https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.46.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.45.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.39.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.27.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.26.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.22.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.21.0
- Prometheus 3.0 rows: https://prometheus.io/docs/prometheus/latest/migration/
- semconv 1.45, `messaging.system` is `messaging.system.name`: https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.45.0

## reference/anti-patterns.md

### Claims

- Cardinality: https://prometheus.io/docs/practices/naming/, https://prometheus.io/docs/practices/instrumentation/, https://opentelemetry.io/docs/specs/otel/metrics/sdk/
- Counter that decreases: https://prometheus.io/docs/concepts/metric_types/, https://opentelemetry.io/docs/specs/otel/metrics/supplementary-guidelines/
- Base units: https://prometheus.io/docs/practices/naming/, https://opentelemetry.io/docs/specs/semconv/general/metrics/
- Summary quantiles, buckets: https://prometheus.io/docs/practices/histograms/; OpenTelemetry default boundaries: https://opentelemetry.io/docs/specs/otel/metrics/sdk/
- Missing series: https://prometheus.io/docs/practices/instrumentation/
- Liveness and readiness, missing readiness probe: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
- Batch jobs: https://prometheus.io/docs/practices/pushing/
- Duplicate observations: https://opentelemetry.io/docs/specs/otel/metrics/supplementary-guidelines/, https://opentelemetry.io/docs/specs/otel/metrics/api/
- Rules: https://raw.githubusercontent.com/prometheus/client_golang/main/prometheus/testutil/promlint/validations/units.go, https://raw.githubusercontent.com/zegl/kube-score/master/README_CHECKS.md, https://raw.githubusercontent.com/stackrox/kube-linter/main/docs/generated/checks.md

## reference/practices.md

### Claims

- Instrument choice: https://opentelemetry.io/docs/specs/otel/metrics/supplementary-guidelines/, https://opentelemetry.io/docs/specs/otel/metrics/api/
- Prometheus names: https://prometheus.io/docs/practices/naming/
- OpenTelemetry names and units: https://opentelemetry.io/docs/specs/semconv/general/naming/, https://opentelemetry.io/docs/specs/semconv/general/metrics/; export translation: https://opentelemetry.io/docs/specs/otel/compatibility/prometheus_and_openmetrics/
- Cardinality below 10, generated names, timestamps: https://prometheus.io/docs/practices/instrumentation/
- Native histograms: https://prometheus.io/docs/practices/histograms/
- Health endpoints, startup probes: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/, https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/

## reference/tooling.md

### Claims

- promtool: https://prometheus.io/docs/prometheus/latest/command-line/promtool/, https://raw.githubusercontent.com/prometheus/client_golang/main/prometheus/testutil/promlint/validation.go
- kube-score: https://raw.githubusercontent.com/zegl/kube-score/master/README_CHECKS.md, https://raw.githubusercontent.com/zegl/kube-score/master/README.md
- kube-linter: https://raw.githubusercontent.com/stackrox/kube-linter/main/docs/generated/checks.md, https://raw.githubusercontent.com/stackrox/kube-linter/main/README.md
- Weaver: https://raw.githubusercontent.com/open-telemetry/weaver/main/crates/weaver_live_check/README.md, https://github.com/open-telemetry/weaver/blob/main/crates/weaver_live_check/docs/finding.md
