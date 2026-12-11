# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 1.100 | `box` patterns are no longer syntactically allowed | Match on the dereferenced value |
| 1.100 | The never type `!` is stable, `Infallible` is an alias for it, and its fallback is `!` on every edition, not `()`. Rare code changes behavior or becomes unreachable | Specify the type explicitly where inference relied on the `()` fallback |
| 1.100 | `cargo install` uses the lockfile in the `.crate` tarball, and `--locked` is a no-op | Drop `--locked` from install scripts |
| 1.99 | The legacy integral modules are fully deprecated | `i32::MAX` in place of `std::i32::MAX` |
| 1.97 | The `std::char` constants and functions are deprecated | The replacement each deprecation warning names |
| 1.96 | `assert_matches!` and `debug_assert_matches!` | `assert_matches!(result, Ok(_))` |
| 1.95 | `if let` guards on `match` arms, and `cfg_select!` | `Some(x) if let Ok(y) = parse(x) =>` |
| 1.89 | `missing_fragment_specifier` is an error on every edition | Give every `macro_rules!` metavariable a fragment specifier |
| 1.88 | Let chains, on the 2024 edition | `if let Some(x) = a && x > 0` |
| 1.86 | Trait upcasting: `&dyn Sub` coerces to `&dyn Super` | Coerce directly |
| 1.85 | Async closures, `async \|\| {}` | `async \|\| { .. }` |
| 2024 edition | `impl Trait` in return position captures every generic parameter in scope | Narrow it with `use<..>` |
| 2024 edition | An `extern` block needs `unsafe extern`, and `export_name`, `link_section`, and `no_mangle` need `#[unsafe(...)]` | `cargo fix --edition`, then review each attribute by hand |
| 2024 edition | `std::env::set_var`, `remove_var`, and `CommandExt::before_exec` are `unsafe` | Wrap each call in `unsafe` with a `// SAFETY:` comment; `pre_exec` over `before_exec` |
| 2024 edition | A reference to a `static mut` is denied (`static_mut_refs`), and warned before 2024 | `&raw const` or `&raw mut`, or an atomic or `Mutex` |
| 2024 edition | `unsafe_op_in_unsafe_fn` warns, so an unsafe operation in an `unsafe fn` needs its own `unsafe` block | An `unsafe {}` block around each operation |
| 2024 edition | A temporary in an `if let` scrutinee drops before the `else`, and one in a block's tail expression drops before the block's locals | Check code that relied on a guard living through the `else` or the tail |
| 2024 edition | `into_iter()` on a `Box<[T]>` yields values, not references | `.iter()` where references are wanted |
| 2024 edition | `gen` is reserved, `expr` fragments also match `const` and `_`, and match ergonomics reject `mut`, `&`, and `&mut` where the default binding mode isn't move | `r#gen`; `expr_2021` for the old fragment; drop the redundant modifiers |
| 2024 edition | `Future` and `IntoFuture` join the prelude, so a trait method named like theirs, such as `poll`, becomes ambiguous | Fully qualified syntax |
| 2024 edition | `edition = "2024"` implies `resolver = "3"`, which prefers dependency versions compatible with `rust-version`, and the underscore manifest keys are removed | Set `resolver = "3"` in a virtual workspace; `default-features`, `dev-dependencies`, `[package]` |
| 1.84 | The `wasm32-wasi` target is removed | `wasm32-wasip1` |
| 1.82 | `&raw const` and `&raw mut`, and `addr_of!` is soft-deprecated | `&raw const x` in place of `ptr::addr_of!(x)` |
| 1.81 | `#[expect(lint)]` warns when the lint it expects isn't emitted | In place of `#[allow(lint)]` |
| 1.81 | A panic that escapes an `extern "C"` function aborts | `extern "C-unwind"` where unwinding must cross |
| 1.81 | The new sort implementations may panic when `Ord`, or the comparison function, isn't a total order | Make the comparison a total order, such as `f64::total_cmp` |
| 1.80 | `LazyCell` and `LazyLock` | `static X: LazyLock<T> = LazyLock::new(..)` for a lazily initialized static |
| 1.80 | Cargo always passes `--check-cfg`, so an unknown `cfg` name or value warns (`unexpected_cfgs`) | Fix the misspelled `cfg`, or declare the custom one |
| 1.78 | Unsafe precondition checks in std follow the build's debug assertions, on by default in debug and test builds | Treat a new panic there as undefined behavior to fix |
| 1.75 | `async fn` and return-position `impl Trait` in traits | Write them in the trait directly |
