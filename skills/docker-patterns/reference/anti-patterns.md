# Anti-patterns

Severity rubric: `skills/report-format`. Compose-only traps are in `compose.md`.

## `COPY . .` before the dependency install

`warning`. Any source change invalidates the install layer and every layer after it. Copy the manifest, install, then `COPY . .`.

## `COPY --from=0`

`info`. A numeric stage index breaks when stages are reordered. Name the stage with `AS` and copy from the name.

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
