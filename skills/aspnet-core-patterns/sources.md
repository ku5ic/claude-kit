# aspnet-core-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- ASP.NET Core docs: https://learn.microsoft.com/en-us/aspnet/core/
- What's new in 11: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-11
- .NET support policy: https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core
- Detection, the Web SDK: https://learn.microsoft.com/en-us/dotnet/core/project-sdk/overview
- Detection, the shared framework: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/target-aspnetcore

### Version notes

Checked: 2026-11-28 against https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core

- 11 (2026-11-10): STS, supported to 2028-11-14. The What's new page still cites RC1 and states no GA date; the support policy and releases index give it.
- 10 (2025-11-11): LTS, supported to 2028-11-14. Minimal API validation, OpenAPI 3.1 by default.
- 9 (2024-11-12): out of support since 2026-11-10. Built-in OpenAPI, `MapStaticAssets`.

## reference/endpoints.md

### Claims

- `WebApplication.CreateBuilder`: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/dependency-injection
- 7 rows: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-7.0
- 8 row: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-8.0
- 9 rows: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-9.0 and https://github.com/dotnet/aspnetcore/discussions/58103
- 10 row and OpenAPI 3.1: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-10.0
- 11 row: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-11
- OpenAPI in Development: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/openapi/overview
- OpenAPI 3.2 in 11: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/overview
- Form data antiforgery: https://learn.microsoft.com/en-us/aspnet/core/security/anti-request-forgery

## reference/pipeline.md

### Claims

- Order: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/middleware/ and https://learn.microsoft.com/en-us/aspnet/core/security/cors
- Antiforgery order, attributes, and Blazor: https://learn.microsoft.com/en-us/aspnet/core/security/anti-request-forgery and https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-11
- HTTPS: https://learn.microsoft.com/en-us/aspnet/core/security/enforcing-ssl
- CORS: https://learn.microsoft.com/en-us/aspnet/core/security/cors
- Auth defaults: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-7.0 and https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/overview

## reference/services.md

### Claims

- Lifetimes, middleware, service locator: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/dependency-injection
- Keyed services: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-8.0
- `[FromServices]`: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-7.0
- Scope validation in 9: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/9/overview
- HttpContext and Request bodies: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/best-practices
- DbContext: https://learn.microsoft.com/en-us/ef/core/dbcontext-configuration/

## reference/upgrades.md

### Claims

- 11: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/overview and https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-11
- 10: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/overview and https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/withopenapi-deprecated
- 9: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/9/overview

## reference/anti-patterns.md

### Claims

- CORS credentials: https://learn.microsoft.com/en-us/aspnet/core/security/cors
- Secrets: https://learn.microsoft.com/en-us/aspnet/core/security/app-secrets
- Redirects: https://learn.microsoft.com/en-us/aspnet/core/security/preventing-open-redirects
- Overposting: https://learn.microsoft.com/en-us/aspnet/core/data/ef-rp/crud
- Background threads, blocking, synchronous reads: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/best-practices
- Middleware constructor injection: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/dependency-injection
- `UseCors` order: https://learn.microsoft.com/en-us/aspnet/core/security/cors
- OpenAPI in Development: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/openapi/overview
