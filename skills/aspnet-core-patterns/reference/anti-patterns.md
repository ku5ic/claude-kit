# Anti-patterns

Severity rubric: `skills/report-format`. `Program.cs` traps are in `program.md`.

Contents: secrets, redirects, overposting, XSS, uploads, CSRF opt-outs, `HttpContext` and threads, DI lifetimes, blocking and request bodies, responses, `DbContext`, and rate-limit partitions.

## A secret in `appsettings.json` or the source

`failure`. Never store passwords or other sensitive data in source code or configuration files. Secret Manager is for development only and doesn't encrypt. Production secrets come from a controlled store such as Azure Key Vault.

## `return Redirect(returnUrl);` with a URL from the request

`failure`. Verify that a redirect URL hasn't been tampered with, and redirect only within the app. Use `LocalRedirect`, which throws on a non-local URL, or check `Url.IsLocalUrl`, or on 10+ `RedirectHttpResult.IsLocalUrl`.

Enforced by: .NET SDK analyzers `CA3007`, off by default.

## Binding a form straight to an entity

`warning`. The scaffolded handler that does this is open to overposting. Use `TryUpdateModelAsync` with a list of properties, or a view model; `[Bind]` doesn't work well for edits.

## `new HtmlString(userInput)`

`failure`. `HtmlString` isn't encoded on output, so untrusted input in it is an XSS hole. Let Razor encode the value.

Enforced by: .NET SDK analyzers `CA3002`, off by default.

## `Path.Combine(uploads, file.FileName)`

`failure`. Never use the uploaded file's name: use a safe name the app determines, and HTML-encode the original when displaying it. Store uploads outside the app's directory tree, without execute permission, and set a maximum size.

## `.DisableAntiforgery()` or `[IgnoreAntiforgeryToken]` on a cookie-authenticated endpoint

`failure`. Don't disable antiforgery validation for browser-reachable endpoints that rely on cookies or process form data. Opt out only an endpoint a browser can't reach or one using bearer authentication.

## `IHttpContextAccessor.HttpContext` stored in a field, or used after the request

`failure`. `HttpContext` isn't thread-safe, and is valid only while its request is active. Read what's needed during the request and copy the data. `async void` in an ASP.NET Core app is always a bad practice, since it can outlive the request.

## `HttpContext` or a scoped service captured by a background thread

`failure`. A scoped service such as a `DbContext` is disposed with its request, so the work fails with `ObjectDisposedException`. Inject `IServiceScopeFactory` and create a scope in the work item, or run it as a hosted service.

## A scoped service injected into a middleware constructor

`failure`. Middleware is built once, so constructor injection throws at run time, forcing the scoped service to act as a singleton. Take it as an `InvokeAsync` parameter.

## A singleton that takes a scoped service or `IOptionsSnapshot<T>`

`failure`. The singleton holds the shorter-lived service captive. `IOptionsSnapshot<T>` is scoped and can't be injected into a singleton; use `IOptionsMonitor<T>`. Scope validation catches it in Development.

## A disposable service registered as transient

`warning`. The container captures disposable transients for disposal, which leaks memory when they're resolved from the root container. Use the factory pattern instead.

## `.Result`, `.Wait()`, or `Request.Form` in a request

`warning`. Don't block on a task, and don't call `Task.Run` only to await it. Kestrel doesn't support synchronous reads, and `Request.Form` is sync over async; use `ReadFormAsync`.

Enforced by: .NET SDK analyzers `CA1849`, off by default.

## A large request or response body read into one `byte[]` or `string`

`warning`. It can quickly run out of large object heap space, and reading a large request body into memory can exhaust it, a denial of service.

## `Request.ContentLength == 0` to detect an empty body

`warning`. A null `ContentLength` means the length is unknown, not zero.

## A header or status code set after the response body started

`warning`. Changing headers then is no longer possible. Check `Response.HasStarted`, or register `Response.OnStarting`.

## One `DbContext` shared between threads, or running parallel operations

`failure`. `DbContext` isn't thread-safe and doesn't support parallel operations on one instance. Await each call before the next, or use separate instances.

## `RateLimitPartition` keyed on raw user input

`warning`. Partitions created from user input make the app vulnerable to denial of service.
