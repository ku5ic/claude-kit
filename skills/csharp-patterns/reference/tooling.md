# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| .NET SDK analyzers, `Microsoft.CodeAnalysis.NetAnalyzers` 11.0.100 | `AnalysisMode` `Default`: a small set as build warnings, `CA2200` among them, and the rest as suggestions or off | `CA1031`, `CA1307`, `CA1310`, `CA1849`, `CA2002`, `CA2012`, `CA2100`, `CA2300`, `CA2326`, `CA3075`, `CA5350`, `CA5351`, `CA5394`; `CA2007` in a library | Every `dotnet build` of a project targeting .NET 5 or later; `dotnet_diagnostic.<id>.severity = warning` in `.editorconfig` |
| C# compiler nullable analysis | The CS86xx warnings, once `<Nullable>enable</Nullable>` is set | `<WarningsAsErrors>nullable</WarningsAsErrors>` | `dotnet build` |
| `dotnet format` | The `.editorconfig` preferences, or its defaults without one, at `--severity warn` | None | `dotnet format --verify-no-changes` in CI |
| Microsoft.VisualStudio.Threading.Analyzers 18.12.1 | Each rule at its index severity, `VSTHRD100` at Warning | None | A `PackageReference`, its severities in `.editorconfig` |
| Meziantou.Analyzer 3.0.344 | The rules its README marks enabled, `MA0009` among them | `MA0155` | A `GlobalPackageReference` in `Directory.Packages.props` |
