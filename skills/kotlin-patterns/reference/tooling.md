# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| detekt 1.23.8 | Its `default-detekt-config.yml`, which fails the build on any issue; type resolution, which rules such as `HasPlatformType` need, works only in `detektMain`, `detektTest`, and the other predefined tasks. 2.0 is still an alpha | `GlobalCoroutineUsage`, `SuspendFunSwallowedCancellation`, `NestedScopeFunctions` | `./gradlew detektMain`, plugin `io.gitlab.arturbosch.detekt`, `buildUponDefaultConfig = true` |
| ktlint 2.0.0, needs Java 17, Maven group `io.github.ktlint.core` in place of `com.pinterest.ktlint` | The `standard` rule set in the `ktlint_official` style: formatting, no correctness rules | None | `ktlint`, `ktlint --format` |
| Kotlin compiler 2.5.0 | Warnings don't fail the build; Java's JSR-305 annotations warn on misuse, JSpecify's are errors | `-Xjsr305=strict` for JSR-305 nullability, `explicitApi()` in a library | `compilerOptions {}` and `kotlin { explicitApi() }` in Gradle |
