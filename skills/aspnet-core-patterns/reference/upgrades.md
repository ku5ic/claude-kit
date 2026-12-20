# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 11.0.1, 10.0.16 | Security fixes of 2026-12-08. Those in `Microsoft.AspNetCore.Grpc.JsonTranscoding`, `System.Security.Cryptography.Cose`, and `System.Net.Http.WinHttpHandler` aren't in the shared framework, so a runtime update misses them | Update the runtime, and those package references, then rebuild and redeploy |
| 11 | A `WebApplication.CreateBuilder` app gets automatic CSRF protection from `Sec-Fetch-Site` and `Origin`, for Blazor SSR, minimal APIs that bind form data, and MVC antiforgery actions. A cross-origin form post answers 400 | Allow a legitimate origin with `WithOrigins` and `.AllowCredentials()` on the endpoint's CORS policy; without `.AllowCredentials()`, or with `AllowAnyOrigin`, the origin isn't trusted. Drop `AddAntiforgery` and `UseAntiforgery` unless the token system is needed |
| 11 | The `ConcurrencyLimiter` middleware is removed, and no 11 package is published | The rate-limiting middleware's concurrency limiter |
| 11 | The MVC compatibility options, `CompatibilityVersion` and `SetCompatibilityVersion`, are removed, as are obsolete Blazor APIs, `ImageTagHelper` members, and a `ModelMetadataIdentity.ForProperty` overload | Delete the calls |
| 11 | `Microsoft.OpenApi` 3.x: `OpenApiAny` gives way to `JsonNode` in transformers, and `OpenApiVersion` defaults to 3.2. `Microsoft.AspNetCore.Grpc.Swagger` is deprecated | Update document transformers; set `options.OpenApiVersion` to pin 3.1 |
| 11 | Blazor SSR leaves antiforgery validation to the middleware, and a Blazor Web App's `UseAntiforgery()` is usually unnecessary | Drop the call unless a specific case needs it |
| 11 | SqlClient's Active Directory authentication moves to `Microsoft.Data.SqlClient.Extensions.Azure` | Add that package |
| 11 | Kestrel rejects connection-specific headers on HTTP/2 and HTTP/3, and closes an HTTP/1.1 connection after a request with both `Content-Length` and `Transfer-Encoding` | Strip those headers in proxies; send only one of the two |
| 11 | Passkey sign-in enforces email or phone confirmation and lockout | Test passkey sign-in for unconfirmed and locked-out users |
| 10 | A known API endpoint, `[ApiController]`, a minimal API reading or writing JSON, a `TypedResults` return, or SignalR, answers 401 or 403 instead of a cookie login redirect | `AllowCookieRedirect()` on an endpoint that needs the redirect |
| 10 | When an `IExceptionHandler`'s `TryHandleAsync` returns true, the exception's logs and metrics are suppressed | `ExceptionHandlerOptions.SuppressDiagnosticsCallback = _ => false` to keep them |
| 10 | Obsolete: `WebHostBuilder` (ASPDEPR004), `IWebHost` and `WebHost` (ASPDEPR008), `IActionContextAccessor` (ASPDEPR006), Razor runtime compilation (ASPDEPR003), `IPNetwork` and `KnownNetworks` (ASPDEPR005) | `WebApplicationBuilder` or `HostBuilder`; `IHttpContextAccessor`; Hot Reload; `System.Net.IPNetwork` and `KnownIPNetworks` |
| 10 | Deprecated: `WithOpenApi` (ASPDEPR002), `IncludeOpenAPIAnalyzers` and the MVC API analyzers (ASPDEPR007), and `Microsoft.Extensions.ApiDescription.Client` | `AddOpenApiOperationTransformer`; `TypedResults` |
| 10 | Minimal APIs validate their parameters once `AddValidation()` is called, answering 400; OpenAPI documents default to 3.1 | `AddValidation()`; `DisableValidation()` opts an endpoint out |
| 9 | Built-in OpenAPI, `AddOpenApi` and `MapOpenApi`; Swashbuckle is no longer in the templates | The built-in document over adding Swashbuckle |
| 9 | `MapStaticAssets`, typically a drop-in replacement for `UseStaticFiles` | `MapStaticAssets`; keep `UseStaticFiles` for files from disk or embedded resources |
| 9 | `HostBuilder` turns on `ValidateOnBuild` and `ValidateScopes` in Development, so a service provider problem surfaces at startup there | Fix the lifetime the error names |
| 9 | A middleware type with more than one constructor throws unless the container implements `IServiceProviderIsService` | `[ActivatorUtilitiesConstructor]` on the one to use |
| 9.0.6, 8.0.17 | The forwarded headers middleware ignores `X-Forwarded-*` from unknown proxies, which can loop HTTPS redirects behind a TLS-terminating proxy | Add each proxy to `KnownProxies`, or its network to `KnownNetworks` (`KnownIPNetworks` on 10+) |
