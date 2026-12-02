# Compose files

Traps and practices for `compose.yaml` and its overrides. Severity rubric: `skills/report-format`.

## `condition: service_healthy` on a dependency with no healthcheck

`failure`. The dependency needs a `healthcheck`, in the Compose file or as the image's `HEALTHCHECK`. Without one, the condition is never met and the dependent service never starts.

## `depends_on` in its short form, expected to wait for readiness

`warning`. The short form waits only for the dependency's container to start. Use `condition: service_healthy` to wait until it's healthy.

## A healthcheck `test` that needs a shell, in `CMD` form

`warning`. `["CMD", ...]` runs the command directly, with no shell to expand variables or pipes. Use `["CMD-SHELL", "pg_isready -U $$POSTGRES_USER"]`, or a plain string, which means `CMD-SHELL`.

## A slow-starting service with no `start_period`

`info`. Failures during `start_period` don't count toward `retries`, so set it to cover the service's startup.

## A secret in `environment:` or `env_file`

`warning`. Environment variables risk unintended exposure. Define the secret under the top-level `secrets:`, grant it to the service with its own `secrets:` key, and read it from `/run/secrets/<name>`, through a `_FILE` variable where the image supports one, as in `POSTGRES_PASSWORD_FILE`. Secrets work on Linux containers only.

## A network alias shared by more than one service

`info`. Which container the alias resolves to isn't guaranteed. Give each service its own alias.

## `network_mode: host`

`warning`. The container can reach every host port and see all host traffic, and `ports:` must not be set with it. Use it only when genuinely required.

## `docker compose down -v` on a project with data

`warning`. `-v` removes the named volumes the file declares and anonymous volumes; only volumes marked `external` survive.

## A multi-stage build without `build.target`

`info`. Set `build.target` to the runtime stage, and pass build arguments under `build.args`.

## Services split across networks by need

`info`. A service reaches only services it shares a network with. With `frontend` on `public`, `api` on `public` and `backend`, and `db` on `backend`, `frontend` can't reach `db`. `internal: true` cuts a network off from the host's interfaces.

## Development-only services behind a profile

`info`. `profiles: [debug]` keeps a service out of `docker compose up` until `--profile debug`. Core services get no profile, and a profiled service's dependencies need the same profile or none.

## A named volume for data, a bind mount for code in development

`info`. A named volume, declared under the top-level `volumes:`, outlives the container. A bind mount has write access to the host path unless `:ro`, a relative one starts with `.` or `..`, and the short form creates a missing host directory. A named bind mount uses `driver: local` with `driver_opts` `type: none`, `o: bind`, and an absolute `device` path that already exists.

## `read_only: true` with `tmpfs:` for scratch paths

`info`. A read-only root filesystem, with `tmpfs:` for paths such as `/tmp` and a volume for each path that takes writes.
