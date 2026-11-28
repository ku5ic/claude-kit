# Anti-patterns

Severity rubric: `skills/report-format`.

## `unwrap` or `expect` on a library's fallible path

`warning`. The book makes `Result` the default for a function that can fail, and keeps `unwrap` and `expect` for examples, prototypes, and tests. An `expect` is fine where its message says why the error can't happen.

## An `unsafe` block without a `// SAFETY:` comment

`warning`. Clippy's `undocumented_unsafe_blocks` flags it.

## A lock guard held across `.await`

`failure`. Clippy's `await_holding_lock` and `await_holding_refcell_ref`, in the suspicious group, flag it.

## Blocking work in an async task

`warning`. Tokio switches tasks only at an `.await`, so blocking code stalls the others. Use `spawn_blocking`.

## Arithmetic that relies on overflow

`warning`. A release build wraps on overflow without panicking, and the book calls relying on that an error. Use `wrapping_*`, `checked_*`, `overflowing_*`, or `saturating_*`.

## An `as` cast that can narrow

`warning`. A narrowing integer cast truncates, and a float-to-integer cast saturates. Clippy's `cast_possible_truncation` is in the pedantic group.

## `mem::forget` to skip a destructor

`info`. It's safe but skips the destructor. The docs point to `ManuallyDrop`.

## `transmute`

`warning`. The docs call it incredibly unsafe and the last resort.

## `env::set_var` in a multithreaded program

`failure`. On every OS but Windows, the docs say the only sound option is not to call it. It's `unsafe` on the 2024 edition.

## A panic that can reach an `extern "C"` boundary

`failure`. `extern "C"` doesn't unwind, so the panic aborts the process. Use `extern "C-unwind"` when unwinding must cross.

## An `Rc` and `RefCell` cycle

`warning`. Rust doesn't catch it, and it leaks. Break it with `Weak`.
