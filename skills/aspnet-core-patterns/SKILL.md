---
name: aspnet-core-patterns
description: ASP.NET Core patterns for minimal APIs, middleware order, DI lifetimes, HttpContext, CORS, and 9 to 11 changes. Load before any edit in an ASP.NET Core app, however small, and for ASP.NET questions.
---

# ASP.NET Core patterns

Default assumption: ASP.NET Core 11, on .NET 11, released November 2026.

- 10 is the LTS release, supported to 2028-11-14 like 11. 9 is out of support. A rule tagged with a version applies only when the app's target framework has it.
- C# itself is csharp-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                           | Read                                                     |
| -------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing an endpoint, a route group, an OpenAPI setting, or validation            | [reference/endpoints.md](reference/endpoints.md)         |
| Adding middleware, or changing CORS, HTTPS, auth, or antiforgery in `Program.cs` | [reference/pipeline.md](reference/pipeline.md)           |
| Registering a service, or using `HttpContext` or a `DbContext` in a request      | [reference/services.md](reference/services.md)           |
| Raising the target framework, or calling an API the release notes obsoleted      | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing ASP.NET Core code                                | [reference/anti-patterns.md](reference/anti-patterns.md) |
