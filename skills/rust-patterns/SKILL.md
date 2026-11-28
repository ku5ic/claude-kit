---
name: rust-patterns
description: Rust patterns for the 2024 edition, recent stabilizations, error handling, unsafe code, async locks, and casts. Load before any edit to a .rs file or Cargo.toml, however small, and for Rust questions.
---

# Rust patterns

Default assumption: Rust 1.100, released November 2026, on the 2024 edition.

- A feature applies only when the project's toolchain has it. The feature table gives the release each became stable in.
- A new release ships every six weeks.
- Edition-only rules apply only when `Cargo.toml`'s `edition` is `"2024"`.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                             | Read                                                     |
| ---------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Using a feature from a recent release                                              | [reference/features.md](reference/features.md)           |
| Moving a crate to the 2024 edition, or writing `unsafe`, `extern`, or `static mut` | [reference/edition-2024.md](reference/edition-2024.md)   |
| Writing, changing, or reviewing Rust code                                          | [reference/anti-patterns.md](reference/anti-patterns.md) |
