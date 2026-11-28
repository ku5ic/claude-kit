# The 2024 edition

Stable since 1.85. `edition = "2024"` also sets `resolver = "3"`.

- `impl Trait` in return position captures every generic parameter in scope. Narrow it with `use<..>`.
- An `extern` block is written `unsafe extern`.
- `export_name`, `link_section`, and `no_mangle` are written `#[unsafe(...)]`.
- `gen` is a reserved keyword.
- A temporary in an `if let` condition is dropped before the `else` branch.
- A temporary in a block's tail expression is dropped before the block's locals.
- `into_iter()` on a `Box<[T]>` changes meaning.
- A reference to a `static mut` is denied by default (`static_mut_refs`).
- `std::env::set_var`, `std::env::remove_var`, and `CommandExt::before_exec` are `unsafe`. The `deprecated_safe_2024` lint migrates calls.
- `unsafe_op_in_unsafe_fn` warns by default.
- From 1.100 the never type falls back to `!` on every edition, not only 2024.
