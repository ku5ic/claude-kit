# Coroutines

- `GlobalScope` is a delicate API. A coroutine launched in it has no parent `Job`, so nothing cancels or awaits it. Use `coroutineScope`, `withContext`, or a `CoroutineScope` tied to a lifecycle. `CoroutineScope().launch` on a fresh scope has the same problem.
- `runBlocking` blocks its thread. It's only for calling suspending code from code that can't suspend. Inside a suspend function it's redundant, it can starve the thread, and the docs warn against nesting it.
- `Dispatchers.IO` is for blocking IO and shares its threads with `Dispatchers.Default`, a pool the size of the CPU core count, at least two.
- Cancellation is cooperative. Code that runs long without suspending checks `isActive`, or calls `ensureActive()` or `yield()`.
- `async` in a regular scope cancels its parent when it fails, awaited or not. Under a `SupervisorJob` or with no `Job`, the failure shows only when the `Deferred` is awaited, so an `async` nobody awaits loses it.
- A test that calls suspending code uses `runTest` for virtual time. A JUnit test written as a suspend function runs through `runBlocking`.
