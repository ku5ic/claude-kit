# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: errors (`unwrap`, `catch_unwind`), unsafe code (`SAFETY`, `transmute`, uninitialized memory, `set_len`, `env::set_var`, FFI unwinding), async (locks across `.await`, blocking), numbers (overflow, `as`, floats), resources (`mem::forget`, `Rc` cycles, `Drop` panics, lock guards), and input (`Command`, files, `HashMap`).

## `.unwrap()` or `.expect(..)` on a library's fallible path

`warning`. `Result` is the default for a function that can fail; `unwrap` and `expect` suit examples, prototypes, and tests. An `expect` is fine where you've checked no `Err` can occur and its message says why.

Enforced by: Clippy `unwrap_used` and `expect_used`, off by default.

## `catch_unwind` as a try/catch

`warning`. It's not for general error handling, and it catches only unwinding panics, not ones that abort. Return a `Result`.

## An `unsafe` block without a `// SAFETY:` comment

`warning`. Each unsafe operation gets a comment starting with `SAFETY` saying how the rules are upheld.

Enforced by: Clippy `undocumented_unsafe_blocks`, off by default.

## `mem::transmute`

`warning`. The docs call it incredibly unsafe and the absolute last resort; both values must be valid at their types. Many uses have safer replacements.

Enforced by: rustc `unnecessary_transmutes`, on by default; Clippy `wrong_transmute`, `useless_transmute`, and `transmute_ptr_to_ref`, on by default.

## `mem::uninitialized()`, or `mem::zeroed()` for a reference or function pointer

`failure`. `uninitialized` is deprecated and immediate undefined behavior for nearly every type, integers included; zeroed references and function pointers are too. Use `MaybeUninit<T>`, and call `assume_init` only once it's fully initialized.

Enforced by: rustc `invalid_value`, on by default.

## `vec.set_len(n)` over uninitialized elements

`failure`. `set_len` keeps none of the type's invariants: `n` must be at most `capacity()` and the new elements initialized. Use `truncate`, `resize`, `extend`, or `clear`.

Enforced by: Clippy `uninit_vec`, on by default, for `set_len` right after `with_capacity`, `reserve`, `new`, or `default`.

## `env::set_var` in a multithreaded program

`failure`. On every OS but Windows, the only sound option is not to call `set_var` or `remove_var`; even std reads the environment, for DNS lookups among others. Pass a child its variables with `Command::env`.

Enforced by: rustc `deprecated_safe_2024` before the 2024 edition, off by default.

## A panic that can reach an `extern "C"` boundary

`failure`. A panic at a non-unwinding ABI boundary aborts the process, and whether destructors ran first is unspecified; a foreign unwind into `extern "C"` is undefined behavior. Use `extern "C-unwind"` when unwinding must cross.

## A lock guard held across `.await`

`failure`. A `std` `MutexGuard` held across an `.await` can easily deadlock, and a `RefCell` ref there risks a panic. Drop it before the `.await`, or use an async-aware lock.

Enforced by: Clippy `await_holding_lock` and `await_holding_refcell_ref`, on by default.

## Blocking work in an async task

`warning`. Tasks switch only at `.await` points, so a blocking call stalls every task on that thread. Use `spawn_blocking`, which can't be aborted, or a dedicated thread for long-lived work.

## Arithmetic that relies on overflow

`warning`. With overflow checks off, the release default, overflow wraps silently, and relying on it is an error. Use `wrapping_*`, `checked_*`, `overflowing_*`, or `saturating_*`.

Enforced by: rustc `arithmetic_overflow` for overflow it sees at compile time, on by default; Clippy `arithmetic_side_effects`, off by default.

## An `as` cast that can narrow

`warning`. A narrowing integer cast truncates, and a float-to-integer cast saturates, with `NaN` as `0`. Use `try_from`.

Enforced by: Clippy `cast_possible_truncation`, off by default.

## `a == b` on floats, or `sort_by` with `partial_cmp(..).unwrap()`

`info`. `NaN != NaN`, so floats implement `PartialEq` but not `Eq`. Use `total_cmp` for an ordering.

Enforced by: Clippy `float_cmp`, off by default.

## `mem::forget` to skip a destructor

`info`. It's safe but leaks, and `ManuallyDrop` is typically preferred. To leak memory on purpose, use `Box::leak`.

Enforced by: Clippy `mem_forget`, off by default.

## An `Rc` and `RefCell` cycle

`warning`. Rust doesn't catch it, and a cycle is never deallocated. Break it with `Weak`, such as for a child's pointer to its parent.

## A `Drop` impl that can panic

`warning`. `drop` may run during unwinding, and a panic there, a double panic, will likely abort the program.

## `let _ = mutex.lock();`

`failure`. `let _` drops the guard at once, so nothing after it is locked. Bind it to a named variable.

Enforced by: rustc `let_underscore_lock`, on by default.

## `Command::new("cmd.exe")` or a `.bat` file with untrusted arguments

`failure`. On Windows, `cmd.exe` and batch files decode arguments their own way and are vulnerable to malicious input, up to running arbitrary commands. Elsewhere `Command` passes each argument literally, with no shell.

## `if !path.exists() { File::create(path) }`

`warning`. Checking then creating is a time-of-check to time-of-use race. Use `File::create_new`, and keep the file open while you work on it.

## `HashMap::with_hasher(..)` keyed by untrusted input

`warning`. The default hasher resists HashDoS, and other hashers typically don't. Keep the default for keys an attacker controls.
