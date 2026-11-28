# kotlin-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Kotlin releases: https://kotlinlang.org/docs/releases.html
- Component stability: https://kotlinlang.org/docs/components-stability.html
- What's new in the next release: https://kotlinlang.org/docs/whatsnew-eap.html

### Version notes

Checked: 2026-11-28 against https://kotlinlang.org/docs/releases.html

- 2.4.21 (2026-10-08) is the current stable release. 2.4.0 shipped 2026-06-03 per the releases table and the GitHub release; the whatsnew24 page header says July 14, which the table gives as 2.4.10's date.
- 2.4: context parameters and explicit backing fields stable, K1 removed.
- 2.3 (2025-12-16): nested type aliases stable, Ant removed.
- 2.2 (2025-06-23): guard conditions, non-local `break` and `continue`, and multi-dollar interpolation stable; `kotlinOptions` an error.
- 2.5.0-RC2 (2026-11-25) is a release candidate. It makes the compiler need JDK 17 or later and lists name-based destructuring stable in `only-syntax` mode. Not yet guidance here.

## reference/features.md

### Claims

- Stable in, 2.4 rows, and Still experimental in 2.4: https://kotlinlang.org/docs/whatsnew24.html
- Stable in, 2.3 row: https://kotlinlang.org/docs/whatsnew23.html
- Stable in, 2.2 rows: https://kotlinlang.org/docs/whatsnew22.html
- Stable in, 2.0 row: https://kotlinlang.org/docs/whatsnew20.html
- Stable in, 1.9 rows: https://kotlinlang.org/docs/whatsnew19.html
- Stable in, `Duration`: https://kotlinlang.org/docs/whatsnew16.html
- Stable in, value classes: https://kotlinlang.org/docs/whatsnew15.html
- Still experimental, name-based destructuring: https://kotlinlang.org/docs/destructuring-declarations.html
- Still experimental, Kotlin/Wasm beta: https://kotlinlang.org/docs/components-stability.html

## reference/upgrades.md

### Claims

- 2.4 rows and deprecations: https://kotlinlang.org/docs/compatibility-guide-24.html and https://kotlinlang.org/docs/whatsnew24.html
- 2.3 rows and deprecations: https://kotlinlang.org/docs/compatibility-guide-23.html
- 2.2 rows and `-jvm-default`: https://kotlinlang.org/docs/compatibility-guide-22.html

## reference/coroutines.md

### Claims

- `GlobalScope`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/-global-scope/
- `runBlocking`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/run-blocking.html and https://kotlinlang.org/docs/coroutines-basics.html
- `Dispatchers.IO` and `Dispatchers.Default`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/-dispatchers/-i-o.html and https://kotlinlang.org/docs/coroutines-basics.html
- Cancellation is cooperative: https://kotlinlang.org/docs/coroutines-cancellation.html
- `async` failures: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/async.html
- `runTest` and suspend JUnit tests: https://docs.junit.org/6.1.3/writing-tests/test-classes-and-methods.html

## reference/anti-patterns.md

### Claims

- `CancellationException`, `NonCancellable`: https://kotlinlang.org/docs/coroutines-cancellation.html
- `GlobalScope`: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/-global-scope/
- `runBlocking` inside a suspend function: https://kotlinlang.org/api/kotlinx.coroutines/kotlinx-coroutines-core/kotlinx.coroutines/run-blocking.html
- Platform types: https://kotlinlang.org/docs/java-interop.html
- `!!`: https://kotlinlang.org/docs/null-safety.html
- `==` between arrays: https://kotlinlang.org/docs/arrays.html
- `===` on a `data object`: https://kotlinlang.org/docs/object-declarations.html
- `lateinit`: https://kotlinlang.org/docs/properties.html
- `data class` properties: https://kotlinlang.org/docs/data-classes.html
- `@Throws`: https://kotlinlang.org/docs/java-to-kotlin-interop.html
- Scope functions: https://kotlinlang.org/docs/scope-functions.html
