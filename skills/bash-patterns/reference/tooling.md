# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ShellCheck 0.12 | Every check but the optional ones, at every severity; the dialect comes from a `shell=` directive, the shebang, or the extension, and `sh` adds the SC3xxx portability checks | `useless-use-of-cat` (SC2002), `check-set-e-suppressed` (SC2310, SC2311), `require-double-brackets` (SC2292) | `shellcheck script.sh`, configured with `enable=` lines in `.shellcheckrc` or `shellcheck.*` keys in `.editorconfig`; `--norc` skips both |
| shfmt 3.15 | Reformats with tabs and prints to stdout; it parses statically, so a syntax error fails it | None | `shfmt -d .` in CI, `shfmt -w` to rewrite; `-ln posix` rejects bash-only syntax in an `sh` script |
