# cpp-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- The standard: https://isocpp.org/std/the-standard and https://www.iso.org/standard/83626.html
- C++26 status: https://herbsutter.com/2026/11/21/c26-is-done-again-trip-report-november-2026-iso-c-standards-meeting-buzios-brazil/
- GCC defaults: https://gcc.gnu.org/projects/cxx-status.html and https://gcc.gnu.org/gcc-16/changes.html
- Clang default: https://releases.llvm.org/23.1.0/tools/clang/docs/CommandGuide/clang.html
- MSVC `/std`: https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version?view=msvc-170

### Version notes

Checked: 2026-11-28 against https://herbsutter.com/2026/11/21/c26-is-done-again-trip-report-november-2026-iso-c-standards-meeting-buzios-brazil/

- C++23 (October 2024): ISO/IEC 14882:2024.
- C++26: the first DIS ballot wasn't approved in November 2026, mainly over contracts. The committee reaffirmed contracts and a second ballot is expected. isocpp.org lists it as work in progress.
- GCC 16 made `gnu++20` its default.

## reference/features.md

### Claims

- C++20: https://en.cppreference.com/w/cpp/20.html
- C++23: https://en.cppreference.com/w/cpp/23.html
- Compiler support, GCC column, and C++26 in GCC: https://gcc.gnu.org/projects/cxx-status.html
- Compiler support, Clang column, and C++26 in Clang: https://clang.llvm.org/cxx_status.html
- Compiler support, MSVC column: https://learn.microsoft.com/en-us/cpp/overview/visual-cpp-language-conformance?view=msvc-170
- C++26 erroneous behavior and `std::execution`: https://en.cppreference.com/w/cpp/26.html

## reference/upgrades.md

### Claims

- Removed in 26 and Deprecated in 26: https://en.cppreference.com/w/cpp/26.html
- Removed in 17: https://en.cppreference.com/w/cpp/17.html
- Deprecated in 23: https://en.cppreference.com/w/cpp/23.html
- Deprecated in 20: https://en.cppreference.com/w/cpp/20.html and https://eel.is/c++draft/depr

## reference/anti-patterns.md

### Claims

- R, C, E, ES, F, SF, and CP rules: https://isocpp.github.io/CppCoreGuidelines/CppCoreGuidelines
- -CPP rules: https://cmu-sei.github.io/secure-coding-standards/sei-cert-cpp-coding-standard/
