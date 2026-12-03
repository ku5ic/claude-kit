# Practices

From the Kotlin and `kotlinx.coroutines` docs.

## `@OptIn(ExperimentalXxxApi::class)` or a `-X` flag

`warning`. An Experimental feature may change or disappear at any time, which is why it needs an explicit opt-in. Never suggest one for code that ships without it.

## `class Repo(private val scope: CoroutineScope)`

`info`. A custom `CoroutineScope` is cancelled at the end of its owner's lifecycle, and is usually built with a `SupervisorJob` and a `CoroutineExceptionHandler`. Don't implement `CoroutineScope` by hand.

## `withContext(Dispatchers.IO) { blockingCall() }`

`info`. `Dispatchers.IO` is for blocking IO, and shares threads with `Dispatchers.Default`, whose size is the CPU core count, at least two. Inject the dispatcher rather than hard-coding it, so tests can replace it.

Enforced by: `detekt` `InjectDispatcher`, on by default.

## `withTimeout(t) { runInterruptible { blockingCall() } }`

`info`. A timeout only cancels the block, and blocking JVM code doesn't notice. `runInterruptible` turns the cancellation into a thread interrupt.

## `withContext(NonCancellable) { resource.close() }`

`info`. Suspending cleanup that must finish after cancellation runs in `NonCancellable`. Don't combine it with a dispatcher change, which makes the cleanup incorrect.

## `val items: List<Item>`

`info`. Declare collections that aren't mutated through the read-only interfaces, `List`, `Set`, and `Map`.

## `require(...)` and `check(...)`

`info`. `require` validates arguments and `check` validates state, each throwing when it fails.

## `resource.use { ... }`

`info`. `use` is the idiomatic way to manage an `AutoCloseable`.

## `explicitApi()` in a library

`info`. A library states every member's visibility and every public return and property type, so nothing becomes public API by accident.

## `@Test fun t() = runTest { ... }`

`info`. Test suspending code with `runTest`, which skips delays and fails after 60 seconds by default. A JUnit `suspend fun` test runs through `runBlocking`, which doesn't skip `delay`. Launch long-running helpers in `backgroundScope`, which `runTest` cancels at the end. Under `StandardTestDispatcher`, launched coroutines start only after `runCurrent()` or `yield()`.
