---
name: aspnet-core-patterns
description: ASP.NET Core endpoints and middleware. Load before any edit or answer about an ASP.NET Core app, however small, with csharp-patterns.
---

# ASP.NET Core patterns

Default assumption: ASP.NET Core 11 on .NET 11, per the ASP.NET Core release notes and the .NET support policy. 11 (STS) and 10 (LTS) are supported to 2028-11-14; 8 and 9 reached end of support on 2026-11-10.

A row applies when the app's `TargetFramework` is at least the row's version.

C# itself is csharp-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Writing, changing, or reviewing ASP.NET Core code, or raising the target framework | [reference/upgrades.md](reference/upgrades.md), [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Editing `Program.cs`: middleware, CORS, HTTPS, auth, error pages, OpenAPI, or services | [reference/program.md](reference/program.md) |
| Configuring the ASP.NET Core or .NET SDK analyzers | [reference/tooling.md](reference/tooling.md) |
