# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| GCC 16 warnings | `-Wstringop-overflow=2`, `-Wstringop-overread`, `-Wunused-result`; the six GCC 14 errors from C99 | `-Wall`, `-Wextra`, `-Wformat=2` (adds `-Wformat-security` and `-Wformat-nonliteral`), `-Wconversion`, `-Walloc-zero`, `-Wvla` | The compile command's flags |
| GCC `-fanalyzer` | Off. On, it runs 54 `-Wanalyzer-*` checks: use after free, double free, leaks, null dereference, out of bounds, tainted sizes | `-fanalyzer` itself | `gcc -fanalyzer`, for C only |
| Clang 23 warnings | `-Wformat-security`, `-Walloc-size`, `-Wfortify-source`; errors for `int-conversion`, `implicit-function-declaration`, `implicit-int`, and `incompatible-pointer-types` | `-Wall`, `-Wextra`, `-Wconditional-uninitialized` | The compile command's flags |
| Clang Static Analyzer | `core`, `unix` (`Malloc`, `cstring.*`), `security` (`insecureAPI.*`), `deadcode` | `alpha.unix.cstring.OutOfBounds` | clang-tidy's `clang-analyzer-*` checks |
| clang-tidy 23 | `clang-diagnostic-*` only, the compiler's own warnings | `bugprone-*`, `clang-analyzer-*`, and the C aliases `cert-err33-c`, `cert-err34-c`, `cert-exp42-c`, `cert-msc30-c`, `cert-env33-c`, `cert-sig30-c` | `clang-tidy -p build`; `Checks:` in `.clang-tidy` |
| cppcheck 2.23 | Error severity only. From 2.23, `negativeIndex`, `zerodiv`, `uninitvar`, and three more report a conditional value as a warning, so the default run hides it | `--enable=warning` | `cppcheck --project=compile_commands.json` |
| MSVC | `/W1` on the command line, `/W3` in Visual Studio; `/analyze` and `/sdl` off | `/sdl` | `cl` flags |
| ASan and UBSan | Off | `-fsanitize=address,undefined`, and `-fno-sanitize-recover` to stop at the first report | Test builds at `-O1` or higher with `-fno-omit-frame-pointer` |
| clang-format 23 | `--style=file`, falling back to LLVM style with no `.clang-format` | None | `clang-format --dry-run --Werror`, or `-i` |
