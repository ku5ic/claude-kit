# bash-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- GNU Bash manual: https://www.gnu.org/software/bash/manual/bash.html
- Bash NEWS: https://tiswww.case.edu/php/chet/bash/NEWS
- POSIX shell command language: https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html
- ShellCheck wiki and changelog: https://www.shellcheck.net/wiki/, https://github.com/koalaman/shellcheck/blob/master/CHANGELOG.md
- BashFAQ, BashPitfalls, BashGuide: https://mywiki.wooledge.org/BashFAQ, https://mywiki.wooledge.org/BashPitfalls, https://mywiki.wooledge.org/BashGuide
- Google Shell Style Guide: https://google.github.io/styleguide/shellguide.html
- zsh manual: https://zsh.sourceforge.io/Doc/Release/Expansion.html, https://zsh.sourceforge.io/Doc/Release/Parameters.html

### Version notes

Checked: 2026-12-20 against https://ftp.gnu.org/gnu/bash/, https://tiswww.case.edu/php/chet/bash/NEWS, https://github.com/koalaman/shellcheck/releases, and https://github.com/mvdan/sh/releases

- 5.3 (2025-07-30), patch 020 (2026-09-14); no later release. ShellCheck 0.12.0 (2026-12-03): SC2336, SC2337, the optional SC2338, `.editorconfig` keys, SC3003 removed. shfmt 3.15.0 (2026-12-01).
- 2026-12-02: rewritten to the pattern skill standard. Six topic files went into the standard files; `quoting.md` keeps only the zsh traps, since CLAUDE.md names it. The "Left to linters" list came back as Traps and Practices with their ShellCheck codes. Nothing cut.

### Claims

- Bash 5.3 and its patches: https://ftp.gnu.org/gnu/bash/, https://ftp.gnu.org/gnu/bash/bash-5.3-patches/
- ShellCheck 0.12.0: https://github.com/koalaman/shellcheck/releases
- Stock macOS bash 3.2: https://github.com/apple-oss-distributions/bash

## reference/upgrades.md

### Claims

- 5.3 trap `exit`, `array_expand_once`, `[[` regex errors: https://tiswww.case.edu/php/chet/bash/NEWS (5.3 items uu, t, g)
- `read -d ''` in multibyte locales, 5.0 to 5.3-rc1: https://mywiki.wooledge.org/BashPitfalls ("Versions of bash between 5.0 and 5.3-rc1")
- SC2336, SC2337, SC3003 in 0.12.0, and SC2002, SC2236, SC2237 in 0.11.0: https://github.com/koalaman/shellcheck/blob/master/CHANGELOG.md

## reference/anti-patterns.md

### Claims

- bash 4 features under stock macOS 3.2: `${parameter@op}` and `inherit_errexit` in 4.4, `lastpipe` in 4.2, case modification and `mapfile` in 4.0, https://tiswww.case.edu/php/chet/bash/NEWS; 3.2's errors checked 2026-12-02 with `/bin/bash` 3.2.57 ("bad substitution", "command not found", "invalid shell option name" and the script ran on); `done < <(cmd)`: https://mywiki.wooledge.org/BashFAQ/024
- `eval`: https://mywiki.wooledge.org/BashFAQ/050, https://google.github.io/styleguide/shellguide.html (Eval)
- `printf "$var"`, `find -exec sh -c`, untrusted arithmetic, `"~"`, a quoted `=~` regex, `{1..$n}`, `cmd file > file`, `2>&1 >>log`, `sudo cmd > file`, `$(ls)` loops, `read` without `-r`, `cd` without a check, `&& ||`, `hosts=( $(cmd) )`, `pipefail` and `SIGPIPE`: https://mywiki.wooledge.org/BashPitfalls (items 1, 12, 13, 19, 22, 26, 32, 33, 35, 43, 46, 50, 52, 53, 60)
- Unquoted expansions and `--`: https://www.shellcheck.net/wiki/SC2086, https://mywiki.wooledge.org/BashPitfalls (items 2, 3)
- A predictable `/tmp` name: https://mywiki.wooledge.org/BashFAQ/062 ("a RaceCondition window")
- `rm -rf "$dir/"`: https://www.shellcheck.net/wiki/SC2115
- `nullglob`: https://www.gnu.org/software/bash/manual/bash.html#The-Shopt-Builtin
- `<<EOF` expansion: https://www.gnu.org/software/bash/manual/bash.html#Here-Documents ("the lines in the here-document are not expanded")
- `local out=$(cmd)`: https://www.shellcheck.net/wiki/SC2155, https://mywiki.wooledge.org/BashFAQ/105
- `set -e` in conditionals, `((i++))`: https://mywiki.wooledge.org/BashFAQ/105, https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin, https://www.shellcheck.net/wiki/SC2310
- Pipeline subshells: https://mywiki.wooledge.org/BashFAQ/024, https://www.gnu.org/software/bash/manual/bash.html#Pipelines ("Each command in a multi-command pipeline")
- `==` on numbers, an unquoted `==` right side: https://mywiki.wooledge.org/BashGuide/TestsAndConditionals, https://www.shellcheck.net/wiki/SC2053
- A function variable without `local`: https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions
- Useless `cat`: https://www.shellcheck.net/wiki/SC2002
- `grep -q` under `pipefail`, `< <(cmd)`: https://www.shellcheck.net/wiki/SC2337
- SC2059, SC2156, SC2088, SC2076, SC2069: https://www.shellcheck.net/wiki/SC2059 and the same path for each code
- ShellCheck codes and their default state: https://github.com/koalaman/shellcheck/wiki/Optional, https://raw.githubusercontent.com/koalaman/shellcheck/v0.12.0/src/ShellCheck/Analytics.hs, https://raw.githubusercontent.com/koalaman/shellcheck/v0.12.0/src/ShellCheck/Checks/Commands.hs

## reference/practices.md

### Claims

- `#!/usr/bin/env bash`, `set -euo pipefail` and `IFS=$'\n\t'`, `failglob` over `nullglob`, a run before committing: kit choices, set in 909e23e9
- Bash only for executables, `readonly`, stderr for messages: https://google.github.io/styleguide/shellguide.html
- ShellCheck practice and directives: https://google.github.io/styleguide/shellguide.html (ShellCheck), https://github.com/koalaman/shellcheck/blob/master/shellcheck.1.md (directive scope), https://www.shellcheck.net/wiki/SC2086
- `set -e` explicit checks: https://mywiki.wooledge.org/BashFAQ/105
- `inherit_errexit`, `nullglob`, `failglob`, `lastpipe`: https://www.gnu.org/software/bash/manual/bash.html#The-Shopt-Builtin
- `set -u` and `pipefail`: https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin ("last (rightmost) command to exit with a non-zero status")
- Function forms, `return`: https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions, https://mywiki.wooledge.org/BashPitfalls (item 25)
- Traps, `BASH_LINENO`, `BASH_SOURCE`, `BASH_SUBSHELL`, `caller`: https://www.gnu.org/software/bash/manual/bash.html#Bash-Variables, https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins; the `rc=$?` and idempotent-cleanup shapes and exit 130 could not verify, kept as they were
- `[[ ]]`, `==`, `(( ))`, `case`: https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs, https://google.github.io/styleguide/shellguide.html (Test, [ ... ], and [[ ... ]])
- `:?`, `:-`, `:=`, `:+`, trimming and replacing: https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameter-Expansion, https://mywiki.wooledge.org/BashGuide/Parameters
- Quotes, arrays, `<<-`, `$'...'`: https://www.gnu.org/software/bash/manual/bash.html#Quoting, https://www.gnu.org/software/bash/manual/bash.html#Arrays, https://www.gnu.org/software/bash/manual/bash.html#Here-Documents
- `printf` over `echo`: https://mywiki.wooledge.org/BashPitfalls (item 14)
- `$(...)` over backticks: https://google.github.io/styleguide/shellguide.html (Command Substitution)
- Process substitution: https://www.gnu.org/software/bash/manual/bash.html#Process-Substitution, https://mywiki.wooledge.org/BashFAQ/024
- `mktemp -d` and a trap: https://mywiki.wooledge.org/BashFAQ/062
- `-print0 | xargs -0`: https://mywiki.wooledge.org/BashPitfalls (item 56), https://www.shellcheck.net/wiki/SC2038
- `(cd "$dir" && cmd)`: https://www.shellcheck.net/wiki/SC2103
- `realpath` on macOS 13+: could not verify, kept as it was

## reference/tooling.md

### Claims

- ShellCheck defaults, `--norc`, `enable=`, dialect detection: https://github.com/koalaman/shellcheck/blob/master/shellcheck.1.md; optional checks: https://github.com/koalaman/shellcheck/wiki/Optional
- shfmt 3.15.0, its flags and `-ln posix`: https://github.com/mvdan/sh/releases/tag/v3.15.0, https://github.com/mvdan/sh/blob/master/cmd/shfmt/shfmt.1.scd

## reference/quoting.md

### Claims

- zsh word splitting, glob qualifiers, `NOMATCH`, modifiers: https://zsh.sourceforge.io/Doc/Release/Expansion.html
- Arrays from 1 and `KSH_ARRAYS`, the tied `path` array: https://zsh.sourceforge.io/Doc/Release/Parameters.html
- Checked 2026-11-12 in zsh: `$head:src/x` gave "bad substitution", `typeset -p path` printed `typeset -aT PATH path`, and `echo foo?state=open` gave "no matches found"
