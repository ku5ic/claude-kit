# Idioms and newer features

## Features by version

Suggest one only when the project's Ruby version is at least its version.

| Since | Feature                                                                                                        |
| ----- | -------------------------------------------------------------------------------------------------------------- |
| 4.0   | `Set` and `Pathname` are core classes                                                                          |
| 4.0   | A line starting with `\|\|`, `&&`, `and`, or `or` continues the line before it                                 |
| 4.0   | `Array#find` and `Array#rfind`                                                                                 |
| 3.4   | `it` names a block's one parameter, as in `ary.map { it.upcase }`, a shorter `_1` for one-line blocks          |
| 3.2   | `Data.define` for immutable value objects, with `with` for a changed copy                                      |
| 3.2   | Anonymous `*` and `**` forward as arguments. `Struct.new` takes keyword arguments without `keyword_init: true` |
| 3.1   | Hash and keyword shorthand, `{x:, y:}` and `foo(x:, y:)` for `{x: x, y: y}`                                    |
| 3.1   | The pin operator takes an expression, as in `in ^(n + 2)`                                                      |
| 3.0   | Endless methods (`def square(x) = x * x`), `Hash#except`, and `case/in` out of experimental                    |

## Keyword arguments

- Since 3.0, a Hash passed positionally to a method that takes only keywords raises `ArgumentError`. Pass it as `foo(**h)`.
- Declare keywords explicitly (`k:`, `**kwargs`). To delegate, take `(*args, **kwargs, &block)` or `(...)`.
- `ruby2_keywords` exists only for code that must run on 2.6 through 3.0. On the 4.1 development line it's deprecated, with removal planned for 4.4.

## Pattern matching

- `case/in` with no matching branch and no `else` raises `NoMatchingPatternError`.
- A hash pattern matches a subset of the keys. An array pattern must match the whole array.
- `expr => pattern` raises on a mismatch, and `expr in pattern` returns true or false. Neither takes an `if` or `unless` guard.
- A class joins pattern matching by defining `deconstruct` and `deconstruct_keys`.

## Data and Struct

- `Data` has no member writers and every member is required, which makes it a value object. A member holding a mutable object can still be changed through it.
- `Struct` is a container whose members can be reassigned. Use it when the object is meant to change.

## Frozen string literals

- `# frozen_string_literal: true` must sit in the file's first comment section. Interpolated strings aren't frozen by it.
- Since 3.4, mutating a string literal in a file without the comment warns, under `-W:deprecated` or `Warning[:deprecated] = true`. `+"literal"` gives a mutable copy.
