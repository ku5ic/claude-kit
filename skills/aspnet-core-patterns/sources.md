# aspnet-core-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- ASP.NET Core docs: https://learn.microsoft.com/en-us/aspnet/core/
- What's new in 11: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-11
- Breaking changes: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/overview, https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/overview, https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/9/overview
- .NET support policy: https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core
- Detection, the Web SDK: https://learn.microsoft.com/en-us/dotnet/core/project-sdk/overview
- Detection, the shared framework: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/target-aspnetcore

### Version notes

Checked: 2026-12-20 against https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core

- 11 (2026-11-10, latest 11.0.1 on 2026-12-08): STS, supported to 2028-11-14. Automatic CSRF protection, `ConcurrencyLimiter` removed, `Microsoft.OpenApi` 3.x with OpenAPI 3.2 by default, Kestrel protocol checks.
- 10 (2025-11-11, latest 10.0.16 on 2026-12-08): LTS, supported to 2028-11-14. API endpoints answer 401 and 403, ASPDEPR002 to 008 obsoletions, minimal API validation, OpenAPI 3.1 by default.
- 9 (2024-11-12): out of support since 2026-11-10, as is 8. Built-in OpenAPI, `MapStaticAssets`, scope validation in Development.
- Could not verify: ASPDEPR001 and anything past ASPDEPR008, since the ASPDEPR pages answered 404.

### Claims

- Support dates: https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core

## reference/upgrades.md

### Claims

- 11.0.1 and 10.0.16 package fixes: https://devblogs.microsoft.com/dotnet/dotnet-and-dotnet-framework-december-2026-servicing-updates/
- 11, automatic CSRF protection: https://learn.microsoft.com/en-us/aspnet/core/migration/100-to-110; CORS trust and `.AllowCredentials()`: https://learn.microsoft.com/en-us/aspnet/core/security/anti-request-forgery
- 11, `ConcurrencyLimiter`: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/concurrencylimiter-removed
- 11, MVC compatibility and obsolete APIs: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/mvc-compatibility-options-removed and https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/overview
- 11, `Microsoft.OpenApi` 3.x and 3.2: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/microsoft-openapi-3x and https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/openapi-version-default-3-2; `Grpc.Swagger`: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-11
- 11, Blazor antiforgery: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/blazor-server-side-rendering-deferred-cross-site-request-forgery-protection and https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-11
- 11, SqlClient: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/sqlclient-azure-extensions-required
- 11, Kestrel: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/kestrel-strict-protocol-compliance
- 11, passkeys: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/11/passkey-signin-enforces-confirmation-lockout
- 10, cookie redirects: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/cookie-authentication-api-endpoints
- 10, exception diagnostics: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/exception-handler-diagnostics-suppressed
- 10, obsoletions: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/webhostbuilder-deprecated, https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/iactioncontextaccessor-obsolete, https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/razor-runtime-compilation-obsolete, https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/ipnetwork-knownnetworks-obsolete
- 10, deprecations: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/withopenapi-deprecated, https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/openapi-analyzers-deprecated, https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/10/apidescription-client-deprecated
- 10, validation and OpenAPI 3.1: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-10.0
- 9, OpenAPI and `MapStaticAssets`: https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-9.0 and https://learn.microsoft.com/en-us/aspnet/core/tutorials/web-api-help-pages-using-swagger
- 9, scope validation: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/9/hostbuilder-validation
- 9, middleware constructors: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/9/middleware-constructors
- 9.0.6 and 8.0.17, forwarded headers: https://learn.microsoft.com/en-us/aspnet/core/breaking-changes/8/forwarded-headers-unknown-proxies

## reference/anti-patterns.md

### Claims

- Secrets: https://learn.microsoft.com/en-us/aspnet/core/security/app-secrets
- Redirects: https://learn.microsoft.com/en-us/aspnet/core/security/preventing-open-redirects
- Overposting: https://learn.microsoft.com/en-us/aspnet/core/data/ef-rp/crud and https://learn.microsoft.com/en-us/aspnet/core/mvc/models/model-binding
- `HtmlString`: https://learn.microsoft.com/en-us/aspnet/core/security/cross-site-scripting
- Uploads: https://learn.microsoft.com/en-us/aspnet/core/mvc/models/file-uploads
- Antiforgery opt-outs: https://learn.microsoft.com/en-us/aspnet/core/security/anti-request-forgery and https://learn.microsoft.com/en-us/aspnet/core/migration/100-to-110
- `HttpContext`, background threads, blocking, request bodies, `ContentLength`, headers: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/best-practices and https://learn.microsoft.com/en-us/aspnet/core/fundamentals/use-http-context
- Middleware constructor injection: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/dependency-injection
- Captive dependencies and disposable transients: https://learn.microsoft.com/en-us/dotnet/core/extensions/dependency-injection-guidelines; `IOptionsSnapshot`: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/configuration/options
- `DbContext`: https://learn.microsoft.com/en-us/ef/core/dbcontext-configuration/
- Rate-limit partitions: https://learn.microsoft.com/en-us/aspnet/core/performance/rate-limit
- Enforced by, CA rules and their .NET 11 defaults: each rule's page under https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/

## reference/practices.md

### Claims

- `TypedResults`: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/minimal-apis and https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-7.0
- Antiforgery attributes: https://learn.microsoft.com/en-us/aspnet/core/security/anti-request-forgery
- Service locator: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/dependency-injection
- Hosted services: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/best-practices

## reference/program.md

### Claims

- CORS order: https://learn.microsoft.com/en-us/aspnet/core/security/cors and https://learn.microsoft.com/en-us/aspnet/core/fundamentals/middleware/
- Authorization order, ASP0001: https://learn.microsoft.com/en-us/aspnet/core/diagnostics/asp0001
- Antiforgery order: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/middleware/
- CORS credentials: https://learn.microsoft.com/en-us/aspnet/core/security/cors
- HSTS and HTTPS redirection: https://learn.microsoft.com/en-us/aspnet/core/security/enforcing-ssl
- Forwarded headers: https://learn.microsoft.com/en-us/aspnet/core/host-and-deploy/proxy-load-balancer
- Developer Exception Page, `UseExceptionHandler`: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/error-handling
- OpenAPI in Development: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/openapi/overview
- `BuildServiceProvider`: https://learn.microsoft.com/en-us/dotnet/core/extensions/dependency-injection-guidelines
- Rate limiter order: https://learn.microsoft.com/en-us/aspnet/core/performance/rate-limit
- Fallback policy: https://learn.microsoft.com/en-us/aspnet/core/security/authorization/policies
- Data protection: https://learn.microsoft.com/en-us/aspnet/core/security/data-protection/configuration/overview and https://learn.microsoft.com/en-us/aspnet/core/security/anti-request-forgery

## reference/tooling.md

### Claims

- ASP.NET Core analyzer severities, at the v11.0.0 tag: https://github.com/dotnet/aspnetcore/blob/v11.0.0/src/Analyzers/Analyzers/src/StartupAnalyzer.Diagnostics.cs and https://github.com/dotnet/aspnetcore/blob/v11.0.0/src/Framework/AspNetCoreAnalyzers/src/Analyzers/DiagnosticDescriptors.cs; rule list: https://learn.microsoft.com/en-us/aspnet/core/diagnostics/code-analysis
- .NET SDK analyzers: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/overview and each rule's page under https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/
