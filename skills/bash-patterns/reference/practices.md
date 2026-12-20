# Practices

Contents: the script preamble (shebang, flags, `inherit_errexit`, `set -u`, `pipefail`, `nullglob` and `failglob`, a real run), functions (form, `readonly`, `return`, stdout and stderr), traps and debugging (`EXIT` cleanup, signals, an `ERR` handler), tests (`[[ ]]`, `==`, `(( ))`, `case`), expansions (`:?`, `:-` and `:=`, trimming and replacing), quoting (single and double quotes, arrays, nesting, `<<-`, `$'...'`, `printf`), and pipes and files (`$(...)`, process substitution, temp dirs, subshell `cd`, `-print0`, `realpath`).

## `#!/usr/bin/env bash`

`info`. Kit choice. It picks up Homebrew bash on macOS, where `#!/bin/bash` is 3.2; the Google Shell Style Guide uses `#!/bin/bash`. `#!/bin/bash` only for a script that runs before PATH is set up, such as early init or a recovery shell.

## Bash, not POSIX `sh`

`info`. A script targets bash and uses arrays, `[[ ]]`, and process substitution freely; the Google Shell Style Guide allows only bash for executables. POSIX `sh` only where bash doesn't run, such as an Alpine or BusyBox image whose `/bin/sh` is ash, or early init and recovery scripts, with the choice stated at the top of the file.

## ShellCheck on every committed script

`info`. Run it, and fix a finding rather than silence it; SC2086, the unquoted expansion, is almost always a real bug. A suppression you can't avoid is `# shellcheck disable=SCXXXX` on the line above the command, with a comment saying why. A directive before the first command applies to the whole file, so never put a `disable` there. A file with no shebang takes `# shellcheck shell=bash`.

## `set -euo pipefail`

`warning`. Kit choice. A non-trivial script starts with `set -euo pipefail` and `IFS=$'\n\t'`, and checks failures explicitly at decision boundaries, since `set -e` has exceptions (anti-patterns.md). BashFAQ 105 recommends explicit checks over `set -e`; the kit keeps both. `IFS=$'\n\t'` drops space from the default, so a filename with spaces doesn't split.

## `shopt -s inherit_errexit`

`info`. On bash 4.4+, after `set -euo pipefail`, for a script that relies on `set -e` inside `$(...)`. Outside posix mode, bash otherwise clears `errexit` in command substitution.

## `set -u` and `"$@"`

`info`. `set -u` errors on an unset variable, but `$@`, `$*`, and `[@]` or `[*]` subscripts are exempt, so `"$@"` with no arguments is safe.

## `set -o pipefail`

`info`. A pipeline's status becomes the rightmost non-zero status instead of the last command's.

## `shopt -s failglob`

`info`. Kit choice. `nullglob` expands a glob with no match to nothing; `failglob` makes it an error. Pick `failglob` when no match is a hard failure.

## A run before committing

`info`. Kit choice. Run non-obvious shell (case-pattern globs, regex, `IFS` games, complex expansions, heredoc quoting) with `bash -c '...'` and real inputs. ShellCheck is static.

## `name() { ... }`

`info`. The POSIX form, unless there's a reason for bash's `function name { ... }`. Mixing the two, `function name()`, isn't portable.

## `readonly`

`info`. A constant set at script load is declared at the top and made `readonly` right after.

## `return N` and `exit N`

`info`. A function returns an integer status, 0 for success, and `return` exits only the function; `exit` exits the script.

## `echo "error: ..." >&2`

`info`. Data goes to stdout and messages to stderr.

## `trap cleanup EXIT`

`info`. Cleanup, such as removing a temp dir, goes on `EXIT`, which runs on every exit, not `ERR`, which fires only on a non-zero status and carries `set -e`'s exceptions. `trap 'rc=$?; cleanup; exit $rc' EXIT` keeps the original exit code. The cleanup is idempotent and defensive: `rm -f`, not `rm`; `kill -0 "$pid" 2>/dev/null && kill "$pid"`, not bare `kill`.

## `trap 'exit 130' INT TERM`

`info`. Graceful shutdown on a signal; 130 is 128 plus SIGINT's number, 2.

## `trap err_report ERR`

`info`. `${BASH_LINENO[0]}` is the line in the caller, so an `ERR` handler logs where the failure happened, not where the trap fired. `${BASH_SOURCE[1]}` is the caller's file, `$BASH_SUBSHELL` counts subshell depth, and `caller [N]` prints the line, function, and file at depth N.

```sh
err_report() { echo "error: line ${BASH_LINENO[0]} in ${BASH_SOURCE[1]}: exit $?" >&2; }
trap err_report ERR
```

## `[[ ]]`

`info`. A test in a bash script uses `[[ ]]`, not `[ ]`: `[[` doesn't split or glob its operands, so an unquoted left side is safe.

Enforced by: `shellcheck` `SC2292`, off by default.

## `==` inside `[[ ]]`

`info`. `==` and `=` are the same there. Write `==`.

Enforced by: `shellcheck` `SC2338`, off by default.

## `(( expression ))`

`info`. Arithmetic tests use `(( ))`. It returns 0 when the expression is non-zero and 1 when it's zero.

## `case "$x" in pattern) cmd ;; esac`

`info`. Multi-branch dispatch on one value. Its patterns use glob syntax.

## `${var:?message}`

`info`. Assert a required variable at the top of a script: if it's unset or empty, the message goes to stderr and a non-interactive shell exits.

## `${var:-default}` and `${var:=default}`

`info`. `:-` gives `default` when `var` is unset or empty, without assigning; `:=` assigns it, then expands. `${var:+alt}` gives `alt` only when `var` is set and non-empty.

## `${var#prefix}`, `${var%suffix}`, `${var//pattern/replacement}`

`info`. Trim and replace with parameter expansion, not `sed` or `expr`. One `#` or `%` removes the shortest match and two the longest; one `/` replaces the first match and two every match.

## `'...'` and `"..."`

`info`. Single quotes keep every character literal. Double quotes keep all but `$`, backticks, `\`, and, with history expansion on, `!`.

## `"${array[@]}"`

`info`. One word per element. `"${array[*]}"` joins the elements on the first character of `IFS`, for building one string.

## `"$(cmd "$arg")"`

`info`. Each `"..."` inside `$(...)` is its own scope: the inner pair quotes the argument, the outer pair the result. When the nesting is hard to read, extract a function or a temporary variable.

## `<<-EOF`

`info`. It strips leading tabs, never spaces, from each body line and the closing delimiter. An editor that inserts spaces breaks the strip.

## `$'\n'`

`info`. ANSI-C quoting for escape characters in a literal: `$'\n'`, `$'\t'`, `$'\x1b'`.

## `printf '%s\n' "$str"`

`info`. Output with escapes, or a value that could start with `-`, goes through `printf`. `echo` only for a string that starts with a literal word and needs no escapes, as in `echo "error: ..." >&2`.

## `$(...)`

`info`. Command substitution uses `$(...)`, not backticks, which nest badly.

Enforced by: `shellcheck` `SC2006`, on by default.

## `diff <(sort a) <(sort b)`

`info`. Process substitution gives a command's output a filename, for a consumer that takes a path, with no temp files. Bash, ksh, and zsh only, not POSIX. A consumer that reads stdin gets a plain pipe. Bash backs `<(cmd)` with `/dev/fd/N`, or a named pipe where `/dev/fd` is missing, so nothing lands on disk.

## `mktemp -d`

`info`. A temp directory comes from `mktemp -d`, which works on BSD and GNU, with a `trap` that removes it on `EXIT`.

## `(cd "$dir" && cmd)`

`info`. A `cd` the rest of the script must not see runs in a subshell.

## `find ... -print0 | xargs -0 cmd`

`info`. Filenames with spaces or newlines survive; both flags exist on BSD and GNU.

Enforced by: `shellcheck` `SC2038`, on by default.

## `realpath path`

`info`. `realpath path` and `readlink -f path` exist on macOS 13+ and Linux. Their flags differ between BSD and GNU, so write the no-flag `realpath path`.
