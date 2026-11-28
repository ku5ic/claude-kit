# Anti-patterns

Severity rubric: `skills/report-format`.

## `async void` outside an event handler

`failure`. Its exceptions can't be caught outside it, and it's hard to test. The docs keep it for event handlers.

## `.Result` or `.Wait()` on a task

`warning`. It can deadlock, and it wraps the exception in `AggregateException`. Await it, or use `GetAwaiter().GetResult()` where blocking is unavoidable.

## A new `HttpClient` per request

`warning`. It exhausts ports. Share one client with `PooledConnectionLifetime`, or use `IHttpClientFactory`.

## `lock (this)`, `lock (typeof(...))`, or a lock on a string

`warning`. The docs say to avoid all three, and a string is shared through interning. Lock a dedicated `Lock`, or a dedicated `object` before C# 13.

## `await` inside a `lock`

`warning`. The docs say not to use `await` in a `lock` body.

## `BinaryFormatter`

`failure` on .NET 9 and later, where it always throws.

## A test that reads `DateTime.Now` directly

`info`. Microsoft's unit testing guide calls it a static reference that needs a seam. Depend on an interface the test can replace.

## An NUnit `[Ignore]` with no reason

`info`. NUnit 3 and later require one. MSTest takes it as `[Ignore("reason")]` and xUnit as `Skip = "reason"`.
