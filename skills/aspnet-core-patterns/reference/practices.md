# Practices

From the ASP.NET Core docs on Microsoft Learn.

## `TypedResults.Ok(todo)` over `Results.Ok(todo)`

`info`. Returning `TypedResults` is preferred to returning `Results`. `Results<T1, T2>` covers an endpoint with more than one result type.

## `[AutoValidateAntiforgeryToken]` over `[ValidateAntiForgeryToken]`

`info`. Use `AutoValidateAntiforgeryToken` broadly for non-API scenarios. `ValidateAntiForgeryToken` requires a token on every action it marks, GET included, while the auto form skips GET, HEAD, OPTIONS, and TRACE. Never change state on a GET.

## `HttpContext.RequestServices.GetService<T>()` in place of injection

`info`. Avoid the service locator pattern, a factory that resolves dependencies at run time, and static access to `HttpContext`. Take dependencies as constructor parameters.

## Long-running work started from a request

`info`. Don't wait for a long-running task inside ordinary request processing. Implement background work as a hosted service.
