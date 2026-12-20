# Tooling

GCC's `-fanalyzer` is left out: GCC 16 calls it usable only on simple C++ examples.

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| GCC 16 warnings | `-Wnarrowing` as an error from C++11, `-Wreturn-type`, `-Wstringop-overflow=2`, `-Wunused-result` | `-Wall` (adds `-Wdelete-non-virtual-dtor`, `-Wclass-memaccess`, `-Wmismatched-new-delete`, `-Wuse-after-free=2`, `-Wuninitialized`), `-Wextra` (adds `-Wdangling-reference`), `-Wnon-virtual-dtor`, `-Wold-style-cast` | The compile command's flags |
| Clang 23 warnings | `-Wdangling`, `-Wreturn-stack-address` among it, `-Wmismatched-new-delete`, `-Wnontrivial-memaccess` | None | The compile command's flags |
| Clang Static Analyzer | `core`, `cplusplus` (`NewDelete`, `Move`, `InnerPointer`), `unix`, `deadcode`, `security` | `alpha.cplusplus.InvalidatedIterator`, `alpha.cplusplus.DeleteWithNonVirtualDtor` | clang-tidy's `clang-analyzer-*` checks |
| clang-tidy 23 | `clang-diagnostic-*` only, the compiler's own warnings | `bugprone-*`, `cppcoreguidelines-*`, `clang-analyzer-*`, `modernize-make-unique`, `google-global-names-in-headers`, `cert-msc50-cpp` | `clang-tidy -p build`; `Checks:` in `.clang-tidy` |
| cppcheck 2.23 | Error severity only. From 2.23, `negativeIndex`, `zerodiv`, `uninitvar`, and three more report a conditional value as a warning, so the default run hides it | `--enable=warning` | `cppcheck --project=compile_commands.json` |
| MSVC | `/W1` on the command line, `/W3` in Visual Studio; `/analyze` and `/sdl` off | `/sdl` | `cl` flags |
| Sanitizers | Off | `-fsanitize=address`; `-fsanitize=thread` in a separate build, since it doesn't combine with ASan | Test builds at `-O1` or higher with `-fno-omit-frame-pointer` |
| clang-format 23 | `--style=file`, falling back to LLVM style with no `.clang-format` | None | `clang-format --dry-run --Werror`, or `-i` |
