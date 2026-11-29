# Endpoints

## Exposing

- A background worker or CLI with no HTTP server: call `start_http_server(8000)`.
- ASGI: mount `make_asgi_app()` at `/metrics`.
- WSGI: mount `make_wsgi_app()` at `/metrics`.
- Before upgrading prometheus-client across minor versions, read its GitHub release notes.

## Health endpoints

| Endpoint        | Returns 200 when                                                                    | Used by                    |
| --------------- | ----------------------------------------------------------------------------------- | -------------------------- |
| `/health/live`  | Process is running                                                                  | Kubernetes liveness probe  |
| `/health/ready` | Every dependency the instance can't serve without (for example the DB) is reachable | Kubernetes readiness probe |

- A required dependency is down: return 503, not 500.
- Readiness: fail only when the instance can't serve traffic.
