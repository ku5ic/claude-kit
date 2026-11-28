# Anti-patterns

Severity rubric: `skills/report-format`.

## `AllowAnyOrigin` with `AllowCredentials`

`failure`. The docs call it insecure, open to cross-site request forgery. So is `SetIsOriginAllowed(_ => true)` with credentials.

## A secret in `appsettings.json` or the source

`failure`. The docs say never to store passwords or other sensitive data in source code or configuration files. Secret Manager is for development only and isn't encrypted. Production secrets come from a store such as Azure Key Vault.

## A redirect to a URL from the request

`failure`. Use `LocalRedirect`, which throws on a non-local URL, or check `Url.IsLocalUrl`, or since 10 `RedirectHttpResult.IsLocalUrl`.

## Binding a form straight to an entity

`warning`. The docs call the scaffolded handler vulnerable to overposting. Use `TryUpdateModelAsync` with a list of properties, or a view model.

## `HttpContext` or a scoped service in a background thread

`failure`. Neither is thread-safe. Create a scope with `IServiceScopeFactory`.

## A scoped service injected into a middleware constructor

`failure`. It throws at run time. Take it as an `InvokeAsync` parameter.

## `.Result`, `.Wait()`, or a synchronous body read in a request

`warning`. The best practices page rules out both, and Kestrel doesn't support synchronous reads. Await, and use `ReadFormAsync` over `Request.Form`.

## `UseCors` after `UseAuthorization`

`warning`. The docs place it after `UseRouting` and before `UseAuthorization`.

## OpenAPI mapped outside Development

`info`. The template keeps `MapOpenApi` inside an `IsDevelopment()` check, which the docs say lowers the risk of exposing sensitive information.
