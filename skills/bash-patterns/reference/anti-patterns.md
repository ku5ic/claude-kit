# Anti-patterns

Severity rubric: `skills/report-format`.

## `eval "$input"`

`failure`. Text from input runs as code. Build the command as an array of arguments and run `"${cmd[@]}"`; even a provably safe `eval` is better as an array.

## `(( count > max ))` or `[[ $n -gt 7 ]]` on untrusted input

`failure`. The operands are evaluated as arithmetic, and an array subscript in them runs a command. Validate the value as digits first, or compare with `[ "$n" -gt 7 ]`.

## `{1..$n}`

`warning`. Brace expansion runs before parameter expansion, so `$n` never becomes a number. Write `for ((i = 1; i <= n; i++))`.

## A hardcoded `/tmp/<name>`

`warning`. A predictable name in a world-writable directory leaves a race in which another process puts its own file there. Use `mktemp -d`, with a `trap` that removes it, as in practices.md.

## `cmd file > file`

`failure`. The redirection truncates the file before the command reads it, so the input is gone. Write to a temp file, then `mv` it over.

## `sudo cmd > /root/file`

`warning`. The redirection runs in the calling shell, without privilege. Write `cmd | sudo tee /root/file >/dev/null`.

## `for f in *.log` without `nullglob`

`warning`. With no match, the loop runs once on the literal `*.log`. Set `shopt -s nullglob` at the top, or guard with `[[ -e "$f" ]] || continue`.

## `<<EOF` on a body that must stay literal

`warning`. An unquoted delimiter expands parameters, commands, and arithmetic in the body, so paths, regex, and code samples change. Quote it: `<<'EOF'`.

## `#!/bin/bash` on macOS with a bash 4 feature

`warning`. Stock macOS `/bin/bash` is 3.2. `${var^^}` and `${x@Q}` stop with "bad substitution" and `mapfile` with "command not found", while `shopt -s lastpipe` or `inherit_errexit` prints an error and the script runs on without it. Use `#!/usr/bin/env bash`, or the 3.2 form: `tr '[:lower:]' '[:upper:]'`, a `while read` loop, `done < <(cmd)`.

## A failure `set -e` doesn't see

`warning`. `set -e` exits on a simple command's non-zero status, except in an `if` or `elif` test or a `while` or `until` head, in an `&&` or `||` chain before its final operator, in any pipeline command but the last (subject to `pipefail`), and after a leading `!`. An `ERR` trap skips the same cases. Check those failures explicitly.

## `if my_func; then` under `set -e`

`warning`. A function called as a condition, or in a `&&` or `||` list, runs with `set -e` suspended, so a failure inside it doesn't stop it. Check failures explicitly in its body.

Enforced by: `shellcheck` `SC2310`, off by default.

## `((i++))` under `set -e`

`warning`. `(( ))` returns 1 when the expression is zero, so the first increment from 0 exits the script. Write `i=$((i + 1))`.

## `cmd | grep -q pattern` under `pipefail`

`info`. `grep -q` exits at the first match, the writer dies of `SIGPIPE`, and `pipefail` reports the pipeline as failed.

## `[[ $a == $b ]]` on numbers

`warning`. `==` compares strings: `[[ 01 == 1 ]]` is false. Use `-eq`, `-lt`, and the rest, or `(( a == b ))`.

## A function variable without `local`

`warning`. Without `local`, the assignment writes to the caller's scope or the global one.

## `cat file | grep pattern`

`warning`. The `cat` adds a process. Write `grep pattern file` or `< file grep pattern`.

Enforced by: `shellcheck` `SC2002`, off by default since 0.11.0.
