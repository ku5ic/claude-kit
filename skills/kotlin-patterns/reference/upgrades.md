# Upgrades

What Kotlin removed or turned into errors since 2.2. Check the project's Kotlin version before applying a row.

## Errors and removals

| In  | Change                                                                                                                       |
| --- | ---------------------------------------------------------------------------------------------------------------------------- |
| 2.4 | K1 is gone, and `-language-version=1.9` is an error                                                                          |
| 2.4 | The `kotlin-android-extensions` plugin ID is removed, and the `kotlinArtifacts` API with it                                  |
| 2.4 | Many 2.2 and 2.3 warnings are errors, among them array literals outside annotations and `inline` on enum entries             |
| 2.4 | The Compose compiler's `StrongSkipping` and `IntrinsicRemember` flags are errors. The minimum Android Gradle plugin is 8.5.2 |
| 2.3 | `-language-version=1.8` is removed, and 1.9 is removed outside the JVM. Ant support is removed                               |
| 2.2 | `kotlinOptions {}` in the Gradle plugin is an error. Use `compilerOptions {}`                                                |
| 2.2 | `-language-version` 1.6 and 1.7 are errors, and the `kotlin-android-extensions` plugin's code is removed                     |

## Deprecated

- 2.4: `kotlin.io.readLine()`, in favor of `readln()` and `readlnOrNull()`. Property references to `javaClass`. `-Xpartial-linkage`.
- 2.3: the `kotlin-android` plugin with Android Gradle plugin 9.0 or later, and `testApi`.
- 2.2: `-Xjvm-default`. The stable `-jvm-default` option now defaults to `enable`. `-jvm-default=disable` restores the old behavior.
