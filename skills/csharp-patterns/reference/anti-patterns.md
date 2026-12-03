# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: async (`async void`, blocking, LINQ, `ValueTask`, disposal, cancellation), locks, `HttpClient`, unsafe input (deserializers, `TypeNameHandling`, DTDs, SQL, regex), crypto and randomness, exceptions, strings, records, and tests.

## `async void` outside an event handler

`failure`. Its exceptions can't be caught outside it, and it's hard to test. The docs keep it for event handlers.

Enforced by: `VSTHRD100`, at Warning once Microsoft.VisualStudio.Threading.Analyzers is added; Meziantou `MA0155`, off by default.

## `task.Result` or `task.Wait()`

`warning`. Blocking on a task can deadlock, and wraps its exception in `AggregateException`. Await it; where blocking is unavoidable, `GetAwaiter().GetResult()` keeps the original exception.

Enforced by: .NET SDK analyzers `CA1849`, off by default.

## `var tasks = items.Select(x => FetchAsync(x));`

`warning`. LINQ is lazy, so the calls don't start until the sequence is enumerated. Materialize with `.ToList()` or `.ToArray()` when a query starts tasks.

## A `ValueTask` awaited twice

`failure`. A `ValueTask<TResult>` may be awaited only once, and `.Result` read only after it completes; anything else is undefined. Call `AsTask()` when a consumer needs more.

Enforced by: .NET SDK analyzers `CA2012`, on as a suggestion.

## A class with `DisposeAsync` and no `Dispose`

`warning`. A class that implements `IAsyncDisposable` but not `IDisposable` leaks when a consumer calls only `Dispose`. Implement both.

## A `CancellationTokenSource` never disposed

`info`. It implements `IDisposable` and holds unmanaged resources, and a linked source must be disposed too. Wrap it in `using`.

## `lock (this)`, `lock (typeof(T))`, or `lock ("name")`

`warning`. Callers can lock `this`, a `Type` is reachable through `typeof` or reflection, and an interned string is shared. Lock a dedicated `Lock` on C# 13 and .NET 9 or later, else a dedicated `object`. The compiler rejects `await` inside a `lock` body.

Enforced by: .NET SDK analyzers `CA2002`, off by default.

## `lock ((object)_gate)` where `_gate` is a `Lock`

`warning`. Locking a `Lock` through another type falls back to monitor-based locking. Lock the `Lock` itself.

Enforced by: the C# compiler's `CS9216`, a level 1 warning, on by default.

## `new HttpClient()` per request

`warning`. It can exhaust ports under load. Share a static or singleton client with `PooledConnectionLifetime` set, or use `IHttpClientFactory`. An app that needs cookies avoids `IHttpClientFactory`, whose pooled handlers share a `CookieContainer` and can leak cookies between unrelated parts of the app.

## `BinaryFormatter`, `SoapFormatter`, `LosFormatter`, `NetDataContractSerializer`, or `ObjectStateFormatter`

`failure`. `BinaryFormatter.Deserialize` is never safe with untrusted input, can't be made secure, and the others perform the same unrestricted polymorphic deserialization. Use `System.Text.Json`, `XmlSerializer`, or `DataContractSerializer`.

Enforced by: .NET SDK analyzers `CA2300`, off by default.

## `new JsonSerializerSettings { TypeNameHandling = TypeNameHandling.All }`

`failure`. With any `TypeNameHandling` other than `None`, Newtonsoft.Json is an insecure deserializer. An attacker can put unexpected types in the payload to inject objects with malicious side effects.

Enforced by: .NET SDK analyzers `CA2326`, off by default.

## `new XmlReaderSettings { DtdProcessing = DtdProcessing.Parse }` on untrusted XML

`failure`. With DTD processing on or external entities allowed, the parser may accept untrusted input and disclose sensitive information. Set `DtdProcessing` to `Prohibit` or `Ignore` and `XmlResolver` to null for untrusted sources.

Enforced by: .NET SDK analyzers `CA3075`, off by default.

## `new SqlCommand("... WHERE name = '" + name + "'")`

`failure`. A SQL command string built from user input is open to SQL injection. Pass the values as parameters.

Enforced by: .NET SDK analyzers `CA2100`, off by default.

## `new Regex(userInput)`

`failure`. The regex engine has no protection against an untrusted pattern. Never build one from user input; escape a literal with `Regex.Escape`. Untrusted input matched against a fixed pattern still needs a timeout or `RegexOptions.NonBacktracking`.

Enforced by: Meziantou `MA0009` for a missing timeout, on once Meziantou.Analyzer is added.

## `new Random()` for a token, key, or password

`failure`. A weak pseudo-random generator may let an attacker predict the value. Use `RandomNumberGenerator`.

Enforced by: .NET SDK analyzers `CA5394`, off by default.

## `MD5`, `SHA1`, `DES`, `TripleDES`, or `RC2`

`warning`. MD5, DES, and RC2 are broken, and SHA-1 and 3DES weak. Hash with the SHA-2 family, such as SHA256, and encrypt with `Aes`.

Enforced by: .NET SDK analyzers `CA5351` and `CA5350`, off by default.

## `catch (Exception ex) { ...; throw ex; }`

`warning`. `throw ex` restarts the stack trace at the current method. Rethrow with a bare `throw`, or `ExceptionDispatchInfo.Capture(ex).Throw()` outside the `catch`.

Enforced by: .NET SDK analyzers `CA2200`, on as a warning.

## `catch (Exception)` with no filter

`warning`. It can hide runtime problems and make debugging harder. Catch a more specific exception, or rethrow as the catch block's last statement.

Enforced by: .NET SDK analyzers `CA1031`, off by default.

## `a.StartsWith(b)` or `a.IndexOf(b)` with no `StringComparison`

`warning`. An overload without one may compare by the current culture, while `a.Equals(b)` is always ordinal. Pass `StringComparison.Ordinal` or `OrdinalIgnoreCase` for culture-agnostic matching.

Enforced by: .NET SDK analyzers `CA1307` and `CA1310`, off by default.

## `person with { Name = "B" }` on a record with a mutable reference member

`warning`. `with` makes a shallow copy, so the copy shares the original's arrays and lists. Records are meant for immutable data; keep their members immutable.

## A record property computed when the instance is created

`warning`. A copy made with `with` keeps the value computed from the original. Compute it on access.

## A record as an Entity Framework Core entity

`warning`. Records aren't appropriate entity types: EF Core depends on reference equality and doesn't update immutable entities. Use a class.

## `DateTime.Now` in code under test

`info`. A test needs control of the clock, and a static reference gives it none. Take a `TimeProvider` (.NET 8+), and `FakeTimeProvider` in the test.

## An NUnit `[Ignore]` with no reason

`info`. NUnit 3 and later require one. MSTest's `[Ignore]` message is optional, and xUnit takes `Skip = "reason"`. Say why, so the skip gets fixed.
