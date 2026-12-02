# Practices

From the Rust Book, the Reference, the std docs, the Cargo Book, and the Tokio docs.

## `unsafe { .. }` around one operation

`info`. Keep `unsafe` blocks small, and enclose the unsafe code in a safe abstraction with a safe API.

## `#[expect(clippy::too_many_lines, reason = "..")]` over `#[allow(..)]`

`info`. Every lint attribute takes `reason`. `expect` also warns, through `unfulfilled_lint_expectations`, when the lint stops firing, so a stale suppression shows.

Enforced by: Clippy `allow_attributes_without_reason`, off by default.

## `debug_assert!` in place of `assert!`

`info`. `assert!` runs in release builds too; `debug_assert!` runs only without optimizations by default. Switch only after profiling, and only in safe code.

## `std::sync::Mutex` in async code

`info`. The ordinary `std` mutex is fine and often preferred in async code. Use `tokio::sync::Mutex` only when the lock must be held across an `.await`.

## `[features] no_std = []`

`warning`. Features must be additive. Enabling one must not disable functionality, and any combination should be safe to enable. Use a `std` feature that enables `std`, not a `no_std` one.

## `rust-version` in `Cargo.toml`

`info`. It declares the oldest toolchain the package supports, and Cargo reports an error on an older one. `cargo add` and the 2024 resolver pick dependency versions compatible with it.

## `Cargo.lock` in version control

`info`. `cargo new` tracks it, and the Cargo guide says to check it in when in doubt. It doesn't affect the package's consumers, only `Cargo.toml` does.
