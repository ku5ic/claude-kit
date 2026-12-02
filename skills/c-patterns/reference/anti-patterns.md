# Anti-patterns

Severity rubric: `skills/report-format`. Rule ids are the SEI CERT C Coding Standard's.

Contents: strings and formats, memory (frees, `realloc`, lifetimes, null, bounds, VLAs), integers, undefined behavior (uninitialized reads, sequencing, aliasing, `restrict`), input and errors (`EOF`, `fgets`, `atoi`, `errno`, ignored results, math), library and process calls (`memcmp`, `rand`, `gets`, `system`, signals, exit handlers, `asctime`, secrets), and POSIX (`readlink`, `putenv`, file races, privileges, byte order).

## `strcpy(dst, src)` or `sprintf(buf, ..)` into a buffer sized by assumption

`failure`. STR31-C: copying data to a buffer too small for it and its terminator overflows it. Use `snprintf` with the buffer's size, and check its return, which is the length it would have written.

Enforced by: GCC `-Wstringop-overflow=2`, on by default, and `-Wformat-overflow=1`, off by default, in `-Wall`; clang-tidy `bugprone-unsafe-functions`, off by default.

## A `char` array without a terminator passed as a string

`failure`. STR32-C: library functions that take a string need it null-terminated. `strncpy` leaves no terminator when the source fills the count.

Enforced by: GCC `-Wstringop-overread`, on by default, and `-Wunterminated-string-initialization`, off by default, in `-Wextra`; clang-tidy `bugprone-not-null-terminated-result`, off by default.

## `printf(user_input)`

`failure`. FIO30-C: never call a formatted I/O function with a tainted format string. Use `printf("%s", s)`.

Enforced by: GCC `-Wformat-security`, off by default, in `-Wformat=2`; Clang `-Wformat-security`, on by default.

## A format string whose conversions don't match its arguments

`failure`. FIO47-C: use valid format strings.

Enforced by: GCC `-Wformat`, off by default, in `-Wall`.

## `sprintf(buf, "%s!", buf)`

`failure`. An argument that overlaps the destination buffer is undefined behavior.

## A narrow string passed to a wide function, or the reverse

`failure`. STR38-C: it's unexpected or undefined behavior.

## Memory read after it's freed, or freed twice

`failure`. MEM30-C: freeing memory more than once has consequences like reading it after the free.

Enforced by: GCC `-Wuse-after-free=2`, off by default, in `-Wall`; GCC `-fanalyzer` `-Wanalyzer-use-after-free` and `-Wanalyzer-double-free`; Clang Static Analyzer `unix.Malloc`, on by default when the analyzer runs.

## `free` on memory no allocation function returned

`failure`. MEM34-C: only free memory allocated dynamically.

Enforced by: GCC `-Wfree-nonheap-object`, off by default, in `-Wall`.

## `p = realloc(p, n)`

`failure`. On failure `realloc` returns `NULL` and doesn't free the old block, so the assignment leaks it. Assign to a temporary and check it first.

Enforced by: clang-tidy `bugprone-suspicious-realloc-usage`, off by default.

## `malloc(0)`

`warning`. MEM04-C: a zero size is implementation-defined for `malloc` and `calloc`.

Enforced by: GCC `-Walloc-zero`, off by default.

## A pointer to a local returned or stored past its scope

`failure`. DCL30-C: declare objects with appropriate storage durations.

Enforced by: GCC `-Wdangling-pointer=2`, off by default, in `-Wall`.

## A pointer dereferenced without a null check

`failure`. EXP34-C: dereferencing a null pointer is undefined behavior. Check what `malloc` and other calls return.

Enforced by: GCC `-fanalyzer` `-Wanalyzer-null-dereference`; Clang Static Analyzer `core.NullDereference`, on by default when the analyzer runs.

## An out-of-bounds index, pointer, or library size argument

`failure`. ARR30-C: an out-of-bounds pointer or subscript is undefined behavior. ARR38-C: a size passed to `memcpy` and the like must fit both buffers.

Enforced by: GCC `-Warray-bounds=1`, off by default, in `-Wall` at `-O2`; `-fsanitize=bounds`, off by default; Clang Static Analyzer `alpha.unix.cstring.OutOfBounds`, off by default.

## `p + n * sizeof(*p)`

`failure`. ARR39-C: pointer arithmetic already scales by the element size.

Enforced by: clang-tidy `bugprone-sizeof-expression` (`cert-arr39-c`), off by default.

## A variable length array sized by unchecked input

`failure`. ARR32-C: ensure the size argument is in a valid range.

Enforced by: GCC `-Wvla`, off by default; `-fsanitize=vla-bound`, off by default.

## Signed overflow

`failure`. INT32-C: it's undefined behavior, and C23's two's complement doesn't change that. Use `ckd_add`, `ckd_sub`, and `ckd_mul`.

Enforced by: `-fsanitize=signed-integer-overflow`, in `-fsanitize=undefined`, off by default.

## `malloc(n * size)` where the product can wrap

`failure`. MEM35-C, INT30-C, and INT31-C: integer overflow or truncation allocates an inadequately sized buffer. Compute the size with `ckd_mul` first.

Enforced by: GCC `-Walloc-size` and `-Wcalloc-transposed-args`, off by default, in `-Wextra`, and `-Wconversion`, off by default; GCC `-fanalyzer` `-Wanalyzer-tainted-allocation-size`; clang-tidy `bugprone-implicit-widening-of-multiplication-result`, off by default.

## Reading uninitialized memory

`failure`. EXP33-C: a local read before it's initialized has an unexpected value.

Enforced by: GCC `-Wuninitialized` and `-Wmaybe-uninitialized`, off by default, in `-Wall`; Clang `-Wconditional-uninitialized`, off by default; Clang Static Analyzer `core.uninitialized.*`, on by default when the analyzer runs; MSVC `/sdl` makes C4700 and C4703 errors.

## `i = ++i + i++`, or `f(++i, ++i)`

`failure`. Two unsequenced side effects on one object are undefined behavior, and the order a function's arguments are evaluated in is unspecified.

Enforced by: GCC `-Wsequence-point`, off by default, in `-Wall`.

## An object read through a pointer of an unrelated type

`failure`. Strict aliasing: an lvalue of a type other than the object's effective type is undefined behavior, except a character type. Copy with `memcpy`, or pun through a union member.

Enforced by: GCC `-Wstrict-aliasing`, off by default, in `-Wall`.

## `restrict` pointers that alias

`failure`. Every access to the object in the block must go through the `restrict` pointer, or the behavior is undefined.

## `char c = getchar();` compared to `EOF`

`failure`. FIO34-C: distinguish a character read from `EOF`. Keep the result in an `int`.

## `buf[strlen(buf) - 1]` after `fgets`

`failure`. FIO37-C: `fgets` can succeed and return an empty string.

## `atoi` on input that can be out of range

`warning`. An `atoi` result out of range is undefined behavior. Use `strtol`, and check for `ERANGE`.

Enforced by: clang-tidy `cert-err34-c`, off by default.

## `errno` read without setting it to 0 before the call

`warning`. ERR30-C: no library function sets `errno` back to zero.

## A library call's error result ignored

`warning`. ERR33-C and POS54-C: most library functions return a value that marks an error, such as `-1` or a null pointer.

Enforced by: GCC `-Wunused-result`, on by default, for functions marked `warn_unused_result`; clang-tidy `cert-err33-c`, off by default.

## A math function's domain or range error unchecked

`warning`. FLP32-C: prevent or detect domain and range errors in math functions.

## `memcmp` on structs

`warning`. EXP42-C: a byte-by-byte comparison includes padding and can give wrong results.

Enforced by: clang-tidy `cert-exp42-c`, off by default.

## `rand()` for anything security-related, or a generator seeded predictably

`warning`. MSC30-C: `rand()`'s numbers aren't genuinely random. MSC32-C: a generator is deterministic, so a predictable seed gives a predictable sequence.

Enforced by: clang-tidy `cert-msc30-c` and `cert-msc32-c`, off by default; Clang Static Analyzer `security.insecureAPI.rand`, on by default when the analyzer runs.

## `gets`

`failure`. Removed in C11; never use it. Use `fgets`.

Enforced by: Clang Static Analyzer `security.insecureAPI.gets`, on by default when the analyzer runs; clang-tidy `bugprone-unsafe-functions`, off by default.

## `system()`

`failure`. ENV33-C: it runs the command through an implementation-defined command processor.

Enforced by: clang-tidy `cert-env33-c`, off by default.

## A signal handler that calls an unsafe function or touches shared data

`failure`. SIG30-C and SIG31-C. A handler may call only `abort`, `_Exit`, `quick_exit`, `signal` for its own signal, and lock-free atomics, and write only a `volatile sig_atomic_t`.

Enforced by: clang-tidy `cert-sig30-c`, off by default.

## An exit handler that doesn't return

`warning`. ENV32-C: all exit handlers must return normally.

## A value-returning function that can fall off its end

`failure`. MSC37-C: ensure control never reaches the end of a non-void function.

Enforced by: GCC `-Wreturn-type`, off by default, in `-Wall`.

## A password or key in the source

`failure`. MSC41-C: hard-coded sensitive information is exposed to attackers.

## `asctime` with an out-of-range `struct tm`

`warning`. MSC33-C: where the output length isn't checked, an out-of-range field overflows the buffer. Use `strftime` with the buffer's size.

Enforced by: clang-tidy `cert-msc33-c`, off by default.

## `readlink`'s buffer used as a string

`failure`. POS30-C: `readlink` doesn't null-terminate its result, which leads to crashes and buffer overflows. Pass `sizeof buf - 1`, and write the terminator at the returned length.

## `putenv` with an automatic array

`failure`. POS34-C: the buffer may be overwritten once the function returns and its stack is reused.

## A path checked, then opened

`failure`. FIO45-C and POS35-C: a time-of-check, time-of-use race when another process shares the file system.

## `setuid` before `setgid`, or a privilege drop whose result isn't checked

`failure`. POS36-C and POS37-C: drop group privileges as well as user ones, in the right order, and check that each call succeeded.

Enforced by: Clang Static Analyzer `security.SetgidSetuidOrder`, on by default when the analyzer runs.

## Binary data sent between systems without a byte-order conversion

`warning`. POS39-C: systems use different byte orders.
