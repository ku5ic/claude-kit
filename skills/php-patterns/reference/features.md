# Features

Suggest one only when the project's PHP version is at least its row.

| PHP | Features                                                                                                                                                                                                     |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 8.6 | Partial function application, `f(1, ?)` and `f(1, ...)`. Default values for readonly properties. `#[\Override]` on class constants and enum cases                                                            |
| 8.5 | The pipe operator `\|>`. `clone` as a function, with `$withProperties` for readonly classes. `#[\NoDiscard]`. The `uri` extension, always on. `array_first`, `array_last`                                    |
| 8.4 | Property hooks. Asymmetric visibility, `public protected(set)`. Lazy objects. `#[\Deprecated]`. `new Foo()->method()` without wrapping parentheses. `array_find`, `array_find_key`, `array_any`, `array_all` |
| 8.3 | Typed class constants. `#[\Override]`, which checks the method exists in a parent or interface. Dynamic class constant fetch `C::{$name}`. `json_validate()`                                                 |
| 8.2 | Readonly classes. DNF types. `null`, `false`, and `true` as standalone types. `#[\SensitiveParameter]`                                                                                                       |
| 8.1 | Enums. Readonly properties. First-class callables `f(...)`, the same as `Closure::fromCallable`. `never`. `new` in initializers. Intersection types                                                          |
| 8.0 | Named arguments, attributes, constructor promotion, union types, `match`, nullsafe `?->`, `throw` as an expression, `str_contains`, `str_starts_with`, `str_ends_with`                                       |

- `match` compares strictly, unlike `switch`.
- 8.6 turns on `session.use_strict_mode`, `session.cookie_httponly`, and `session.cookie_samesite=Lax` by default.
