# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| Build checks, Dockerfile 1.8+, Buildx 0.15+ | Every non-experimental check, such as `SecretsUsedInArgOrEnv`, `JSONArgsRecommended`, `WorkdirRelativePath`, `UndefinedVar`, as warnings on every build | None | `docker build --check .`, which exits non-zero on a violation; `# check=error=true` fails a normal build too |
| hadolint 2.15 | Its `DL` rules at their default severities, and ShellCheck on `RUN`; exits non-zero at `info` and above | None | `hadolint Dockerfile`, configured in `.hadolint.yaml` |
| `docker compose config` | Validates the file against the Compose schema and resolves it | None | `docker compose config --quiet` |
| dclint 3.1 | All 15 rules, including `no-unbound-port-interfaces`, `require-quotes-in-ports`, `no-version-field`, and `service-image-require-explicit-tag` | None | `npx dclint .`, configured in `.dclintrc` |
| Trivy 0.77 | `trivy config` runs its Dockerfile checks, `DS-0001` to `DS-0031`; it doesn't read Compose files | None | `trivy config <dir>` |
| Docker Scout 1.30 | `docker scout cves` lists an image's CVEs | None | `docker scout cves --exit-code --only-severity critical,high <image>` in CI after the build, so a critical or high CVE fails it |
