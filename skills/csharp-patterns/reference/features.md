# Features

## Arrived in

Suggest one only when the project's C# version is at least its row.

| C#  | Feature                                                                                                                                       |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| 15  | `union` types, `closed` class hierarchies, extension indexers, collection expression arguments `[with(capacity: n), ..values]`                |
| 15  | Labeled `break` and `continue`, in place of Boolean flags and `goto`. Memory safety is a preview                                              |
| 14  | The `field` keyword, in place of a hand-declared backing field                                                                                |
| 14  | Extension members: `extension(...)` blocks with extension properties and static extension members                                             |
| 14  | Null-conditional assignment, `customer?.Order = GetCurrentOrder();`, in place of an `if (customer is not null)` check                         |
| 14  | Partial constructors and events, user-defined compound assignment, lambda parameter modifiers without types                                   |
| 13  | `params` collections, such as `params Span<T>`. `System.Threading.Lock`. Partial properties                                                   |
| 12  | Primary constructors on any class or struct, collection expressions `[..]` with spread `..e`, aliases for any type, `ref readonly` parameters |
| 11  | Raw string literals, `required` members, list patterns, file-local types, generic attributes, UTF-8 literals                                  |
| 10  | `global using`, file-scoped namespaces, record structs                                                                                        |
| 9   | Records, init-only setters, top-level statements, relational and `and`, `or`, `not` patterns such as `is not null`                            |
| 8   | Nullable reference types, switch expressions, property, tuple, and positional patterns, `using` declarations, indices and ranges, `??=`       |

## Usings

- `global using` applies to the whole project and goes before every other `using` and declaration.
- A project file's `<Using Include="..." />` adds a global using, and the `Microsoft.NET.Sdk`, `.Web`, and `.Worker` SDKs add implicit ones.
- The coding conventions put `using` directives outside a file-scoped namespace.
