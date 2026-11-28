# Anti-patterns

Severity rubric: `skills/report-format`.

## Catching `CancellationException` without rethrowing it

`failure`. Catching it breaks cancellation propagation, and the docs say to rethrow it when it must be caught.

## `GlobalScope.launch` or `GlobalScope.async`

`warning`. The coroutine has no parent, so it outlives its caller and nothing cancels or awaits it. Launch in a scope the caller owns, such as `coroutineScope`.

## `runBlocking` inside a suspend function

`warning`. The docs call it redundant there, and it blocks the thread. Call the suspending code directly.

## `NonCancellable` passed to `launch` or `async`

`warning`. The coroutine cancellation docs warn against it.

## A Java return value used as non-null without a declared type

`warning`. A platform type, `T!`, gets no null check at compile time, so a `null` from Java throws at run time. Declare the Kotlin type as nullable or non-null where the value enters Kotlin code.

## `!!` on a value the code could check

`info`. It throws a `NullPointerException` on `null`. The docs mean it for a value the compiler can't prove non-null.

## `==` between arrays

`warning`. The docs say never to compare array contents with `==`. Use `contentEquals`, or `contentDeepEquals` for nested arrays.

## `===` on a `data object`

`warning`. The docs say to compare data objects with `==`, never `===`.

## Reading a `lateinit` property before it's set

`warning`. It throws `UninitializedPropertyAccessException`. Check `::prop.isInitialized` where the order isn't guaranteed.

## A `data class` property declared outside the primary constructor

`info`. `equals` and `hashCode` use only primary-constructor properties, and `copy` is shallow.

## A Kotlin function Java calls that throws a checked exception

`warning`. Java callers can't catch the exception unless the function declares it with `@Throws(IOException::class)`.

## Nested or chained scope functions

`info`. The docs say not to overuse `let`, `run`, `apply`, `also`, and `with`, to avoid nesting them, and to take care chaining them.
