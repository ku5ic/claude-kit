---
name: csharp-patterns
description: C# patterns for nullable types, records, pattern matching, async and HttpClient, locks, and .NET 9 to 11 changes. Load before any edit to a .cs or .csproj file, however small, and for C# questions.
---

# C# patterns

Default assumption: C# 15 on .NET 11, released November 2026.

- A feature applies only when the project's C# version has it. The feature table gives the version each arrived in.
- .NET 11 is STS and .NET 10 is LTS, both supported to 2028-11-14. .NET 8 and 9 are out of support.
- ASP.NET Core is aspnet-core-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                       | Read                                                     |
| ---------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing a type, a pattern, a property, or a feature from a recent C# release | [reference/features.md](reference/features.md)           |
| Writing `async` code, a `lock`, or an `HttpClient` call                      | [reference/async.md](reference/async.md)                 |
| Raising the target framework, or adding a package reference                  | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing C# code                                      | [reference/anti-patterns.md](reference/anti-patterns.md) |
