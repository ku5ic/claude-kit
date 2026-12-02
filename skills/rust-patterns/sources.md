# rust-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Release notes: https://raw.githubusercontent.com/rust-lang/rust/master/RELEASES.md
- Release blog: https://blog.rust-lang.org/
- Release cadence: https://doc.rust-lang.org/book/appendix-07-nightly-rust.html
- Edition Guide: https://doc.rust-lang.org/edition-guide/
- `rust-version`: https://doc.rust-lang.org/cargo/reference/rust-version.html

### Version notes

Checked: 2026-12-02 against https://raw.githubusercontent.com/rust-lang/rust/master/RELEASES.md

- 1.100.1 (2026-11-27), after 1.100.0 (2026-11-12): the never type is stable, and its fallback is `!` on every edition. 1.101 isn't out.
- 1.97 to 1.99: `std::char` constants and the legacy integral modules deprecated.
- 1.85 (2025-02-20): the 2024 edition and async closures.

### Claims

- Default 1.100 and the dates: https://raw.githubusercontent.com/rust-lang/rust/master/RELEASES.md and https://blog.rust-lang.org/2026/11/12/Rust-1.100.0/
- Six-week cadence: https://doc.rust-lang.org/book/appendix-07-nightly-rust.html
- Gating on `rust-version`: https://doc.rust-lang.org/cargo/reference/rust-version.html

## reference/upgrades.md

### Claims

- 1.100 never type and its fallback: https://blog.rust-lang.org/2026/11/12/Rust-1.100.0/ and https://doc.rust-lang.org/edition-guide/rust-2024/never-type-fallback.html
- 1.100 `cargo install`, 1.99 integral modules, 1.97 `std::char`, 1.96, 1.95, 1.89, 1.88, 1.86, 1.85, 1.84, 1.82, 1.81, 1.80, and 1.75 rows: https://raw.githubusercontent.com/rust-lang/rust/master/RELEASES.md
- 1.78 precondition checks: https://blog.rust-lang.org/2024/05/02/Rust-1.78.0/
- 1.82 `addr_of!` soft-deprecated: https://doc.rust-lang.org/std/ptr/macro.addr_of.html
- 1.81 `#[expect]`: https://doc.rust-lang.org/reference/attributes/diagnostics.html
- 2024 `impl Trait` capture: https://doc.rust-lang.org/edition-guide/rust-2024/rpit-lifetime-capture.html
- 2024 `unsafe extern` and unsafe attributes: https://doc.rust-lang.org/edition-guide/rust-2024/unsafe-extern.html and https://doc.rust-lang.org/edition-guide/rust-2024/unsafe-attributes.html
- 2024 newly unsafe functions: https://doc.rust-lang.org/edition-guide/rust-2024/newly-unsafe-functions.html
- 2024 `static mut`: https://doc.rust-lang.org/edition-guide/rust-2024/static-mut-references.html and https://doc.rust-lang.org/book/ch20-01-unsafe-rust.html
- 2024 `unsafe_op_in_unsafe_fn`: https://doc.rust-lang.org/edition-guide/rust-2024/unsafe-op-in-unsafe-fn.html
- 2024 temporaries: https://doc.rust-lang.org/edition-guide/rust-2024/temporary-if-let-scope.html and https://doc.rust-lang.org/edition-guide/rust-2024/temporary-tail-expr-scope.html
- 2024 `Box<[T]>`: https://doc.rust-lang.org/edition-guide/rust-2024/intoiterator-box-slice.html
- 2024 `gen`, `expr`, match ergonomics: https://doc.rust-lang.org/edition-guide/rust-2024/gen-keyword.html, https://doc.rust-lang.org/edition-guide/rust-2024/macro-fragment-specifiers.html, https://doc.rust-lang.org/edition-guide/rust-2024/match-ergonomics.html
- 2024 prelude: https://doc.rust-lang.org/edition-guide/rust-2024/prelude.html
- 2024 resolver and manifest keys: https://doc.rust-lang.org/edition-guide/rust-2024/cargo-resolver.html and https://doc.rust-lang.org/edition-guide/rust-2024/cargo-table-key-names.html
- 1.100, `box` patterns are no longer syntactically allowed: https://raw.githubusercontent.com/rust-lang/rust/master/RELEASES.md

## reference/anti-patterns.md

### Claims

- `unwrap` and `expect`: https://doc.rust-lang.org/book/ch09-03-to-panic-or-not-to-panic.html
- `catch_unwind`: https://doc.rust-lang.org/std/panic/fn.catch_unwind.html
- `SAFETY` comments: https://doc.rust-lang.org/book/ch20-01-unsafe-rust.html
- `transmute`: https://doc.rust-lang.org/std/mem/fn.transmute.html
- Uninitialized memory: https://doc.rust-lang.org/std/mem/fn.uninitialized.html, https://doc.rust-lang.org/std/mem/fn.zeroed.html, https://doc.rust-lang.org/std/mem/union.MaybeUninit.html
- `set_len`: https://doc.rust-lang.org/std/vec/struct.Vec.html
- `env::set_var`: https://doc.rust-lang.org/std/env/fn.set_var.html
- `extern "C"` and panics: https://doc.rust-lang.org/reference/items/functions.html and https://doc.rust-lang.org/nomicon/ffi.html
- Locks across `.await`: https://github.com/rust-lang/rust-clippy/blob/rust-1.100.0/clippy_lints/src/await_holding_invalid.rs and https://docs.rs/tokio/latest/tokio/sync/struct.Mutex.html
- Blocking in async: https://docs.rs/tokio/latest/tokio/task/index.html and https://docs.rs/tokio/latest/tokio/task/fn.spawn_blocking.html
- Overflow: https://doc.rust-lang.org/book/ch03-02-data-types.html and https://doc.rust-lang.org/cargo/reference/profiles.html
- `as` casts: https://doc.rust-lang.org/reference/expressions/operator-expr.html
- Floats: https://doc.rust-lang.org/std/cmp/trait.PartialEq.html and https://doc.rust-lang.org/std/primitive.f64.html
- `mem::forget`: https://doc.rust-lang.org/std/mem/fn.forget.html
- `Rc` cycles: https://doc.rust-lang.org/book/ch15-06-reference-cycles.html and https://doc.rust-lang.org/std/rc/index.html
- `Drop` panics: https://doc.rust-lang.org/std/ops/trait.Drop.html
- `let _ = mutex.lock()`: https://doc.rust-lang.org/rustc/lints/listing/deny-by-default.html
- `Command` on Windows: https://doc.rust-lang.org/std/process/struct.Command.html
- TOCTOU: https://doc.rust-lang.org/std/fs/index.html
- `HashMap` hashers: https://doc.rust-lang.org/std/collections/struct.HashMap.html
- Enforced by, rustc lint levels: https://doc.rust-lang.org/rustc/lints/listing/warn-by-default.html, https://doc.rust-lang.org/rustc/lints/listing/deny-by-default.html, https://doc.rust-lang.org/rustc/lints/listing/allowed-by-default.html
- Enforced by, Clippy groups at 1.100: https://clippy.rust-lang.org/rust-1.100.0/index.html and the lint sources at https://github.com/rust-lang/rust-clippy/tree/rust-1.100.0/clippy_lints/src

## reference/practices.md

### Claims

- Small `unsafe` blocks: https://doc.rust-lang.org/book/ch20-01-unsafe-rust.html
- `reason` and `#[expect]`: https://doc.rust-lang.org/reference/attributes/diagnostics.html
- `assert!` and `debug_assert!`: https://doc.rust-lang.org/std/macro.assert.html and https://doc.rust-lang.org/std/macro.debug_assert.html
- `std` mutex in async: https://docs.rs/tokio/latest/tokio/sync/struct.Mutex.html
- Additive features: https://doc.rust-lang.org/cargo/reference/features.html
- `rust-version`: https://doc.rust-lang.org/cargo/reference/rust-version.html
- `Cargo.lock`: https://doc.rust-lang.org/cargo/faq.html and https://doc.rust-lang.org/cargo/guide/cargo-toml-vs-cargo-lock.html

## reference/tooling.md

### Claims

- rustc lints: https://doc.rust-lang.org/rustc/lints/listing/index.html and https://doc.rust-lang.org/rustc/lints/groups.html; `[lints]`: https://doc.rust-lang.org/cargo/reference/manifest.html
- Clippy 0.1.100 and its groups: https://raw.githubusercontent.com/rust-lang/rust-clippy/rust-1.100.0/Cargo.toml and https://doc.rust-lang.org/clippy/
- rustfmt 1.11.0: https://raw.githubusercontent.com/rust-lang/rustfmt/master/CHANGELOG.md and https://raw.githubusercontent.com/rust-lang/rustfmt/master/Configurations.md
- cargo-audit 0.23.0: https://github.com/rustsec/rustsec/releases and https://github.com/rustsec/rustsec/tree/main/cargo-audit
- cargo-deny 0.22.2: https://raw.githubusercontent.com/EmbarkStudios/cargo-deny/main/CHANGELOG.md and https://embarkstudios.github.io/cargo-deny/cli/check.html
- Miri: https://github.com/rust-lang/miri; its version could not verify, since it ships as a nightly component
