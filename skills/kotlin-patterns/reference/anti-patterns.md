# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: cancellation (`CancellationException`, `runCatching`, `NonCancellable`, long loops), scopes and builders (`GlobalScope`, `runBlocking`, a `Job` argument, `async` failures, exception handlers, `Dispatchers.Unconfined`, values returned from scoped builders), flows, shared state (`@Volatile`, `Mutex`), `Thread.sleep`, null safety and Java interop, equality, casts, `lateinit`, data classes, exceptions, and scope functions.

## `catch (e: CancellationException)` without rethrowing

`failure`. Catching it breaks cancellation propagation. If it must be caught, rethrow it.

## `runCatching { suspendingCall() }`

`warning`. `runCatching` catches every exception, the `CancellationException` of a cancelled coroutine included, which must always be rethrown. Catch the specific exceptions instead.

Enforced by: `detekt` `SuspendFunSwallowedCancellation`, off by default.

## `launch(NonCancellable) { ... }` or `async(NonCancellable)`

`warning`. It severs the parent-child relation: the parent neither waits for the child nor is cancelled when it crashes. Use `withContext(NonCancellable)` only for suspending cleanup.

## A loop that runs long without suspending

`warning`. Cancellation is cooperative, so a coroutine that never suspends doesn't stop when cancelled. Check `isActive`, or call `ensureActive()` or `yield()`, in the loop.

## `GlobalScope.launch` or `CoroutineScope().launch`

`warning`. Neither has a parent `Job`, so nothing cancels or awaits the coroutine, and one that never finishes leaks. Launch in `coroutineScope`, `withContext`, or a scope tied to a lifecycle. `GlobalScope` needs `@OptIn(DelicateCoroutinesApi::class)`.

Enforced by: `detekt` `GlobalCoroutineUsage`, off by default.

## `runBlocking` inside a suspend function

`warning`. It's redundant there and blocks the thread, which can starve it. Nested `runBlocking` calls share one event loop. Call the suspending code directly; `runBlocking` is for `main`, tests, and non-suspend callbacks.

## `launch(Job()) { ... }`, `async(job)`, or `withContext(job)`

`warning`. Passing a `Job` element breaks structured concurrency. Use a scope that owns the `Job`.

## An `async` nobody awaits

`warning`. Under a `SupervisorJob`, or with no `Job` at all, an `async` failure is only available through its `Deferred`. Await every `Deferred`, or use `launch`.

## A `CoroutineExceptionHandler` on a child coroutine or an `async`

`warning`. Children hand their exceptions to the parent, and `async` keeps its exception in the `Deferred`, so the handler has no effect there. Install it on the root coroutine or the scope.

## `Dispatchers.Unconfined`

`warning`. The docs say it shouldn't be used in general code.

## A closeable resource returned from `withContext` or `withTimeout`

`warning`. The value a scoped builder returns must be safe to drop, since a cancelled caller loses it unclosed. Open and close the resource inside the block.

## `catch` around `emit()` inside `flow { }` that doesn't rethrow

`warning`. It swallows exceptions thrown by the collector, breaking exception transparency, and `.catch()` doesn't handle collector exceptions either. Rethrow them.

## `withContext` inside `flow { }`

`failure`. A `flow` builder must emit from the context it runs in. Use `.flowOn()` for the upstream, or `channelFlow`.

## `@Volatile var count` with `count++` from several coroutines

`warning`. `@Volatile` makes single reads and writes visible, but `++` isn't atomic. Use an atomic type, or a `Mutex` around the update.

## A `Mutex` locked again by its holder

`warning`. `Mutex` is non-reentrant: a second `lock()` from the coroutine holding it still suspends, and nothing will unlock it.

## `Thread.sleep` in a suspend function

`warning`. It blocks the thread. Use `delay`.

Enforced by: `detekt` `SleepInsteadOfDelay`, on by default.

## A Java return value used as non-null without a declared type

`warning`. A platform type, `T!`, gets no nullability error at compile time, so a `null` from Java throws at run time. Declare the type as nullable or non-null where the value enters Kotlin.

Enforced by: `detekt` `HasPlatformType`, on by default, for public declarations, with type resolution.

## `!!` on a value the code could check

`info`. It throws a `NullPointerException` on `null`. The docs mean it for a value the compiler can't prove non-null.

Enforced by: `detekt` `UnsafeCallOnNullableType`, on by default, with type resolution.

## `value as Type`

`info`. A failed `as` throws `ClassCastException`. Use `as?` and handle `null` where the type isn't certain.

Enforced by: `detekt` `UnsafeCast`, on by default, with type resolution.

## `==` between arrays

`warning`. It compares references, not contents. Use `contentEquals`, or `contentDeepEquals` for nested arrays.

## `===` on a `data object`

`warning`. Compare data objects only with `==`, since more than one instance can exist at run time.

## `equals` overridden without `hashCode`

`warning`. Equal objects must hash the same. Override both.

Enforced by: `detekt` `EqualsWithHashCodeExist`, on by default.

## Reading a `lateinit` property before it's set

`warning`. It throws `UninitializedPropertyAccessException`. Check `::prop.isInitialized` where the order isn't guaranteed.

## A `data class` property declared outside the primary constructor

`info`. `equals`, `hashCode`, and `copy` use only primary-constructor properties, and `copy` is shallow.

## `object NotFound : Exception()`

`info`. The docs say not to declare exceptions as objects. Create a new instance each time one is thrown.

## A Kotlin function Java calls that throws a checked exception

`warning`. Kotlin doesn't declare it in the Java signature, so a Java `catch` for it doesn't compile. Declare it with `@Throws(IOException::class)`.

## Nested or chained scope functions

`info`. Nesting `let`, `run`, `apply`, `also`, and `with` makes `this` and `it` easy to confuse. Avoid nesting them, and take care chaining them.

Enforced by: `detekt` `NestedScopeFunctions`, off by default.
