# kotlin-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Kotlin releases: https://kotlinlang.org/docs/releases.html and https://github.com/JetBrains/kotlin/releases
- Compatibility guides: https://kotlinlang.org/docs/compatibility-guide-25.html, -24, -23, -22, -21, -20
- What's new: https://kotlinlang.org/docs/whatsnew25.html, whatsnew24, whatsnew23, whatsnew22, whatsnew20
- Component stability: https://kotlinlang.org/docs/components-stability.html
- kotlinx.coroutines changes: https://raw.githubusercontent.com/Kotlin/kotlinx.coroutines/master/CHANGES.md and https://github.com/Kotlin/kotlinx.coroutines/releases

### Version notes

Checked: 2026-12-20 against https://kotlinlang.org/docs/releases.html and https://github.com/JetBrains/kotlin/releases/tag/v2.5.0

- 2.5.0 (2026-12-02): compiler needs JDK 17, Kotlin/Wasm stable, name-based destructuring stable in `only-syntax` mode, symmetric range equality, minimum AGP 8.8.2, the unused return value checker on.
- 2.4 (2.4.0 on 2026-06-03, 2.4.21 on 2026-10-08): context parameters and explicit backing fields stable, K1 removed, new annotation use-site defaulting.
- 2.3 (2025-12-16), 2.2 (2025-06-23), 2.1 (2024-11-27), 2.0 (2024-05-21).
- kotlinx.coroutines 1.11.0 (2026-05-08) is current; 1.10.0 (2024-12-19), 1.9.0 (2024-09-13), 1.8.0 (2024-02-15).

### Claims

- Default 2.5: https://kotlinlang.org/docs/releases.html

## reference/upgrades.md

### Claims

- 2.5 rows: https://kotlinlang.org/docs/compatibility-guide-25.html and https://kotlinlang.org/docs/whatsnew25.html
- ktlint 2.0: https://github.com/ktlint/ktlint/releases/tag/2.0.0
- 2.5 return value checker: https://kotlinlang.org/docs/unused-return-value-checker.html
- 2.4 rows: https://kotlinlang.org/docs/compatibility-guide-24.html and https://kotlinlang.org/docs/whatsnew24.html
- 2.4, context parameters replace context receivers: https://kotlinlang.org/docs/context-parameters.html
- 2.4, explicit backing fields: https://kotlinlang.org/docs/properties.html
- 2.3 rows: https://kotlinlang.org/docs/compatibility-guide-23.html
- 2.2 rows: https://kotlinlang.org/docs/compatibility-guide-22.html
- 2.1 rows: https://kotlinlang.org/docs/compatibility-guide-21.html
- 2.0 rows: https://kotlinlang.org/docs/whatsnew20.html, https://kotlinlang.org/docs/enum-classes.html, https://kotlinlang.org/docs/whatsnew19.html
- Coroutines rows: https://raw.githubusercontent.com/Kotlin/kotlinx.coroutines/master/CHANGES.md and https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-test/kotlinx.coroutines.test/run-test.html
- 2.5 Compose feature flags removed: https://api.github.com/repos/JetBrains/kotlin/releases/tags/v2.5.0

## reference/anti-patterns.md

### Claims

- `CancellationException`, `NonCancellable`, long loops: https://kotlinlang.org/docs/coroutines-cancellation.html and https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/-non-cancellable/
- `runCatching`, `SuspendFunSwallowedCancellation`, `SleepInsteadOfDelay`: https://detekt.dev/docs/1.23.8/rules/coroutines
- `GlobalScope`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/-global-scope/
- `runBlocking`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/run-blocking.html
- A `Job` argument, unawaited `async`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/async.html
- `CoroutineExceptionHandler`: https://kotlinlang.org/docs/exception-handling.html
- `Dispatchers.Unconfined`: https://kotlinlang.org/docs/coroutine-context-and-dispatchers.html
- Closeable values from scoped builders: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/coroutine-scope.html
- Flow exception transparency and context: https://kotlinlang.org/docs/coroutines-flow.html
- `@Volatile`: https://kotlinlang.org/docs/shared-mutable-state-and-concurrency.html
- `Mutex`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines.sync/-mutex/
- Platform types: https://kotlinlang.org/docs/java-interop.html
- `!!`: https://kotlinlang.org/docs/null-safety.html
- `as`: https://kotlinlang.org/docs/typecasts.html
- `==` between arrays: https://kotlinlang.org/docs/arrays.html
- `===` on a `data object`: https://kotlinlang.org/docs/object-declarations.html
- `equals` and `hashCode`: https://kotlinlang.org/docs/equality.html
- `lateinit`: https://kotlinlang.org/docs/properties.html
- `data class` properties: https://kotlinlang.org/docs/data-classes.html
- Exceptions as objects: https://kotlinlang.org/docs/exceptions.html
- `@Throws`: https://kotlinlang.org/docs/java-to-kotlin-interop.html
- Scope functions: https://kotlinlang.org/docs/scope-functions.html
- detekt rule defaults: https://detekt.dev/docs/1.23.8/rules/potential-bugs, https://detekt.dev/docs/1.23.8/rules/complexity, https://raw.githubusercontent.com/detekt/detekt/v1.23.8/detekt-core/src/main/resources/default-detekt-config.yml

## reference/practices.md

### Claims

- Experimental opt-in: https://kotlinlang.org/docs/components-stability.html
- Custom scopes: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/-coroutine-scope/
- `Dispatchers.IO` and `Default`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/-dispatchers/-i-o.html and https://kotlinlang.org/docs/coroutines-basics.html
- `InjectDispatcher`: https://detekt.dev/docs/1.23.8/rules/coroutines
- `runInterruptible`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/with-timeout.html
- `withContext(NonCancellable)`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/with-context.html
- Read-only collections: https://kotlinlang.org/docs/collections-overview.html
- `require`, `check`, `use`: https://kotlinlang.org/docs/exceptions.html
- Library visibility: https://kotlinlang.org/docs/coding-conventions.html
- `runTest`, `backgroundScope`, `StandardTestDispatcher`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-test/kotlinx.coroutines.test/run-test.html and https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-test/kotlinx.coroutines.test/-standard-test-dispatcher.html
- JUnit suspend tests: https://docs.junit.org/6.1.3/writing-tests/test-classes-and-methods.html

## reference/tooling.md

### Claims

- detekt 1.23.8, default config, type resolution: https://github.com/detekt/detekt/releases/tag/v1.23.8, https://detekt.dev/docs/introduction/configurations, https://detekt.dev/docs/gettingstarted/gradle
- ktlint 2.0.0: https://github.com/ktlint/ktlint/releases/tag/2.0.0 and https://ktlint.github.io/ktlint/latest/rules/code-styles/
- Compiler options, JSR-305, JSpecify: https://kotlinlang.org/docs/gradle-compiler-options.html, https://kotlinlang.org/docs/java-interop.html, https://kotlinlang.org/docs/compatibility-guide-21.html
- Explicit API mode: https://kotlinlang.org/docs/whatsnew14.html
