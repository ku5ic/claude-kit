---
name: c-patterns
description: C patterns for C23 features, compiler defaults, string and memory safety, integer overflow, and CERT C rules. Load before any edit to a .c or .h file, however small, and for C questions.
---

# C patterns

Default assumption: C23, ISO/IEC 9899:2024, published October 2024.

- The standard a file compiles as is the build's `-std`, or the compiler's default. GCC 15 and later default to `gnu23`. Clang 23 still defaults to `gnu17`. MSVC compiles C89 with extensions unless `/std:c11`, `/std:c17`, or `/std:clatest` is set.
- A C23 feature applies only when the build's standard and compiler both have it. The feature table gives the first GCC and Clang release for each.
- A `.h` header also loads cpp-patterns, since it may be C++.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                   | Read                                                     |
| ------------------------------------------------------------------------ | -------------------------------------------------------- |
| Using `nullptr`, `constexpr`, `typeof`, `#embed`, or another C23 feature | [reference/c23.md](reference/c23.md)                     |
| Writing, changing, or reviewing C code                                   | [reference/anti-patterns.md](reference/anti-patterns.md) |
