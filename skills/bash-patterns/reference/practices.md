# Practices

## `#!/usr/bin/env bash`

`info`. Kit choice. It picks up Homebrew bash on macOS, where `#!/bin/bash` is 3.2; the Google Shell Style Guide uses `#!/bin/bash`. `#!/bin/bash` only for a script that runs before PATH is set up, such as early init or a recovery shell.

## `set -euo pipefail`

`warning`. Kit choice. A non-trivial script starts with `set -euo pipefail` and `IFS=$'\n\t'`, and checks failures explicitly at decision boundaries, since `set -e` has exceptions (anti-patterns.md). BashFAQ 105 recommends explicit checks over `set -e`; the kit keeps both. `IFS=$'\n\t'` drops space from the default, so a filename with spaces doesn't split.

## `shopt -s failglob`

`info`. Kit choice. `nullglob` expands a glob with no match to nothing; `failglob` makes it an error. Pick `failglob` when no match is a hard failure.

## A run before committing

`info`. Kit choice. Run non-obvious shell (case-pattern globs, regex, `IFS` games, complex expansions, heredoc quoting) with `bash -c '...'` and real inputs. ShellCheck is static.
