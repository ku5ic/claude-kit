# docker-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Engine release notes: https://docs.docker.com/engine/release-notes/29/, deprecations: https://docs.docker.com/engine/deprecated/
- BuildKit and Dockerfile frontend releases: https://github.com/moby/buildkit/releases
- Compose releases: https://github.com/docker/compose/releases
- Build best practices: https://docs.docker.com/build/building/best-practices/
- Dockerfile reference: https://docs.docker.com/reference/dockerfile/
- Compose file reference: https://docs.docker.com/reference/compose-file/

### Version notes

Checked: 2026-12-20 against https://docs.docker.com/engine/release-notes/29/, https://github.com/moby/buildkit/releases, and https://github.com/docker/compose/releases

- Engine 29.10.2 (2026-12-10), no 30.x yet. BuildKit 0.35.2 (2026-12-10). Dockerfile 1.29.0 (2026-11-11). Compose 5.8.1 (2026-11-27); Compose v2 and v5 are supported. Buildx 0.39.1 (2026-11-19).
- 2026-12-02: rewritten to the pattern skill standard. The topic files went into the standard files, with Compose-only entries in `compose.md`. Cut: the base image size table (sizes unsourced, `distroless/python3` renamed), the stage-name table and the `test`-stage rule, the Node and Python build shapes, the host-driver "not recommended for production" row, `unless-stopped` over `always`, never bind-mounting a database directory, and `docker volume rm` on a volume in use.

### Claims

- Engine 29.10.2 and its BuildKit fixes: https://docs.docker.com/engine/release-notes/29/
- Dockerfile 1.29.0: https://github.com/moby/buildkit/releases/tag/dockerfile/1.29.0
- Compose 5.8.1: https://github.com/docker/compose/releases/tag/v5.8.1

## reference/upgrades.md

### Claims

- Dockerfile 1.29 unknown flags: https://github.com/moby/buildkit/releases/tag/dockerfile/1.29.0
- Links on the default bridge, the 29.6 warning, the 30.0 removal, and the env vars disabled in 29.0: https://docs.docker.com/engine/network/links/, https://docs.docker.com/engine/deprecated/
- Compose v5, v2 and v5 supported, v1 unmaintained: https://docs.docker.com/compose/intro/history/, https://github.com/docker/compose/releases/tag/v5.0.0
- Build checks in Dockerfile 1.8 and Buildx 0.15, `--check`, `check=error=true`: https://docs.docker.com/build/checks/
- Engine 29.10, With `insecure-registries` set: https://docs.docker.com/engine/release-notes/29/

## reference/anti-patterns.md

### Claims

- Secrets in `ENV` and `ARG`, secret mounts: https://docs.docker.com/reference/build-checks/secrets-used-in-arg-or-env/, https://docs.docker.com/reference/dockerfile/, https://docs.docker.com/build/building/best-practices/, https://docs.docker.com/build/building/secrets/
- No `USER`, `sudo`, `apt-get update` alone, pipes and `pipefail`, `WORKDIR`, `ADD` vs `COPY`, `.dockerignore`, mutable tags and digests: https://docs.docker.com/build/building/best-practices/
- Shell form, multiple `CMD`, `ENTRYPOINT` resetting `CMD`, `ADD` unpacking: https://docs.docker.com/reference/dockerfile/
- `COPY . .` and the cache: https://docs.docker.com/build/cache/
- Numeric `COPY --from`: https://docs.docker.com/build/building/multi-stage/
- `MAINTAINER` and `ENV key value`: https://docs.docker.com/reference/build-checks/
- `--privileged`, the Docker socket, `--cap-add`: https://docs.docker.com/reference/cli/docker/container/run/
- Default bridge: https://docs.docker.com/engine/network/drivers/bridge/
- ufw: https://docs.docker.com/engine/network/packet-filtering-firewalls/
- tmpfs and swap, the 50% default: https://docs.docker.com/engine/storage/tmpfs/
- Restart policies and daemon restarts: https://docs.docker.com/engine/containers/start-containers-automatically/
- Rules: build checks https://docs.docker.com/reference/build-checks/; hadolint https://github.com/hadolint/hadolint; Trivy https://avd.aquasec.com/misconfig/dockerfile/general/

## reference/practices.md

### Claims

- Official and Verified Publisher images, minimal bases, unneeded packages, ordering, `apt-get` cleanup, UID and GID, `--no-log-init`, `exec "$@"`: https://docs.docker.com/build/building/best-practices/
- Distroless names and `:debug`: https://github.com/GoogleContainerTools/distroless
- `scratch`: https://docs.docker.com/build/building/base-images/
- Alpine on musl: https://github.com/docker-library/docs/blob/master/alpine/content.md
- Stages and the build-only-what-the-target-needs rule: https://docs.docker.com/build/building/multi-stage/; parallel stages: https://docs.docker.com/build/buildkit/
- `ENTRYPOINT` and `CMD`: https://docs.docker.com/reference/dockerfile/
- `.dockerignore` location and matching: https://docs.docker.com/build/concepts/context/
- Kit choice, the `.dockerignore` list: commit 909e23e9
- hadolint `DL3015` and `DL3009`, Trivy `DS-0029`: https://github.com/hadolint/hadolint, https://avd.aquasec.com/misconfig/dockerfile/general/

## reference/compose.md

### Claims

- Ports on all interfaces, quoting, `depends_on` short form, `service_healthy`, healthcheck forms and `start_period`, `network_mode: host` and `ports:`: https://docs.docker.com/reference/compose-file/workload-spec/, https://docs.docker.com/compose/how-tos/startup-order/
- `service_healthy` with no healthcheck never starting the dependent: could not verify; no page states it, and no Docker install was available to test it
- Container port between services, `network_mode: host` exposure, networks and `internal: true`: https://docs.docker.com/compose/how-tos/networking/
- `$$` in a healthcheck: https://docs.docker.com/reference/compose-file/interpolation/
- Secrets, grants, `_FILE` variables, Linux only: https://docs.docker.com/compose/how-tos/use-secrets/, https://docs.docker.com/reference/compose-file/container-spec/; `POSTGRES_PASSWORD_FILE`: https://github.com/docker-library/docs/blob/master/postgres/content.md
- Booleans in `environment:`, aliases, relative bind paths, created host directories, `read_only`, `tmpfs`: https://docs.docker.com/reference/compose-file/container-spec/
- `down -v`: https://docs.docker.com/reference/cli/docker/compose/down/
- `version:` obsolete: https://docs.docker.com/reference/compose-file/version-and-name/
- `build.target` and `build.args`: https://docs.docker.com/reference/compose-file/build/
- Profiles: https://docs.docker.com/compose/how-tos/profiles/
- Named volumes and `driver_opts`: https://docs.docker.com/reference/compose-file/volumes/; bind mount write access and `ro`: https://docs.docker.com/engine/storage/bind-mounts/
- dclint rules: https://github.com/zavoloklom/docker-compose-linter/blob/main/docs/rules.md

## reference/tooling.md

### Claims

- Build checks: https://docs.docker.com/build/checks/, https://docs.docker.com/reference/build-checks/
- hadolint 2.17.0 (2026-12-18): https://github.com/hadolint/hadolint/releases/tag/v2.17.0, https://github.com/hadolint/hadolint
- `docker compose config`: https://docs.docker.com/reference/cli/docker/compose/config/
- dclint 3.1.0 (2025-07-24): https://github.com/zavoloklom/docker-compose-linter
- Trivy 0.77.0 (2026-12-01), Dockerfile only: https://trivy.dev/docs/latest/coverage/iac/docker/
- Docker Scout 1.30.0 (2026-11-20): https://github.com/docker/scout-cli/releases/tag/v1.30.0, https://docs.docker.com/reference/cli/docker/scout/cves/
