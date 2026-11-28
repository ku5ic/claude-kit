# Upgrades

## Removed

| In  | Removed                                                                                                                                                                           |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 26  | strstreams (`std::strstream`), the codecvt facets and `std::wstring_convert`, the `shared_ptr` atomic access functions, array comparisons, arithmetic conversions on enumerations |
| 17  | `std::auto_ptr`, `std::random_shuffle`, the `register` keyword, trigraphs, `++` on `bool`, dynamic exception specifications, `std::unexpected`                                    |

## Deprecated

- 26: `std::is_trivial` and `memory_order::consume`.
- 23: `std::aligned_storage` and `std::aligned_union`, and `numeric_limits::has_denorm`.
- 20: some uses of `volatile`, the implicit capture of `this` through `[=]`, and a comma inside a subscript.
