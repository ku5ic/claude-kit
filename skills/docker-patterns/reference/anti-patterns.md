# Anti-patterns

Severity rubric: `skills/report-format`. Compose-only traps are in `compose.md`.

Contents: secrets and users (`ENV`/`ARG` secrets, no `USER`, `sudo`), instructions (shell form, repeated `CMD`, `apt-get update`, `COPY . .`, floating tags, `pipefail`, `WORKDIR`, `ADD`, `COPY --from=0`, deprecated forms, `.dockerignore`), and runtime (`--privileged` and the socket, the default bridge, ufw, tmpfs, restart policies).

## A secret in `ENV` or `ARG`

`failure`. Both persist: `ENV` in the image even after a later unset, and `ARG` in `docker history` and max-mode provenance. Use a build secret mount for a build-time secret, and a runtime secret for one the container needs.

```dockerfile
ARG NPM_TOKEN                                            # wrong
RUN --mount=type=secret,id=npm_token,env=NPM_TOKEN npm ci  # right
```

Enforced by: build check `SecretsUsedInArgOrEnv`, on by default; hadolint `DL3064`, on by default; Trivy `DS-0031`, on by default.

## A Dockerfile with no `USER`, so the process runs as root

`failure`. Add a non-root user and switch to it with `USER`.

Enforced by: Trivy `DS-0002`, on by default.

## `sudo` in a `RUN`

`warning`. Its TTY and signal handling is unpredictable. Run the step before `USER`, or use `gosu`.

Enforced by: hadolint `DL3004`, on by default; Trivy `DS-0010`, on by default.

## `CMD` or `ENTRYPOINT` in shell form

`warning`. Shell form runs under `/bin/sh -c`, so the process isn't PID 1 and doesn't get `SIGTERM`, and a shell-form `ENTRYPOINT` ignores `CMD` and `docker run` arguments. Use exec form.

```dockerfile
CMD python app.py             # wrong
CMD ["python", "app.py"]      # right
```

Enforced by: build check `JSONArgsRecommended`, on by default; hadolint `DL3025`, on by default.

## More than one `CMD`, `ENTRYPOINT`, or `HEALTHCHECK` in a stage

`info`. Only the last takes effect. Setting `ENTRYPOINT` also resets a `CMD` inherited from the base image.

Enforced by: build check `MultipleInstructionsDisallowed`, on by default; hadolint `DL4003` and `DL4004`, on by default.

## `apt-get update` alone in a `RUN`

`warning`. It causes caching issues, and later `apt-get install` steps fail. Put `update` and `install` in the same `RUN`.

Enforced by: Trivy `DS-0017`, on by default.

## `COPY . .` before the dependency install

`warning`. Any source change invalidates the install layer and every layer after it. Copy the manifest, install, then `COPY . .`.

## A floating tag in `FROM`, such as `latest`, `3.12`, or `alpine:3`

`warning`. Tags are mutable, so two builds can get different images. Pin a full version, or a digest for full immutability; a digest opts out of automated security fixes, so pair it with Docker Scout's outdated base image policy or Dependabot. The rules below report only `latest` and a missing tag; none flags `3.12` or `alpine:3`.

Enforced by: hadolint `DL3006` and `DL3007`, on by default; Trivy `DS-0001`, on by default.

## A `RUN` with a pipe and no `pipefail`

`warning`. The `RUN` takes the exit code of the last command only, so a failure earlier in the pipe passes. Prefix it with `set -o pipefail &&`, or use the exec form of `RUN` to pick a shell that supports it, since dash on Debian-based images doesn't.

Enforced by: hadolint `DL4006`, on by default.

## `RUN cd` or a relative `WORKDIR`

`warning`. A relative `WORKDIR` resolves against whatever the base image left, and `cd` doesn't carry to the next instruction. Use an absolute `WORKDIR`.

Enforced by: build check `WorkdirRelativePath`, on by default; hadolint `DL3000` and `DL3003`, on by default; Trivy `DS-0009` and `DS-0013`, on by default.

## `ADD` for a local file

`info`. `ADD` unpacks local tar archives and fetches URLs. Use `COPY` for local files, and `ADD --checksum=sha256:<digest>` only to fetch a remote artifact.

Enforced by: hadolint `DL3020`, on by default; Trivy `DS-0005`, on by default.

## `COPY --from=0`

`info`. A numeric stage index breaks when stages are reordered. Name the stage with `AS` and copy from the name.

## `MAINTAINER`, or `ENV key value`

`info`. Both forms are deprecated. Use a `LABEL` for the author, and `ENV key=value`.

Enforced by: build checks `MaintainerDeprecated` and `LegacyKeyValueFormat`, on by default.

## No `.dockerignore`

`warning`. The whole context goes to the builder, and `COPY . .` copies `.git`, `.env`, and keys into the image. Add one.

## `--privileged`, or the Docker socket mounted into a container

`failure`. A privileged container isn't sandboxed and can get a root shell on the host, and `/var/run/docker.sock` gives the container full control of the daemon. Grant the needed capabilities with `--cap-add` instead.

## The default bridge network in production

`warning`. Containers on it reach each other only by IP address. Use a user-defined network, which resolves names and isolates better.

## A published port expected to sit behind ufw

`failure`. Docker diverts a container's traffic before ufw's rules see it, so ufw doesn't apply. Bind to `127.0.0.1` or publish nothing.

## A tmpfs mount for data that must never reach disk

`warning`. tmpfs data can be written to swap. With no size set, it can also grow to half the host's RAM.

## `--restart always` on a container you stop by hand

`info`. It comes back when the daemon restarts; `unless-stopped` doesn't. `on-failure` doesn't restart on a daemon restart at all.
