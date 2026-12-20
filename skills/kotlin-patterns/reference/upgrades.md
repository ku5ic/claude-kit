# Upgrades

Kotlin rows follow the Kotlin Gradle plugin version; `kotlinx.coroutines` rows follow `kotlinx-coroutines-core`, and a ktlint row ktlint's own version.

| Since | Change | Do instead |
| --- | --- | --- |
| ktlint 2.0 | The Maven group is `io.github.ktlint.core`, not `com.pinterest.ktlint`, and the rule `context-receiver-list-wrapping` is `context-parameter-list-wrapping` | Change the dependency's group, and the rule's name in `.editorconfig` |
| 2.5 | The unused return value checker is on by default in `check` mode, and warns when the result of a marked function, most of the standard library included, is ignored | Use the result, assign it to `_`, or mark your own function `@IgnorableReturnValue` |
| 2.5 | A nullable operand is no longer smart cast to non-null after `==` or `===` with a type parameter or Java flexible type | An explicit null check |
| 2.5 | Errors now: conflicting inherited `toString()`, `equals()`, or `hashCode()`, an upper bound violated in `as` and `is`, and changing a Java collection annotated `@Unmodifiable` or `@UnmodifiableView` | Override the function; fix the type; copy the collection |
| 2.5 | In Kotlin/JS, a failing cast of `null` throws `NullPointerException`, not `ClassCastException` | Update code that catches the old one |
| 2.5 | The compiler needs JDK 17 or later to run, `-language-version` 2.0 and 2.1 are gone, 2.2 warns, and the minimum Android Gradle plugin is 8.8.2 | Run Gradle or `kotlinc` on JDK 17+, and raise `-language-version` |
| 2.5 | `1..2 == 1..2 step 1` is now true; iterable ranges compare with progressions by `equals()` and `hashCode()`, where the result used to depend on operand order | Check code that compared ranges with progressions |
| 2.5 | Calling `StringBuilder.append(obj = ...)` with the named argument is an error | Pass the argument positionally |
| 2.5 | The Compose compiler feature flags `StrongSkipping` and `IntrinsicRemember` are removed | Delete them from the Compose compiler configuration |
| 2.4 | K1 is gone, and `-language-version=1.9` is an error | Build with K2 |
| 2.4 | An annotation with no use-site target applies to `param` and `property` where both apply, and to `field` only where `property` doesn't, which changes annotation processing and reflection | Write the target, as in `@param:Annotation`, or set `-Xannotation-default-target=first-only` |
| 2.4 | Context parameters are stable and replace the experimental context receivers | Migrate `context(...)` receivers to context parameters |
| 2.4 | Explicit backing fields are stable | `val items: List<String> field = mutableListOf()` over a private `_items` behind a public getter |
| 2.4 | Array literals outside annotations and `inline` on enum entries are errors, among other 2.2 and 2.3 warnings | `arrayOf(...)` outside annotations; remove `inline` from enum entries |
| 2.4 | `Random.nextDouble(until)` requires a finite bound | Pass a finite `until` |
| 2.4 | `kotlin.io.readLine()` and property references to `javaClass` are deprecated | `readln()` for `readLine()!!`, `readlnOrNull()` for `readLine()` |
| 2.4 | The `kotlin-android-extensions` plugin ID and the `kotlinArtifacts` API are removed; the minimum Android Gradle plugin is 8.5.2 | Remove the plugin ID and the `kotlinArtifacts` calls |
| 2.3 | `Iterable.intersect()` and `subtract()` test each receiver element and compare with `Any::equals`, even when the argument uses referential equality | Check calls that passed an identity-based collection, such as `IdentityHashMap.keys` |
| 2.3 | `return` inside an expression body with no explicit return type is deprecated; it's an error in 2.5 | Declare the return type, or use a block body |
| 2.3 | `-language-version=1.8` is an error, 1.9 is an error outside the JVM, and Ant support is removed | Raise `-language-version`; build with Gradle or Maven |
| 2.3 | The `kotlin-android` plugin is deprecated with Android Gradle plugin 9.0 or later, and the `testApi` configuration is deprecated | Drop the plugin; AGP 9.0 has built-in Kotlin support. 2.5 warns on every AGP version |
| 2.2 | `-jvm-default` defaults to `enable`, so interface methods compile to JVM default methods; `-Xjvm-default` is deprecated | `-jvm-default=disable` restores the old behavior |
| 2.2 | `kotlinOptions {}` is an error, and `KotlinCompileTool.setSource()` replaces sources instead of adding them | `compilerOptions {}`; `source()` to add sources |
| 2.1 | Nullability mismatches from JSpecify annotations (`@NonNull`, `@Nullable`, `@NullMarked`) are errors | Fix the call site's nullability |
| 2.1 | Reading a `Map.Entry` after its map was structurally modified throws `ConcurrentModificationException` | Finish reading entries before modifying the map |
| 2.1 | `toLowerCase()`, `toUpperCase()`, and `appendln()` are errors | `lowercase()`, `uppercase()`, `appendLine()` |
| 2.0 | K2 is the default compiler, and lambdas compile with `invokedynamic`: they aren't serializable and `toString()` prints a generated class name | `@JvmSerializableLambda` on a lambda that's serialized, or `-Xlambdas=class` for the module |
| 2.0 | `enumEntries<T>()` is stable; `enumValues<T>()` allocates a new array on every call | `enumEntries<T>()`, and `MyEnum.entries` over `values()` |
| coroutines 1.11 | Using a `CoroutineDispatcher` as a coroutine context key is deprecated | `coroutineContext[ContinuationInterceptor]` |
| coroutines 1.8.0 | `runTest`'s default timeout is 60 seconds | Set `kotlinx.coroutines.test.default_timeout` on the JVM, or pass `timeout` to `runTest` |
| coroutines 1.8.0 | On Android, `Dispatchers.Main` is no longer the same as `Dispatchers.Main.immediate` | Name `Main` or `Main.immediate`, whichever the code needs |
