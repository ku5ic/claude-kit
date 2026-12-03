# Program.cs

Traps and practices for `Program.cs`, where the host, its services, and the middleware pipeline are built.

## `app.UseCors()` after `app.UseAuthorization()`

`warning`. `UseCors` goes after `UseRouting` and before `UseAuthentication`, `UseAuthorization`, and `UseResponseCaching`. `UseStaticFiles` usually comes before it, unless JavaScript fetches static files cross-site.

## `app.UseAuthorization()` before `app.UseRouting()`

`warning`. Authorization goes between routing and the endpoints, after authentication.

Enforced by: ASP.NET Core analyzers `ASP0001`, on by default.

## `app.UseAntiforgery()` before authentication

`warning`. The antiforgery middleware runs after `UseAuthentication` and `UseAuthorization`, so it doesn't read form data for an unauthenticated user.

## `policy.AllowAnyOrigin().AllowCredentials()`

`failure`. An insecure configuration that can lead to cross-site request forgery. So is `SetIsOriginAllowed(_ => true)` with `AllowCredentials`. Name the allowed origins.

## `app.UseHsts()` in Development

`warning`. HSTS settings are highly cacheable by browsers, so keep `UseHsts` out of development. In production, use `UseHttpsRedirection` and `UseHsts`.

## `app.UseForwardedHeaders()` after `app.UseHsts()`

`warning`. The forwarded headers middleware runs before other middleware, and must run before `UseHsts` and HTTPS redirection.

## `app.UseDeveloperExceptionPage()` outside Development

`failure`. Don't enable the Developer Exception Page unless the app runs in Development, and never serve sensitive error information to clients.

## `app.MapOpenApi()` outside an `IsDevelopment()` check

`info`. The template restricts the OpenAPI endpoint to Development to lower the risk of exposing sensitive information.

## `AddExceptionHandler<T>()` with no `app.UseExceptionHandler()`

`warning`. A registered `IExceptionHandler` is never called unless `UseExceptionHandler` is in the pipeline.

## `builder.Services.BuildServiceProvider()`

`warning`. The DI guidelines say to avoid calling it while configuring services.

Enforced by: ASP.NET Core analyzers `ASP0000`, on by default.

## `app.UseRateLimiter()` before `app.UseRouting()` with endpoint policies

`warning`. `UseRateLimiter` must come after `UseRouting` when endpoint-specific limiters are used; only global limiters can run before it.

## An authorization fallback policy

`info`. For a server-side app where most endpoints need a signed-in user, set a fallback policy that requires one, so a new endpoint is protected by default, and mark public ones `AllowAnonymous`. The fallback is null by default.

## Data protection on more than one instance

`warning`. The default data protection settings suit an app on one machine. Configure it for a server farm when the app runs on several, since antiforgery depends on it.
