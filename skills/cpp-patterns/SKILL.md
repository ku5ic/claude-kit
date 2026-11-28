---
name: cpp-patterns
description: C++ patterns for smart pointers, C++20 and 23 features, compiler defaults, removals, and Core Guidelines. Load before any edit to a C++ file or header, however small, and for C++ questions.
---

# C++ patterns

Default assumption: C++23, ISO/IEC 14882:2024, published October 2024.

- C++26 isn't published. Its first DIS ballot failed in November 2026 and a second is expected. Suggest a C++26 feature only when the build already opts into it.
- The standard a file compiles as is the build's `-std`, or the compiler's default. GCC 16 defaults to `gnu++20`, GCC 11 to 15 to `gnu++17`, and Clang 23 to `gnu++17`. MSVC defaults to `/std:c++14`, and its `/std:c++23preview` isn't yet `/std:c++23`.
- A `.h` header also loads c-patterns, since it may be C.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                    | Read                                                     |
| ------------------------------------------------------------------------- | -------------------------------------------------------- |
| Using a C++20, 23, or 26 feature, or checking a compiler supports one     | [reference/features.md](reference/features.md)           |
| Raising `-std`, or calling an API a recent standard deprecated or removed | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing C++ code                                  | [reference/anti-patterns.md](reference/anti-patterns.md) |
