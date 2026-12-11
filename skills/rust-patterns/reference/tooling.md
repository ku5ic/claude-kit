# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| rustc 1.100 lints | The warn-by-default and deny-by-default lists, `invalid_value` and `let_underscore_lock` among them | `unsafe_op_in_unsafe_fn` and `deprecated_safe_2024` before the 2024 edition | Every `cargo build` and `cargo check`; `[lints.rust]` in `Cargo.toml` |
| Clippy 0.1.100 | `correctness` at deny; `suspicious`, `style`, `complexity`, and `perf` at warn; the other groups off | `undocumented_unsafe_blocks`, `unwrap_used`, `expect_used`, `arithmetic_side_effects`, `cast_possible_truncation`, `float_cmp`, `mem_forget`, `allow_attributes_without_reason` | `cargo clippy`; `[lints.clippy]` in `Cargo.toml` |
| rustfmt 1.11.0 | `max_width` 100, the edition from `Cargo.toml` | None | `cargo fmt --all -- --check` |
| cargo-audit 0.23.0 | The RustSec advisory database against `Cargo.lock` | None | `cargo audit` |
| cargo-deny 0.22.2 | The advisories, bans, licenses, and sources checks | None | `cargo deny check` |
| Miri | Undefined behavior in the paths tests run: out-of-bounds access, use after free, uninitialized data, data races | None | `cargo +nightly miri test` |
