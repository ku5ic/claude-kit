# Upgrades

Check the app's target framework before applying a row.

## 11

- The `ConcurrencyLimiter` middleware and the MVC compatibility options are removed, along with obsolete Blazor APIs, `ImageTagHelper` members, and an overload of `ModelMetadataIdentity.ForProperty`.
- `Microsoft.OpenApi` 3.x, with `OpenApiVersion` defaulting to 3.2. `Microsoft.AspNetCore.Grpc.Swagger` is deprecated.
- Blazor SSR leaves antiforgery validation to the middleware.
- SqlClient's Active Directory authentication is in a separate package.

## 10

- Obsolete: `WebHostBuilder`, `IWebHost`, and `WebHost`; `IActionContextAccessor` and `ActionContextAccessor`; Razor runtime compilation; `IPNetwork` and `ForwardedHeadersOptions.KnownNetworks`.
- Deprecated: `WithOpenApi`, as `ASPDEPR002`, for `AddOpenApiOperationTransformer`. `IncludeOpenAPIAnalyzers` and the MVC API analyzers. `Microsoft.Extensions.ApiDescription.Client`.
- When an `IExceptionHandler`'s `TryHandleAsync` returns true, the exception's diagnostics are suppressed.

## 9

- The forwarded headers middleware ignores `X-Forwarded-*` headers from unknown proxies.
- The host turns on `ValidateOnBuild` and `ValidateScopes` in Development.
