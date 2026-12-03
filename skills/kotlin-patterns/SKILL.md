---
name: kotlin-patterns
description: Kotlin patterns for coroutines, cancellation, flows, null safety, Java interop, and 2.0 to 2.5 changes. Load before any edit to a .kt or .kts file, however small, and for Kotlin questions.
---

# Kotlin patterns

Default assumption: Kotlin 2.5, per the Kotlin releases page. 2.5.0 shipped 2026-12-02; 2.4.21 is the last 2.4 patch.

A row applies when the project's Kotlin Gradle plugin version is at least the row's version, or for a coroutines row, its `kotlinx-coroutines-core` version.

Spring is spring-boot-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                              | Read                                                     |
| ----------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing Kotlin code, or raising the Kotlin, Gradle plugin, or coroutines version    | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Kotlin code                                         | [reference/anti-patterns.md](reference/anti-patterns.md) |
| Writing Kotlin code, a coroutine scope, a library's public API, or a coroutine test | [reference/practices.md](reference/practices.md)         |
| Configuring detekt, ktlint, or the compiler's options                               | [reference/tooling.md](reference/tooling.md)             |
