# cpp-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- The standard: https://isocpp.org/std/the-standard and https://committee.iso.org/standard/83626.html (https://www.iso.org/standard/83626.html answers 403)
- C++26 status: https://herbsutter.com/2026/11/21/c26-is-done-again-trip-report-november-2026-iso-c-standards-meeting-buzios-brazil/
- GCC: https://gcc.gnu.org/releases.html, https://gcc.gnu.org/projects/cxx-status.html, https://gcc.gnu.org/gcc-16/changes.html
- Clang: https://github.com/llvm/llvm-project/releases, https://clang.llvm.org/cxx_status.html
- MSVC: https://learn.microsoft.com/en-us/cpp/overview/what-s-new-for-msvc and https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version

### Version notes

Checked: 2026-12-20 against https://herbsutter.com/2026/11/21/c26-is-done-again-trip-report-november-2026-iso-c-standards-meeting-buzios-brazil/

- C++23 (2024-10): ISO/IEC 14882:2024. C++26's DIS ballot didn't pass unanimously, reported at the November 2026 Búzios meeting; the committee voted to reship it for a second ballot, with no publication date.
- Compilers: GCC 16.2 (2026-08-07), with `gnu++20` the default since 16.1; LLVM 23.1.8 (2026-12-15); MSVC Build Tools 14.52, the default toolset since VS 2026 18.12 (2026-11-10), with `/std:c++23`.

### Claims

- C++23 is ISO/IEC 14882:2024, October 2024: https://committee.iso.org/standard/83626.html and https://isocpp.org/std/the-standard
- C++26 ballot and second ballot: https://herbsutter.com/2026/11/21/c26-is-done-again-trip-report-november-2026-iso-c-standards-meeting-buzios-brazil/
- GCC 16 default `gnu++20`, GCC 11 to 15 C++17: https://gcc.gnu.org/gcc-16/changes.html and https://gcc.gnu.org/projects/cxx-status.html
- Clang 16 and later `gnu++17`: https://releases.llvm.org/16.0.0/tools/clang/docs/ReleaseNotes.html and https://clang.llvm.org/cxx_status.html
- MSVC `/std:c++14` default: https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version

## reference/upgrades.md

### Claims

- C++26 removals and deprecations (strstreams, `<codecvt>`, `wstring_convert`, `wbuffer_convert`, `shared_ptr` atomic access, array comparisons, enum arithmetic, `is_always_equal`, `reserve()`, `is_trivial`, `memory_order::consume`), and `#embed`: https://en.cppreference.com/w/cpp/26.html
- C++26 erroneous behavior and `[[indeterminate]]`: https://eel.is/c++draft/basic.indet and https://en.cppreference.com/w/cpp/language/default_initialization.html; GCC 16: https://gcc.gnu.org/gcc-16/changes.html
- C++26 `contract_assert` and `^^`, and `to_string`: https://eel.is/c++draft/diff.cpp23 and https://en.cppreference.com/w/cpp/string/basic_string/to_string.html
- Replacements: https://en.cppreference.com/w/cpp/memory/shared_ptr/atomic.html, https://en.cppreference.com/w/cpp/language/operator_comparison.html, https://en.cppreference.com/w/cpp/memory/allocator.html, https://en.cppreference.com/w/cpp/string/basic_string/reserve.html, https://en.cppreference.com/w/cpp/types/is_trivial.html, https://en.cppreference.com/w/cpp/atomic/memory_order.html, https://en.cppreference.com/w/cpp/types/aligned_storage.html
- MSVC 14.52 and 14.51 rows: https://learn.microsoft.com/en-us/cpp/overview/what-s-new-for-msvc
- GCC 16 default: https://gcc.gnu.org/gcc-16/changes.html
- GCC 15 assertions and Concepts TS, and `#embed` in GCC 15: https://gcc.gnu.org/gcc-15/changes.html
- `#embed` in Clang 24: https://clang.llvm.org/cxx_status.html
- C++23 subscript comma (P2128R6), removals (P2186R2, P2201R1, P2362R3), deprecations, `std::expected`, `std::print`, `std::to_underlying`, `std::unreachable`, deducing `this`, `import std`: https://en.cppreference.com/w/cpp/23.html
- Library versions for C++23 features: https://gcc.gnu.org/onlinedocs/libstdc++/manual/status.html, https://libcxx.llvm.org/Status/Cxx23.html, https://learn.microsoft.com/en-us/cpp/overview/visual-cpp-language-conformance
- Language feature versions: https://gcc.gnu.org/projects/cxx-status.html, https://clang.llvm.org/cxx_status.html, https://releases.llvm.org/18.1.0/tools/clang/docs/ReleaseNotes.html (deducing `this` experimental in 18)

## reference/anti-patterns.md

### Claims

- R, C, E, ES, F, SF, SL, and CP rules: https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines
- -CPP rules: https://cmu-sei.github.io/secure-coding-standards/sei-cert-cpp-coding-standard/ (each at `rules/<family>/<id>`)
- `shared_ptr` from an owned pointer: https://en.cppreference.com/w/cpp/memory/shared_ptr.html
- Moved-from state: https://en.cppreference.com/w/cpp/utility/move.html
- `string_view` lifetime: https://en.cppreference.com/w/cpp/string/basic_string_view.html
- Iterator invalidation: https://en.cppreference.com/w/cpp/container.html
- `operator[]` out of range: https://en.cppreference.com/w/cpp/container/span/operator_at.html
- `optional`: https://en.cppreference.com/w/cpp/utility/optional/operator*.html and https://en.cppreference.com/w/cpp/utility/optional/value.html
- `bit_cast`: https://en.cppreference.com/w/cpp/numeric/bit_cast.html
- `std::thread` destructor and `jthread`: https://en.cppreference.com/w/cpp/thread/thread/~thread.html and https://en.cppreference.com/w/cpp/thread/jthread.html
- `vector<bool>`: https://en.cppreference.com/w/cpp/container/vector_bool.html
- Incomplete-class `delete` in C++26: https://eel.is/c++draft/diff.cpp23
- Range-for temporaries: https://en.cppreference.com/w/cpp/language/range-for.html
- `[=]` and `this`: https://en.cppreference.com/w/cpp/language/lambda.html
- MSVC `/sdl`: https://learn.microsoft.com/en-us/cpp/build/reference/sdl-enable-additional-security-checks
- Enforced by lines: https://gcc.gnu.org/onlinedocs/gcc-16.2.0/gcc/Warning-Options.html, https://gcc.gnu.org/onlinedocs/gcc-16.2.0/gcc/C_002b_002b-Dialect-Options.html, https://clang.llvm.org/docs/DiagnosticsReference.html, https://clang.llvm.org/docs/analyzer/checkers.html, https://clang.llvm.org/extra/clang-tidy/checks/list.html, https://clang.llvm.org/docs/ThreadSanitizer.html

## reference/practices.md

### Claims

- R.1, E.6, R.14, R.21 to R.23, R.30, F.7, F.16, F.17, F.20, C.46, C.66, Enum.3, ES.23, ES.47: https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines
- `modernize-make-unique`: https://clang.llvm.org/extra/clang-tidy/checks/modernize/make-unique.html
- Library hardening: https://gcc.gnu.org/onlinedocs/libstdc++/manual/using_macros.html, https://libcxx.llvm.org/Hardening.html, https://learn.microsoft.com/en-us/cpp/overview/cpp-conformance-improvements
- OpenSSF flags: https://best.openssf.org/Compiler-Hardening-Guides/Compiler-Options-Hardening-Guide-for-C-and-C++.html
- `-fhardened`: https://gcc.gnu.org/onlinedocs/gcc-14.2.0/gcc/Instrumentation-Options.html

## reference/tooling.md

### Claims

- GCC: https://gcc.gnu.org/onlinedocs/gcc-16.2.0/gcc/Warning-Options.html, https://gcc.gnu.org/onlinedocs/gcc-16.2.0/gcc/C_002b_002b-Dialect-Options.html; `-fanalyzer` on C++: https://gcc.gnu.org/gcc-16/changes.html
- Clang: https://clang.llvm.org/docs/DiagnosticsReference.html; analyzer: https://clang.llvm.org/docs/analyzer/checkers.html
- clang-tidy default: https://raw.githubusercontent.com/llvm/llvm-project/llvmorg-23.1.8/clang-tools-extra/clang-tidy/tool/ClangTidyMain.cpp; checks: https://clang.llvm.org/extra/clang-tidy/checks/list.html
- cppcheck 2.23 severity change: https://github.com/danmar/cppcheck/releases/tag/2.23.0
- cppcheck: https://github.com/danmar/cppcheck/releases and https://cppcheck.sourceforge.io/manual.html
- MSVC: https://learn.microsoft.com/en-us/cpp/build/reference/compiler-option-warning-level, https://learn.microsoft.com/en-us/cpp/code-quality/using-the-cpp-core-guidelines-checkers, https://learn.microsoft.com/en-us/cpp/build/reference/sdl-enable-additional-security-checks
- Sanitizers: https://clang.llvm.org/docs/AddressSanitizer.html, https://clang.llvm.org/docs/UndefinedBehaviorSanitizer.html, https://gcc.gnu.org/onlinedocs/gcc/Instrumentation-Options.html
- clang-format: https://clang.llvm.org/docs/ClangFormat.html
