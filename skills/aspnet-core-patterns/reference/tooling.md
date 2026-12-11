# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ASP.NET Core analyzers, 11.0 | Every ASP, MVC, and BL rule, at its own severity: `ASP0000`, `ASP0001`, and `ASP0026` at Warning; `ASP0008` to `ASP0010` and `ASP0024` at Error | None | Every build of an ASP.NET Core project |
| .NET SDK analyzers 11.0.100 | None of the web security rules | `CA1849`, `CA3002`, `CA3007` | `dotnet_diagnostic.<id>.severity = warning` in `.editorconfig`; csharp-patterns' tooling has the rest |
