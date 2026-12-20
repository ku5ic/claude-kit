# csharp-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- C# version history: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-version-history
- .NET support policy: https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core
- .NET releases index: https://raw.githubusercontent.com/dotnet/core/main/release-notes/releases-index.json
- .NET breaking changes: https://learn.microsoft.com/en-us/dotnet/core/compatibility/9.0, https://learn.microsoft.com/en-us/dotnet/core/compatibility/10, https://learn.microsoft.com/en-us/dotnet/core/compatibility/11
- C# compiler breaking changes: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/breaking-changes/compiler%20breaking%20changes%20-%20dotnet%2010 and https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/breaking-changes/compiler%20breaking%20changes%20-%20dotnet%2011

### Version notes

Checked: 2026-12-20 against https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core

- C# 15 and .NET 11 (2026-11-10, latest 11.0.1 on 2026-12-08): STS, supported to 2028-11-14. `closed` and `union` keywords, labeled `break` and `continue`; memory safety the one preview.
- C# 14 and .NET 10 (2025-11-11, latest 10.0.16 on 2026-12-08): LTS, supported to 2028-11-14. The `field` and `extension` keywords; NuGet pruning, NU1015, transitive audit, `.slnx`.
- C# 13 and .NET 9 (2024-11-12): out of support since 2026-11-10, as is .NET 8. `Lock`, `params` span overloads; `BinaryFormatter` throws.

### Claims

- Default C# 15 for `net11.0`: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-15
- Support dates: https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core

## reference/upgrades.md

### Claims

- C# 15 keywords, `closed` and `union`: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/breaking-changes/compiler%20breaking%20changes%20-%20dotnet%2011
- C# 15 `closed` exhaustiveness and labeled `break` and `continue`, IDE0410: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-15
- C# 14 `field` and `extension`: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/breaking-changes/compiler%20breaking%20changes%20-%20dotnet%2010 and https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-14
- C# 14 null-conditional assignment: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-14
- NuGet 7.0.4: https://learn.microsoft.com/en-us/nuget/release-notes/nuget-7.0, https://github.com/dotnet/core/blob/main/release-notes/10.0/10.0.16/10.0.16.md
- .NET 10 pruning, NU1510 and NU1511: https://learn.microsoft.com/en-us/nuget/consume-packages/package-references-in-project-files
- .NET 10 NU1015: https://learn.microsoft.com/en-us/dotnet/core/compatibility/sdk/10.0/nu1015-packagereference-version
- .NET 10 transitive audit: https://learn.microsoft.com/en-us/dotnet/core/compatibility/sdk/10.0/nugetaudit-transitive-packages
- .NET 10 `.slnx`: https://learn.microsoft.com/en-us/dotnet/core/compatibility/sdk/10.0/dotnet-new-sln-slnx-default and https://learn.microsoft.com/en-us/dotnet/core/tools/dotnet-sln
- .NET 10 SYSLIB0060: https://learn.microsoft.com/en-us/dotnet/fundamentals/syslib-diagnostics/obsoletions-overview
- C# 13 `Lock`: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/statements/lock
- C# 13 `params` span overloads: https://learn.microsoft.com/en-us/dotnet/core/compatibility/core-libraries/9.0/params-overloads
- .NET 9 `BinaryFormatter`: https://learn.microsoft.com/en-us/dotnet/core/compatibility/serialization/9.0/binaryformatter-removal

## reference/anti-patterns.md

### Claims

- `async void`, blocking, LINQ: https://learn.microsoft.com/en-us/dotnet/csharp/asynchronous-programming/async-scenarios
- `ValueTask`: https://learn.microsoft.com/en-us/dotnet/api/system.threading.tasks.valuetask-1
- `DisposeAsync` without `Dispose`: https://learn.microsoft.com/en-us/dotnet/standard/garbage-collection/implementing-disposeasync
- `CancellationTokenSource`: https://learn.microsoft.com/en-us/dotnet/standard/threading/cancellation-in-managed-threads
- `lock` targets and `await`: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/statements/lock
- `Lock` cast, CS9216: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/compiler-messages/lock-semantics
- Enforced by, `CS9216` at level 1 and the default warning level: https://github.com/dotnet/roslyn/blob/main/src/Compilers/CSharp/Portable/Errors/ErrorFacts.cs and https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/compiler-options/errors-warnings
- `HttpClient`: https://learn.microsoft.com/en-us/dotnet/fundamentals/networking/http/httpclient-guidelines
- Insecure deserializers: https://learn.microsoft.com/en-us/dotnet/standard/serialization/binaryformatter-security-guide
- `TypeNameHandling`: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/ca2326
- DTD processing: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/ca3075
- SQL: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/ca2100
- Regex: https://learn.microsoft.com/en-us/dotnet/standard/base-types/best-practices-regex
- `Random`: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/ca5394
- Weak and broken algorithms: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/ca5350 and https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/ca5351
- `throw ex`: https://learn.microsoft.com/en-us/dotnet/standard/exceptions/best-practices-for-exceptions
- General catch: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/ca1031
- `StringComparison`: https://learn.microsoft.com/en-us/dotnet/standard/base-types/best-practices-strings; `Equals(String)` is ordinal: https://learn.microsoft.com/en-us/dotnet/api/system.string.equals
- Records, `with`, computed properties, EF Core: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/builtin-types/record
- `DateTime.Now`: https://learn.microsoft.com/en-us/dotnet/core/testing/unit-testing-best-practices and https://learn.microsoft.com/en-us/dotnet/standard/datetime/timeprovider-overview
- `[Ignore]`: https://docs.nunit.org/articles/nunit/writing-tests/attributes/ignore.html, https://learn.microsoft.com/en-us/dotnet/api/microsoft.visualstudio.testtools.unittesting.ignoreattribute, https://xunit.net/xunit.analyzers/rules/xUnit1004
- Enforced by, CA rules and their .NET 11 defaults: each rule's page under https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/quality-rules/
- Enforced by, `VSTHRD100`: https://microsoft.github.io/vs-threading/analyzers/index.html
- Enforced by, `MA0155` and `MA0009`: https://github.com/meziantou/Meziantou.Analyzer/blob/main/README.md

## reference/practices.md

### Claims

- `ConfigureAwait`: https://learn.microsoft.com/en-us/dotnet/standard/asynchronous-programming-patterns/consuming-the-task-based-asynchronous-pattern and https://learn.microsoft.com/en-us/dotnet/csharp/asynchronous-programming/async-scenarios
- Nullable and `!`: https://learn.microsoft.com/en-us/dotnet/csharp/fundamentals/null-safety/nullable-reference-types and https://learn.microsoft.com/en-us/dotnet/csharp/advanced-topics/update-applications/nullable-migration-strategies
- `using` placement: https://learn.microsoft.com/en-us/dotnet/csharp/fundamentals/coding-style/coding-conventions and https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/keywords/using-directive
- `DateTime` in UTC, `DateTimeOffset`: https://learn.microsoft.com/en-us/dotnet/standard/datetime/choosing-between-datetime
- Preview, memory safety: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-15
- Lock files: https://learn.microsoft.com/en-us/nuget/consume-packages/package-references-in-project-files
- Central package management: https://learn.microsoft.com/en-us/nuget/consume-packages/central-package-management

## reference/tooling.md

### Claims

- .NET SDK analyzers, default mode, .NET 5 or later: https://learn.microsoft.com/en-us/dotnet/fundamentals/code-analysis/overview and https://learn.microsoft.com/en-us/dotnet/core/project-sdk/msbuild-props
- `Microsoft.CodeAnalysis.NetAnalyzers` 11.0.101: https://www.nuget.org/packages/Microsoft.CodeAnalysis.NetAnalyzers
- Nullable as errors: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/compiler-options/errors-warnings
- `dotnet format`: https://learn.microsoft.com/en-us/dotnet/core/tools/dotnet-format
- Threading analyzers: https://microsoft.github.io/vs-threading/analyzers/index.html, https://microsoft.github.io/vs-threading/analyzers/installation.html, https://www.nuget.org/packages/Microsoft.VisualStudio.Threading.Analyzers
- Meziantou.Analyzer: https://github.com/meziantou/Meziantou.Analyzer/blob/main/README.md and https://www.nuget.org/packages/Meziantou.Analyzer
