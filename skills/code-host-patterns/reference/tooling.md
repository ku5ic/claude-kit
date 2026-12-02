# Tooling

These check a workflow or script that calls `gh` or `glab`; nothing lints a `gh` or `glab` command line itself.

| Tool            | Default rule set                                                                                                                           | Rules to turn on | Runs in                                                       |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------ | ---------------- | ------------------------------------------------------------- |
| actionlint 1.7  | Every check on unless disabled: expression syntax and types, script injection from untrusted inputs, permissions, and shellcheck on `run:` | None             | `actionlint`, on `.github/workflows/`                         |
| zizmor 1.33     | The regular persona: `template-injection`, `excessive-permissions`, `dangerous-triggers`, `artipacked`, `bot-conditions`, and more         | None             | `zizmor .github/workflows/`                                   |
| ShellCheck 0.11 | Every severity; `SC2016` fires on a single-quoted `$endCursor` in a GraphQL query, which is meant literally. No zsh support                | None             | `shellcheck`, with `# shellcheck disable=SC2016` on that line |
| `glab ci lint`  | Validates `.gitlab-ci.yml` through the CI Lint API, never a `glab` command                                                                 | None             | `glab ci lint`, `--dry-run` to simulate a pipeline            |
