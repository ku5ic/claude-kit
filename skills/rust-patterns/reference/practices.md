# Practices

From the Rust Book, the Reference, the std docs, the Cargo Book, and the Tokio docs.

## `[features] no_std = []`

`warning`. Features must be additive. Enabling one must not disable functionality, and any combination should be safe to enable. Use a `std` feature that enables `std`, not a `no_std` one.
