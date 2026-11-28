# Features

## Stable in

Suggest one only when the project's Kotlin version is at least its release.

| Stable in | Feature                                                                                                      |
| --------- | ------------------------------------------------------------------------------------------------------------ |
| 2.4       | Context parameters, in place of the experimental context receivers                                           |
| 2.4       | Explicit backing fields, the `@all` meta-target, and the new defaulting of annotation use-site targets       |
| 2.4       | `kotlin.uuid.Uuid`. Generating V4 and V7 UUIDs is still experimental                                         |
| 2.3       | Nested type aliases, data-flow exhaustiveness checks for `when`, and `kotlin.time.Clock` and `Instant`       |
| 2.2       | Guard conditions in `when` branches, non-local `break` and `continue`, and multi-dollar string interpolation |
| 2.2       | `Base64` and `HexFormat`                                                                                     |
| 2.0       | The K2 compiler, on JVM, Native, Wasm, and JS. `enumEntries<T>()` in place of `enumValues<T>()`              |
| 1.9       | `data object`, and `entries` in place of an enum's `values()`                                                |
| 1.9       | The `..<` operator's standard library API. The operator itself has been stable since 1.8                     |
| 1.6       | The `Duration` API                                                                                           |
| 1.5       | Value classes, `@JvmInline value class`. The `inline class` modifier is deprecated                           |

## Still experimental in 2.4

- Explicit context arguments and callable references to functions with context parameters.
- Collection literals and `@IntroducedAt`.
- Name-based destructuring, behind `-Xname-based-destructuring`.
- Swift export is alpha, and Kotlin/Wasm is beta.
