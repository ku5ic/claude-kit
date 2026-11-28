# Features

## C++20

Concepts, modules, coroutines, and ranges; `std::format`, `std::span`, `std::jthread`; designated initializers, `<=>`, `consteval`, and `constinit`.

## C++23

Deducing `this`; `std::expected`, `std::print` and `std::println`, `import std`, `std::mdspan`, `std::flat_map` and `std::flat_set`, `std::to_underlying`, `std::generator`, `std::stacktrace`, `std::unreachable`, `std::move_only_function`; `[[assume]]` and `if consteval`.

## Compiler support

| Feature         | GCC                           | Clang | MSVC          |
| --------------- | ----------------------------- | ----- | ------------- |
| Concepts        | 10                            |       | VS 2019 16.3  |
| Modules         | 11, experimental, `-fmodules` | 15    | VS 2019 16.8  |
| Coroutines      |                               |       | VS 2019 16.8  |
| `consteval`     |                               | 17    | VS 2019 16.10 |
| Deducing `this` | 14                            | 18    | VS 2022 17.13 |

## C++26, behind a flag

- In GCC 15: `#embed`, pack indexing, and `= delete("reason")`. Clang has pack indexing from 19.
- In GCC 16: contracts, and reflection with `-freflection`. Clang has neither.
- Erroneous behavior for uninitialized reads, with `[[indeterminate]]`, in GCC 16.
- `std::execution` has no compiler support listed.
