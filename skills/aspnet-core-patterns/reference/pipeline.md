# The middleware pipeline

## Order

- `UseCors` goes after `UseRouting` and before `UseAuthentication`, `UseAuthorization`, and `UseResponseCaching`. `UseStaticFiles` usually comes before `UseCors`.
- `UseAuthentication` comes before `UseAuthorization`.
- The antiforgery middleware runs after authentication and authorization. Blazor and minimal APIs need an explicit `UseAntiforgery()`, though in 11 a Blazor Web App no longer does.

## HTTPS

- In production, use `UseHttpsRedirection` with `UseHsts`. The docs don't recommend `UseHsts` in development.

## CORS

- `AllowAnyOrigin` with `AllowCredentials` is insecure and can lead to cross-site request forgery. So is `SetIsOriginAllowed(_ => true)` with `AllowCredentials`.

## Antiforgery in MVC and Razor Pages

- `[ValidateAntiForgeryToken]` requires a token on every action it marks, GET included. `[AutoValidateAntiforgeryToken]` skips GET, HEAD, OPTIONS, and TRACE.

## Auth defaults

- Since 7, a single registered authentication scheme becomes the default scheme.
- Since 10, a known API endpoint, an `[ApiController]` action or a minimal API returning JSON, answers 401 or 403 instead of a cookie login redirect.
