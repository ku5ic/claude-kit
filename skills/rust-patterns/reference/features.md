# Features

Suggest one only when the project's toolchain is at least its release.

| Stable in | Feature                                                                                   |
| --------- | ----------------------------------------------------------------------------------------- |
| 1.100     | The never type `!`. `DropGuard`                                                           |
| 1.96      | `assert_matches!` and `debug_assert_matches!`                                             |
| 1.95      | `cfg_select!`. `if let` guards in `match` arms                                            |
| 1.94      | `array_windows`                                                                           |
| 1.88      | Let chains, on the 2024 edition only                                                      |
| 1.86      | Trait upcasting                                                                           |
| 1.85      | Async closures. The 2024 edition                                                          |
| 1.84      | The MSRV-aware dependency resolver                                                        |
| 1.82      | Precise capturing `use<..>`. `unsafe extern` blocks. `&raw`. `Option::is_none_or`         |
| 1.81      | `#[expect(lint)]`, which warns when the lint it expects never fires. `core::error::Error` |
| 1.80      | `LazyCell` and `LazyLock`                                                                 |
| 1.79      | Inline `const {}` blocks. Associated-type bounds                                          |
| 1.78      | The `#[diagnostic]` namespace, with `on_unimplemented`                                    |
| 1.75      | `async fn` and return-position `impl Trait` in traits                                     |

- `allow`, `expect`, `warn`, `deny`, and `forbid` all take `reason = "..."`.
- `assert!`, `assert_eq!`, and `assert_ne!` run in release builds too. `debug_assert!` and its siblings run only in builds without optimizations, by default.
