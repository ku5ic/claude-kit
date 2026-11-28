# Services, HttpContext, and DbContext

## Lifetimes

- A scoped service a middleware needs goes in `Invoke` or `InvokeAsync`. Injected through the constructor, it throws at run time, since it would act as a singleton.
- Keyed services, `AddKeyedSingleton` and `[FromKeyedServices]`, since 8.
- Since 7, a controller action parameter binds from DI without `[FromServices]`.
- Since 9, the host validates scopes and the container on build in the Development environment.
- The docs say to avoid the service locator pattern and static access to `HttpContext`.

## HttpContext

- `HttpContext` isn't thread-safe. Don't store `IHttpContextAccessor.HttpContext` in a field, and don't use it after the request completes, as an `async void` handler can.
- Don't capture `HttpContext`, or a scoped service such as a `DbContext`, in a background thread. Create a scope with `IServiceScopeFactory`.
- A null `Request.ContentLength` means the header is absent, not that the body is empty.
- Set headers and the status code before the response body starts. Check `HasStarted`, or register `OnStarting`.

## Request bodies

- Don't block with `Task.Wait` or `.Result`, and don't call `Task.Run` only to await it at once.
- Kestrel doesn't support synchronous body reads. `Request.Form` is sync over async; use `ReadFormAsync`.
- Don't read a large request or response body into one `byte[]` or `string`.

## DbContext

- A `DbContext` isn't thread-safe. Don't share one between threads or run parallel operations on it. It's scoped to the request by default.
