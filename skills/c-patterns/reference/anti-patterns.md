# Anti-patterns

Severity rubric: `skills/report-format`. Rule ids are the SEI CERT C Coding Standard's.

## A string copied or formatted without room for it and its terminator

`failure`. STR31-C. `strcpy` and `sprintf` into a buffer sized by assumption overflow it.

## A character array without a terminator passed as a string

`failure`. STR32-C.

## User input as a format string

`failure`. FIO30-C.

## Memory read after it's freed, or freed twice

`failure`. MEM30-C. Freeing memory more than once has consequences like reading it after the free.

## Signed overflow

`failure`. INT32-C. It's undefined behavior. C23's `stdckdint.h` has checked arithmetic.

## A size computed with a wrapping or lossy conversion

`failure`. MEM35-C, INT30-C, and INT31-C. An allocation sized by an expression that wraps is too small.

## Reading uninitialized memory

`failure`. EXP33-C.

## A library call's error result ignored

`warning`. ERR33-C. Check what the standard library returns on failure, `NULL` from an allocation among it.

## `memcmp` on structs

`warning`. EXP42-C. Don't compare padding data.

## `rand()` for anything security-related

`warning`. MSC30-C.

## `gets`

`failure`. Removed in C11. MSC24-C covers deprecated and obsolescent functions.

## A zero-length allocation

`warning`. MEM04-C. `realloc(p, 0)` is undefined behavior from C23.
