# Practices

From Docker's build best practices and the Dockerfile reference.

## A minimal base image from a trusted publisher

`info`. Start from a Docker Official Image or a Verified Publisher image, the smallest that fits: distroless (`gcr.io/distroless/<runtime>-debian13`, with a `:debug` tag that adds a busybox shell), a slim variant, or `scratch` for a static binary. Alpine is built on musl libc. Leave debugging tools and editors out of the production image.

## A multi-stage build for a compiled or bundled app

`info`. Compilers, test tools, and dev dependencies stay in build stages, and the final stage holds only what runs. BuildKit builds independent stages in parallel and skips stages the target doesn't need, so keep a slow stage independent of the others.

## Instructions ordered from least to most often changed

`info`. A changed layer rebuilds every layer after it, so system packages come first, then dependencies, then application code.

## `apt-get install --no-install-recommends`, then `rm -rf /var/lib/apt/lists/*`

`info`. Both in the same `RUN` as `apt-get update`, so the package lists stay out of the layer. Official Debian and Ubuntu images already run `apt-get clean`.

Enforced by: hadolint `DL3015` and `DL3009`, on by default; Trivy `DS-0029`, on by default.

## A non-root user with an explicit UID and GID

`info`. An image assigns users a non-deterministic UID and GID otherwise. Create them with `groupadd --gid` and `useradd --uid --no-log-init`, since a large UID without `--no-log-init` can exhaust the disk, then switch with `USER`.

## `ENTRYPOINT` for the executable, `CMD` for its default arguments

`info`. A caller's arguments replace `CMD` and keep `ENTRYPOINT`. A wrapper script ends with `exec "$@"` so the application is PID 1 and gets signals.

## A `.dockerignore` at the root of the build context

`info`. Kit choice. It names secrets and dependency directories outright, rather than only the files the build doesn't read: `.git`, `.github`, `.env` and `.env.*`, `*.pem`, `*.key`, `*.crt`, `secrets/`, `node_modules`, `.venv` and `venv`, `__pycache__`, and test fixtures. A file beside the Dockerfile works only named `<Dockerfile name>.dockerignore`, and `*.md` matches the root only; `**/*.md` matches every directory.
