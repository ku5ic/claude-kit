# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| C# 15 | `closed` and `union` are contextual keywords, so a type named `closed` is CS9380. `with(...)` as a collection expression's first element passes constructor arguments | `@closed`, `@union`, and `@with` for an existing identifier |
| C# 15 | A `closed` class's direct descendants are all known, so a `switch` expression that handles each one is exhaustive | Drop the default arm over a `closed` hierarchy |
| C# 15 | Labeled `break` and `continue` name the loop to leave | In place of a Boolean flag or a `goto` out of nested loops; IDE0410 flags the old forms |
| C# 14 | In a property accessor, `field` is the synthesized backing field. A member named `field` warns CS9258, and a local or parameter named `field` in an accessor is error CS9272 | `field` in place of a hand-declared backing field; `this.field` or `@field` for a member |
| C# 14 | `extension` is a contextual keyword | `@extension` for a type or alias with that name |
| C# 14 | Null-conditional assignment, `customer?.Order = GetCurrentOrder();` | In place of an `if (customer is not null)` check |
| .NET SDK 10.0.116, 10.0.405 | NuGet 7.0.4 fixes a package source mapping bypass, and stops sending a source's credentials to a different HTTPS origin | Update the SDK; a feed that redirects to another origin with the source's credentials stops working |
| .NET 10 | NuGet prunes packages the framework provides, by default for a project targeting .NET 10 or later. NU1510 flags a direct `PackageReference` that can go, and NU1511 a `ProjectReference` | Remove the flagged reference |
| .NET 10 | A `PackageReference` with no version is error NU1015, where it was warning NU1604 | Give it a `Version`, or a `<PackageVersion>` under central package management |
| .NET 10 | `dotnet restore` warns on vulnerable transitive packages by default, for a project targeting .NET 10 or later | Upgrade the flagged package |
| .NET 10 | `dotnet new sln` writes `.slnx` | `--format sln` for the old format; `dotnet sln migrate` converts a `.sln` |
| .NET 10 | The `Rfc2898DeriveBytes` constructors are obsolete, SYSLIB0060 | `Rfc2898DeriveBytes.Pbkdf2` |
| C# 13, .NET 9 | `System.Threading.Lock`, which the `lock` statement recognizes | `private readonly Lock _gate = new();` in place of a `new object()` lock |
| C# 13, .NET 9 | Overload resolution prefers a `params ReadOnlySpan<T>` overload, such as `string.Join`'s, so the call inside an `Expression` lambda fails with CS8640 or CS9226 | Pass an explicit array inside an expression tree |
| .NET 9 | `BinaryFormatter` throws on use, even with the settings that enabled it, and those settings are removed | `System.Text.Json`, `XmlSerializer`, or `DataContractSerializer` |
