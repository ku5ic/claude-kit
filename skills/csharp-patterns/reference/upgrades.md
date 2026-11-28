# Upgrades

## Support

| .NET | Released   | Type | End of support |
| ---- | ---------- | ---- | -------------- |
| 11   | 2026-11-10 | STS  | 2028-11-14     |
| 10   | 2025-11-11 | LTS  | 2028-11-14     |
| 9    | 2024-11-12 |      | 2026-11-10     |
| 8    | 2023-11-14 |      | 2026-11-10     |

Even-numbered releases are LTS and odd-numbered ones STS.

## Changes a reviewer hits

- `BinaryFormatter` always throws on .NET 9 and later, and the settings that enabled it are gone. Move to another serialization format.
- On .NET 10 and later, NuGet prunes packages the framework already provides. NU1510 flags a direct `PackageReference` that can go, and NU1511 a `ProjectReference`.
- The .NET 10 SDK's `dotnet new sln` writes `.slnx`, and `dotnet sln migrate` converts a `.sln`.

## Lock files

- `packages.lock.json` is written when the project sets `<RestorePackagesWithLockFile>true</RestorePackagesWithLockFile>`, and once it exists, restore uses it. `dotnet restore --locked-mode`, or `RestoreLockedMode=true`, turns on locked mode.
- The docs say to commit the lock file for an application, not for a library.
- Several projects in one directory each get a lock file named for the project, such as `packages.Api.lock.json`.

## Central package management

- `Directory.Packages.props` with `ManagePackageVersionsCentrally` holds each `<PackageVersion>`. A project's `<PackageReference>` then carries no `Version`, and `VersionOverride` overrides one.
- Only the nearest `Directory.Packages.props` is imported. NU1507 warns when more than one package source is configured.
