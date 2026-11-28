# Async, locks, and HttpClient

## Async

- An `async void` method is only for an event handler. Its exceptions can't be caught outside it, and it's hard to test.
- Blocking on a task with `.Wait()` or `.Result` can deadlock, and wraps exceptions in `AggregateException`. When code must block, the docs prefer `GetAwaiter().GetResult()`.
- A wrong `ConfigureAwait` setting can cost performance or deadlock.
- LINQ is lazy. Materialize with `.ToList()` or `.ToArray()` when a query starts tasks.

## Locks

- Never lock `this`, a `Type`, or a string, which interning shares.
- On C# 13 and .NET 9 or later, lock a dedicated `System.Threading.Lock`. Before that, lock a dedicated `object`.
- No `await` inside a `lock` body.

## HttpClient

- A new `HttpClient` per request opens connections it doesn't need and exhausts ports. Share a static or singleton client with `PooledConnectionLifetime` set, or use `IHttpClientFactory`.
