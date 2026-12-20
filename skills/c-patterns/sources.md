# c-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- C23, ISO/IEC 9899:2024: https://www.iso.org/standard/82075.html (answers 403)
- WG14 projects: https://www.open-std.org/jtc1/sc22/wg14/www/projects
- GCC: https://gcc.gnu.org/releases.html, https://gcc.gnu.org/projects/c-status.html, https://gcc.gnu.org/gcc-15/changes.html
- Clang: https://github.com/llvm/llvm-project/releases, https://clang.llvm.org/c_status.html
- MSVC: https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version and https://learn.microsoft.com/en-us/cpp/overview/visual-cpp-language-conformance?view=msvc-180

### Version notes

Checked: 2026-12-20 against https://www.open-std.org/jtc1/sc22/wg14/www/projects

- C23: ISO/IEC 9899:2024. C2y has no published version; N3998, 2026-10-25, is the latest draft.
- Compilers: GCC 16.2 (2026-08-07), with `gnu23` the default since 15.1 (2025-04-25); LLVM 23.1.8 (2026-12-15), still `gnu17`; MSVC Build Tools 14.52, the default toolset since VS 2026 18.12 (2026-11-10), its C23 support partial.

### Claims

- C23 and C2y: https://www.open-std.org/jtc1/sc22/wg14/www/projects
- GCC 15 and later `gnu23`, GCC 8 to 14 `gnu17`: https://gcc.gnu.org/projects/c-status.html and https://gcc.gnu.org/gcc-15/changes.html
- Clang 23 `gnu17`: https://raw.githubusercontent.com/llvm/llvm-project/llvmorg-23.1.0/clang/lib/Basic/LangStandards.cpp
- MSVC C89 default and `/std` flags: https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version
- MSVC C23 gaps: https://learn.microsoft.com/en-us/cpp/overview/visual-cpp-language-conformance?view=msvc-180

## reference/upgrades.md

### Claims

- GCC 15 default, and `{0}` on unions: https://gcc.gnu.org/gcc-15/changes.html
- GCC 14 errors and `-fpermissive`: https://gcc.gnu.org/gcc-14/porting_to.html
- GCC 14 flexible array members: https://gcc.gnu.org/gcc-14/changes.html
- Clang 22, 16, and 15 errors: https://releases.llvm.org/22.1.0/tools/clang/docs/ReleaseNotes.html, https://releases.llvm.org/16.0.0/tools/clang/docs/ReleaseNotes.html, https://releases.llvm.org/15.0.0/tools/clang/docs/ReleaseNotes.html
- C23 keywords and `()`: https://gcc.gnu.org/gcc-15/porting_to.html
- C23 feature versions: https://gcc.gnu.org/projects/c-status.html, https://clang.llvm.org/c_status.html, https://learn.microsoft.com/en-us/cpp/overview/visual-cpp-language-conformance?view=msvc-180; `stdckdint.h` in Clang 18: https://releases.llvm.org/18.1.0/tools/clang/docs/ReleaseNotes.html
- Two's complement and the removals: https://en.cppreference.com/w/c/23.html
- `stdckdint.h`: https://en.cppreference.com/w/c/numeric/ckd_add
- `realloc(p, 0)`: https://en.cppreference.com/w/c/memory/realloc.html; MSVC: https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version and https://learn.microsoft.com/en-us/cpp/c-runtime-library/reference/realloc
- `stdbit.h`: https://en.cppreference.com/w/c/numeric/bit_manip.html; rotates in C2y: https://releases.llvm.org/23.1.0/tools/clang/docs/ReleaseNotes.html
- `memset_explicit`: https://en.cppreference.com/w/c/string/byte/memset.html

## reference/anti-patterns.md

### Claims

- CERT rules: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/ (each at `rules/<family>/<id>`)
- MEM04-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/recommendations/memory-management-mem/mem04-c
- `snprintf`, `sprintf` overlap: https://en.cppreference.com/w/c/io/fprintf.html
- `strncpy`: https://en.cppreference.com/w/c/string/byte/strncpy.html
- `realloc` failure: https://en.cppreference.com/w/c/memory/realloc.html
- Sequencing: https://en.cppreference.com/w/c/language/eval_order.html
- Strict aliasing: https://en.cppreference.com/w/c/language/object.html
- `restrict`: https://en.cppreference.com/w/c/language/restrict.html
- `atoi`, `strtol`: https://en.cppreference.com/w/c/string/byte/atoi.html and https://en.cppreference.com/w/c/string/byte/strtol.html
- `gets`: https://en.cppreference.com/w/c/io/gets.html
- Signal handlers: https://en.cppreference.com/w/c/program/signal.html
- Enforced by lines: https://gcc.gnu.org/onlinedocs/gcc/Warning-Options.html, https://gcc.gnu.org/onlinedocs/gcc/Static-Analyzer-Options.html, https://gcc.gnu.org/onlinedocs/gcc/Instrumentation-Options.html, https://clang.llvm.org/docs/DiagnosticsReference.html, https://clang.llvm.org/docs/analyzer/checkers.html, https://clang.llvm.org/extra/clang-tidy/checks/list.html, https://learn.microsoft.com/en-us/cpp/build/reference/sdl-enable-additional-security-checks

## reference/practices.md

### Claims

- Flags, `-Werror=` set, and sanitizers outside release: https://best.openssf.org/Compiler-Hardening-Guides/Compiler-Options-Hardening-Guide-for-C-and-C++.html
- `-fhardened`: https://gcc.gnu.org/onlinedocs/gcc-14.2.0/gcc/Instrumentation-Options.html

## reference/tooling.md

### Claims

- GCC: https://gcc.gnu.org/onlinedocs/gcc/Warning-Options.html, https://gcc.gnu.org/gcc-14/porting_to.html; `-fanalyzer`: https://gcc.gnu.org/onlinedocs/gcc/Static-Analyzer-Options.html
- Clang: https://clang.llvm.org/docs/DiagnosticsReference.html; analyzer: https://clang.llvm.org/docs/analyzer/checkers.html
- clang-tidy default: https://raw.githubusercontent.com/llvm/llvm-project/llvmorg-23.1.7/clang-tools-extra/clang-tidy/tool/ClangTidyMain.cpp; aliases: https://clang.llvm.org/extra/clang-tidy/checks/list.html
- cppcheck 2.23 severity change: https://github.com/danmar/cppcheck/releases/tag/2.23.0
- cppcheck: https://raw.githubusercontent.com/danmar/cppcheck/2.22.0/man/cppcheck.1.xml
- MSVC: https://learn.microsoft.com/en-us/cpp/build/reference/compiler-option-warning-level, https://learn.microsoft.com/en-us/cpp/build/reference/analyze-code-analysis
- Sanitizers: https://gcc.gnu.org/onlinedocs/gcc/Instrumentation-Options.html, https://clang.llvm.org/docs/UndefinedBehaviorSanitizer.html, https://clang.llvm.org/docs/AddressSanitizer.html
- clang-format: https://clang.llvm.org/docs/ClangFormat.html
