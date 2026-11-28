# rust-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Release notes: https://raw.githubusercontent.com/rust-lang/rust/master/RELEASES.md
- Release cadence: https://doc.rust-lang.org/book/appendix-07-nightly-rust.html
- Edition Guide: https://doc.rust-lang.org/edition-guide/

### Version notes

Checked: 2026-11-28 against https://raw.githubusercontent.com/rust-lang/rust/master/RELEASES.md

- 1.100.1 (2026-11-27), after 1.100.0 (2026-11-12): the never type is stable, and its fallback no longer depends on the edition. 1.101 is due 2026-12-24.
- 1.85 (2025-02-20): the 2024 edition and async closures.

## reference/features.md

### Claims

- 1.100: https://blog.rust-lang.org/2026/11/12/Rust-1.100.0/
- 1.96: https://blog.rust-lang.org/2026/05/28/Rust-1.96.0/
- 1.95: https://blog.rust-lang.org/2026/04/16/Rust-1.95.0/
- 1.94: https://blog.rust-lang.org/2026/03/05/Rust-1.94.0/
- 1.88: https://blog.rust-lang.org/2025/06/26/Rust-1.88.0/
- 1.86: https://blog.rust-lang.org/2025/04/03/Rust-1.86.0/
- 1.85: https://blog.rust-lang.org/2025/02/20/Rust-1.85.0/
- 1.84: https://blog.rust-lang.org/2025/01/09/Rust-1.84.0/
- 1.82: https://blog.rust-lang.org/2024/10/17/Rust-1.82.0/
- 1.81: https://blog.rust-lang.org/2024/09/05/Rust-1.81.0/
- 1.80: https://blog.rust-lang.org/2024/07/25/Rust-1.80.0/
- 1.79: https://blog.rust-lang.org/2024/06/13/Rust-1.79.0/
- 1.78: https://blog.rust-lang.org/2024/05/02/Rust-1.78.0/
- 1.75: https://blog.rust-lang.org/2023/12/28/Rust-1.75.0/
- Lint attributes and `reason`: https://doc.rust-lang.org/reference/attributes/diagnostics.html
- Assertions: https://doc.rust-lang.org/stable/std/macro.assert.html and https://doc.rust-lang.org/stable/std/macro.debug_assert.html

## reference/edition-2024.md

### Claims

- Resolver: https://doc.rust-lang.org/edition-guide/rust-2024/cargo-resolver.html
- `impl Trait` capture: https://doc.rust-lang.org/edition-guide/rust-2024/rpit-lifetime-capture.html
- `unsafe extern`: https://doc.rust-lang.org/edition-guide/rust-2024/unsafe-extern.html
- Unsafe attributes: https://doc.rust-lang.org/edition-guide/rust-2024/unsafe-attributes.html
- `gen`: https://doc.rust-lang.org/edition-guide/rust-2024/gen-keyword.html
- `if let` temporaries: https://doc.rust-lang.org/edition-guide/rust-2024/temporary-if-let-scope.html
- Tail-expression temporaries: https://doc.rust-lang.org/edition-guide/rust-2024/temporary-tail-expr-scope.html
- `Box<[T]>`: https://doc.rust-lang.org/edition-guide/rust-2024/intoiterator-box-slice.html
- `static mut`: https://doc.rust-lang.org/edition-guide/rust-2024/static-mut-references.html
- Newly unsafe functions: https://doc.rust-lang.org/edition-guide/rust-2024/newly-unsafe-functions.html
- `unsafe_op_in_unsafe_fn`: https://doc.rust-lang.org/edition-guide/rust-2024/unsafe-op-in-unsafe-fn.html
- Never-type fallback: https://doc.rust-lang.org/edition-guide/rust-2024/never-type-fallback.html

## reference/anti-patterns.md

### Claims

- `unwrap` and `expect`: https://doc.rust-lang.org/book/ch09-03-to-panic-or-not-to-panic.html
- `undocumented_unsafe_blocks`: https://raw.githubusercontent.com/rust-lang/rust-clippy/master/clippy_lints/src/undocumented_unsafe_blocks.rs
- `await_holding_lock`: https://raw.githubusercontent.com/rust-lang/rust-clippy/master/clippy_lints/src/await_holding_invalid.rs
- Blocking in async: https://docs.rs/tokio/latest/tokio/#cpu-bound-tasks-and-blocking-code
- Overflow: https://doc.rust-lang.org/book/ch03-02-data-types.html
- `as` casts: https://doc.rust-lang.org/reference/expressions/operator-expr.html and https://raw.githubusercontent.com/rust-lang/rust-clippy/master/clippy_lints/src/casts/mod.rs
- `mem::forget`: https://doc.rust-lang.org/stable/std/mem/fn.forget.html
- `transmute`: https://doc.rust-lang.org/stable/std/mem/fn.transmute.html
- `env::set_var`: https://doc.rust-lang.org/stable/std/env/fn.set_var.html
- `extern "C"` and panics: https://doc.rust-lang.org/reference/items/functions.html
- `Rc` cycles: https://doc.rust-lang.org/book/ch15-06-reference-cycles.html
