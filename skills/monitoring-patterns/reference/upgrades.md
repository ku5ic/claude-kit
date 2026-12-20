# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Prometheus 3.17 | Rule evaluation strips the reserved `__type__` and `__unit__` labels from `ALERTS`, `ALERTS_FOR_STATE`, and an alert's labels, even when the rule sets them | Put the value in a label of your own |
| Prometheus 3.17 | `__meta_kubernetes_service_loadbalancer_ip` is deprecated, removed in 4.0, and filled only from `spec.loadBalancerIP` again | Relabel on `__meta_kubernetes_service_loadbalancer_ips` |
| semconv 1.46 | `k8s.volume.name` and `k8s.volume.type` become `k8s.pod.volume.name` and `k8s.pod.volume.type`, `k8s.hpa.scaletargetref.*` becomes `k8s.hpa.scale_target_ref.*`, `faas.coldstart` becomes `faas.invocation.cold_start`, and `faas.instance` becomes `faas.instance.id` | Query the new attribute names |
| semconv 1.45 | `messaging.system` is `messaging.system.name`, `rpc.response.status_code` is `rpc.status_code`, `system.device` is `system.device.name`, and `system.memory.state` keeps only `used` and `available` | Use the new names |
| semconv 1.45 | `db.client.connection.max` is renamed `db.client.connection.limit` | Query the new name |
| semconv 1.39 | `rpc.client.duration` and `rpc.server.duration` become `rpc.client.call.duration` and `rpc.server.call.duration`, in seconds instead of milliseconds | Query the new names, and rescale thresholds by 1000 |
| semconv 1.27 | `messaging.publish.duration` and `messaging.receive.duration` merge into `messaging.client.operation.duration` | Query the merged metric |
| semconv 1.26 | The `db.client.connections.*` metrics are renamed `db.client.connection.*`, and `db.client.connection.usage` becomes `db.client.connection.count` | Query the new names |
| Prometheus 3.0 | A scrape whose response has no `Content-Type`, or one it can't parse, fails instead of falling back to the text format | Serve `/metrics` through the client library's exporter, which sets it |
| Prometheus 3.0 | `le` and `quantile` label values are normalized at ingestion, so `le="1"` is stored as `le="1.0"` | Match the float form in rules, alerts, and dashboards |
| semconv 1.22 | `http.server.duration` and `http.client.duration` are renamed `http.server.request.duration` and `http.client.request.duration`; 1.21 moved them from milliseconds to seconds | Query the new names in seconds |
