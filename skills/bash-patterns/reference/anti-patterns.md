# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: injection (`eval`, `printf "$x"`, `find -exec sh -c`, untrusted arithmetic), quoting and splitting (unquoted expansions, `$(ls)` loops, `read` without `-r`, `"~"`, a quoted `=~` regex, `{1..$n}`), files and redirection (`/tmp` names, `rm -rf "$dir/"`, `cmd file > file`, `2>&1 >>log`, `sudo cmd > file`, globs without `nullglob`, `cd` without a check, `<<EOF`), and errors (bash 4 features under macOS `/bin/bash`, `local x=$(cmd)`, `&& ||`, `set -e` exceptions and conditionals, `((i++))`, `pipefail` and `SIGPIPE`, pipeline subshells, `==` on numbers, an unquoted `==` right side, a function variable without `local`, a useless `cat`).

## `eval "$input"`

`failure`. Text from input runs as code. Build the command as an array of arguments and run `"${cmd[@]}"`; even a provably safe `eval` is better as an array.

## `printf "$var"`

`failure`. The variable is a format string, so a `%` in it reads arguments that aren't there. Write `printf '%s\n' "$var"`.

Enforced by: `shellcheck` `SC2059`, on by default.

## `find . -exec sh -c 'echo {}' \;`

`failure`. The filename is pasted into the code the inner shell runs. Pass it as an argument: `-exec sh -c 'echo "$1"' x {} \;`.

Enforced by: `shellcheck` `SC2156`, on by default.

## `(( count > max ))` or `[[ $n -gt 7 ]]` on untrusted input

`failure`. The operands are evaluated as arithmetic, and an array subscript in them runs a command. Validate the value as digits first, or compare with `[ "$n" -gt 7 ]`.

## `cp $file $target`

`failure`. An unquoted expansion or `$(cmd)` is split on `IFS` and globbed. Quote it, and end the options with `--`, since a name can start with `-`. `hosts=( $(cmd) )` splits the same way; use `mapfile -t hosts < <(cmd)` on 4.0+.

```sh
cp $file $target           # wrong
cp -- "$file" "$target"    # right
```

Enforced by: `shellcheck` `SC2086` and `SC2046`, on by default.

## `for f in $(ls *.log)` or `for f in $(find ...)`

`warning`. The output is split on whitespace and globbed again, so a name with a space breaks. Use a glob, `for f in ./*.log`, or `find ... -print0` read with `while IFS= read -r -d ''`.

Enforced by: `shellcheck` `SC2045` and `SC2044`, on by default.

## `read line`

`warning`. Without `-r`, backslashes are eaten; without `IFS=`, leading and trailing whitespace goes. Write `IFS= read -r line`.

Enforced by: `shellcheck` `SC2162`, on by default.

## `"~/path"`

`info`. A quoted tilde doesn't expand. Write `"$HOME/path"`.

Enforced by: `shellcheck` `SC2088`, on by default.

## `[[ $x =~ '^[0-9]+$' ]]`

`warning`. A quoted right side of `=~` matches as a literal string, not a regex. Put the regex in a variable and write `[[ $x =~ $re ]]`.

Enforced by: `shellcheck` `SC2076`, on by default.

## `{1..$n}`

`warning`. Brace expansion runs before parameter expansion, so `$n` never becomes a number. Write `for ((i = 1; i <= n; i++))`.

## A hardcoded `/tmp/<name>`

`warning`. A predictable name in a world-writable directory leaves a race in which another process puts its own file there. Use `mktemp -d`, with a `trap` that removes it, as in practices.md.

## `rm -rf "$dir/"`

`failure`. An empty or unset `$dir` turns it into `rm -rf /`. Write `rm -rf -- "${dir:?}/"`.

Enforced by: `shellcheck` `SC2115`, on by default.

## `cmd file > file`

`failure`. The redirection truncates the file before the command reads it, so the input is gone. Write to a temp file, then `mv` it over.

## `cmd 2>&1 >>log`

`warning`. Redirections apply left to right, so stderr goes to the old stdout, not the log. Write `cmd >>log 2>&1`.

Enforced by: `shellcheck` `SC2069`, on by default.

## `sudo cmd > /root/file`

`warning`. The redirection runs in the calling shell, without privilege. Write `cmd | sudo tee /root/file >/dev/null`.

## `for f in *.log` without `nullglob`

`warning`. With no match, the loop runs once on the literal `*.log`. Set `shopt -s nullglob` at the top, or guard with `[[ -e "$f" ]] || continue`.

## `cd "$dir"` without a check

`warning`. If `cd` fails, the commands after it run in the wrong directory. Write `cd "$dir" || exit`.

Enforced by: `shellcheck` `SC2164`, on by default.

## `<<EOF` on a body that must stay literal

`warning`. An unquoted delimiter expands parameters, commands, and arithmetic in the body, so paths, regex, and code samples change. Quote it: `<<'EOF'`.

## `local out=$(cmd)`

`warning`. `local` returns its own status, which masks the command's. Declare first, then assign: `local out; out=$(cmd)`.

Enforced by: `shellcheck` `SC2155`, on by default.

## `cmd1 && cmd2 || cmd3` as if-then-else

`warning`. `cmd3` also runs when `cmd2` fails. Use `if cmd1; then cmd2; else cmd3; fi`; keep `&&` and `||` for one-line guards.

Enforced by: `shellcheck` `SC2015`, on by default.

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

`info`. `grep -q` exits at the first match, the writer dies of `SIGPIPE`, and `pipefail` reports the pipeline as failed. Write `grep -q pattern < <(cmd)`.

Enforced by: `shellcheck` `SC2337`, on by default since 0.12.0.

## `cmd | while read -r line; do count=$((count + 1)); done`

`warning`. Each command of a multi-command pipeline runs in a subshell, so `count` is lost after the loop. Write `done < <(cmd)`, or `shopt -s lastpipe` with job control off.

Enforced by: `shellcheck` `SC2030` and `SC2031`, on by default.

## `[[ $a == $b ]]` on numbers

`warning`. `==` compares strings: `[[ 01 == 1 ]]` is false. Use `-eq`, `-lt`, and the rest, or `(( a == b ))`.

## `[[ $x == $pattern ]]` meant as a literal compare

`warning`. An unquoted right side of `==` or `!=` is a glob. Quote it for a literal compare: `[[ $x == "$y" ]]`.

Enforced by: `shellcheck` `SC2053`, on by default.

## A function variable without `local`

`warning`. Without `local`, the assignment writes to the caller's scope or the global one.

## `cat file | grep pattern`

`warning`. The `cat` adds a process. Write `grep pattern file` or `< file grep pattern`.

Enforced by: `shellcheck` `SC2002`, off by default since 0.11.0.
