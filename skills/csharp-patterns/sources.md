# csharp-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- C# version history: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-version-history
- .NET support policy: https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core

### Version notes

Checked: 2026-11-28 against https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core

- C# 15 and .NET 11 (2026-11-10): STS, supported to 2028-11-14. Union types, closed hierarchies, labeled `break` and `continue`.
- C# 14 and .NET 10 (2025-11-11): LTS, supported to 2028-11-14. The `field` keyword, extension members, null-conditional assignment.
- C# 13 and .NET 9 (2024-11-12): out of support since 2026-11-10. `Lock`, `params` collections. `BinaryFormatter` always throws.

## reference/features.md

### Claims

- Arrived in, C# 8 to 13 rows: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-version-history
- Arrived in, C# 14 rows: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-14
- Arrived in, C# 15 rows: https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-15
- Usings, `global using` and implicit usings: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/keywords/using-directive
- Usings, placement: https://learn.microsoft.com/en-us/dotnet/csharp/fundamentals/coding-style/coding-conventions

## reference/async.md

### Claims

- Async, `async void`, blocking, `ConfigureAwait`, lazy LINQ: https://learn.microsoft.com/en-us/dotnet/csharp/asynchronous-programming/async-scenarios
- Locks: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/statements/lock
- HttpClient: https://learn.microsoft.com/en-us/dotnet/fundamentals/networking/http/httpclient-guidelines

## reference/upgrades.md

### Claims

- Support: https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core
- `BinaryFormatter`: https://learn.microsoft.com/en-us/dotnet/core/compatibility/serialization/9.0/binaryformatter-removal
- Package pruning, and Lock files: https://learn.microsoft.com/en-us/nuget/consume-packages/package-references-in-project-files
- `.slnx`: https://learn.microsoft.com/en-us/dotnet/core/tools/dotnet-sln
- Central package management: https://learn.microsoft.com/en-us/nuget/consume-packages/central-package-management

## reference/anti-patterns.md

### Claims

- `async void`, `.Result` and `.Wait()`: https://learn.microsoft.com/en-us/dotnet/csharp/asynchronous-programming/async-scenarios
- `HttpClient`: https://learn.microsoft.com/en-us/dotnet/fundamentals/networking/http/httpclient-guidelines
- `lock` targets, `await` in a `lock`: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/statements/lock
- `BinaryFormatter`: https://learn.microsoft.com/en-us/dotnet/core/compatibility/serialization/9.0/binaryformatter-removal
- `DateTime.Now`: https://learn.microsoft.com/en-us/dotnet/core/testing/unit-testing-best-practices
- NUnit `[Ignore]`: https://docs.nunit.org/articles/nunit/writing-tests/attributes/ignore.html
