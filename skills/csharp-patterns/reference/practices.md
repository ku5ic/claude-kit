# Practices

From the .NET and C# docs on Microsoft Learn, and the NuGet docs.

## `await task.ConfigureAwait(false)` in library code

`info`. In reusable library code, `ConfigureAwait(false)` is usually preferred, since it avoids context hops and reduces deadlock risk for callers that block. App code that updates a UI often needs the context. A wrong setting can cost performance or deadlock.

Enforced by: .NET SDK analyzers `CA2007`, off by default.

## `<Nullable>enable</Nullable>`, and `!` sparingly

`info`. Recent .NET templates set `<Nullable>enable</Nullable>`; a migrated project ends with it set and no `#nullable` directives. Use the null-forgiving `!` sparingly, since each one is a place the compiler can no longer protect you: prefer a null check, a restructure, or an annotation.

Enforced by: the compiler's nullable warnings, on once the nullable context is enabled.

## `using` directives inside a `namespace`

`info`. Put `using` directives outside the namespace declaration; one inside is context-sensitive and complicates name resolution. A `global using` applies to the whole project and goes before every non-global `using` and every declaration, as does a project file's `<Using Include="..." />`. The Microsoft.NET.Sdk, .Web, and .Worker SDKs add implicit global usings.

## `DateTime` saved or shared in local time

`info`. When saving or sharing `DateTime` data, use UTC and set its `Kind` to `DateTimeKind.Utc`; only a UTC value identifies one point in time. The docs suggest `DateTimeOffset` as the default date and time type.

## `<LangVersion>preview</LangVersion>`

`warning`. A preview feature can change between releases, so never suggest one for code that ships without it. Memory safety is the one preview feature in C# 15.

## `packages.lock.json`

`info`. `<RestorePackagesWithLockFile>true</RestorePackagesWithLockFile>` writes it, and once it exists restore uses it; `dotnet restore --locked-mode`, or `RestoreLockedMode=true`, fails on a mismatch. Commit it for an application, not for a library other projects depend on. Several projects in one directory each get one named for the project, such as `packages.Api.lock.json`.

## `<PackageReference Include="..." Version="..." />` under central package management

`info`. With `ManagePackageVersionsCentrally`, `Directory.Packages.props` holds each `<PackageVersion>`, and a `<PackageReference>` carries no `Version`; `VersionOverride` overrides one. Only the nearest `Directory.Packages.props` is imported. NU1507 warns when more than one package source is configured.
