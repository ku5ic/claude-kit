# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Engine 29.10.2, BuildKit 0.35.2 | Fixes nine BuildKit vulnerabilities, among them writes outside its state directory and build cache poisoning through Git references | Update the daemon, and any separate BuildKit builder |
| Engine 29.10 | With `insecure-registries` set, loopback registries are no longer insecure by default, so pushes and pulls to a local HTTP registry can fail | List the local registry in `insecure-registries` |
| Dockerfile 1.29 | An unknown flag on `ARG` or `STOPSIGNAL` is an error; earlier frontends ignored it silently | Drop the flag |
| Engine 30.0 | Scheduled: `--link` on the default bridge network and the legacy link environment variables are removed | A user-defined network, reached by container or service name |
| Engine 29.6 | Creating a container with `--link` on the default bridge network warns | As for 30.0 |
| Engine 29.0 | Legacy link environment variables are no longer set by default; 28.4 deprecated them | A user-defined network; on 29.x, `DOCKER_KEEP_DEPRECATED_LEGACY_LINKS_ENV_VARS=1` on the daemon re-enables them for now |
| Compose 5.0 | Compose skipped 3.x and 4.x; Compose v2 and v5 are the supported CLIs, and v1 (`docker-compose`) is no longer maintained | `docker compose` |
| Dockerfile 1.8 | Build checks run on every build and report warnings; `docker build --check` exits non-zero on a violation. Needs Buildx 0.15 | `docker build --check` in CI, or `# check=error=true` in the Dockerfile |
