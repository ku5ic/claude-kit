# c-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- C23, ISO/IEC 9899:2024: https://www.iso.org/standard/82075.html
- WG14 projects: https://www.open-std.org/jtc1/sc22/wg14/www/projects
- GCC defaults: https://gcc.gnu.org/onlinedocs/gcc/Standards.html and https://gcc.gnu.org/gcc-15/changes.html
- Clang default: https://releases.llvm.org/23.1.0/tools/clang/docs/CommandGuide/clang.html
- MSVC `/std`: https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version?view=msvc-170

### Version notes

Checked: 2026-11-28 against https://www.open-std.org/jtc1/sc22/wg14/www/projects

- C23 (October 2024): ISO/IEC 9899:2024. GCC 15 made `gnu23` its default. Clang 23 defaults to `gnu17`.
- C2y has no published version. N3998, 2026-10-25, is the latest draft, and GCC's `-std=c2y` is experimental. Not yet guidance here.

## reference/c23.md

### Claims

- Language, GCC column: https://gcc.gnu.org/projects/c-status.html
- Language, Clang column: https://clang.llvm.org/c_status.html
- `()` and two's complement, Library list: https://en.cppreference.com/w/c/23.html
- `memset_explicit`: https://en.cppreference.com/w/c/string/byte/memset.html
- `stdbit.h`: https://en.cppreference.com/w/c/header/stdbit.html
- `realloc(p, 0)`: https://en.cppreference.com/w/c/memory/realloc.html
- MSVC and `realloc`: https://learn.microsoft.com/en-us/cpp/build/reference/std-specify-language-standard-version?view=msvc-170

## reference/anti-patterns.md

### Claims

- STR31-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/characters-and-strings-str/str31-c
- STR32-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/characters-and-strings-str/str32-c
- FIO30-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/input-output-fio/fio30-c
- MEM30-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/memory-management-mem/mem30-c
- INT32-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/integers-int/int32-c
- MEM35-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/memory-management-mem/mem35-c
- INT30-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/integers-int/int30-c
- INT31-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/integers-int/int31-c
- EXP33-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/expressions-exp/exp33-c
- ERR33-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/error-handling-err/err33-c
- EXP42-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/expressions-exp/exp42-c
- MSC30-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/rules/miscellaneous-msc/msc30-c
- `gets`: https://en.cppreference.com/w/c/io/gets.html and https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/recommendations/miscellaneous-msc/msc24-c
- MEM04-C: https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/recommendations/memory-management-mem/mem04-c
