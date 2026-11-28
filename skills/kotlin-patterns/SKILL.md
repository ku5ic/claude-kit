---
name: kotlin-patterns
description: Kotlin patterns for null safety, coroutines, context parameters, Java interop, and 2.2 to 2.4 removals. Load before any edit to a .kt or .kts file, however small, and for Kotlin questions.
---

# Kotlin patterns

Default assumption: Kotlin 2.4, released June 2026.

- A feature applies only when the project's Kotlin version has it stable. The feature table gives the release each became stable in.
- An experimental feature needs its compiler flag or opt-in and can change between releases. Never suggest one for code that ships without it.
- Spring is spring-boot-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                         | Read                                                     |
| ------------------------------------------------------------------------------ | -------------------------------------------------------- |
| Writing a `when`, an enum, a value class, or a feature from a recent release   | [reference/features.md](reference/features.md)           |
| Raising the Kotlin version, or changing the Kotlin Gradle plugin configuration | [reference/upgrades.md](reference/upgrades.md)           |
| Launching a coroutine, or calling suspending code from blocking code           | [reference/coroutines.md](reference/coroutines.md)       |
| Writing, changing, or reviewing Kotlin code                                    | [reference/anti-patterns.md](reference/anti-patterns.md) |
