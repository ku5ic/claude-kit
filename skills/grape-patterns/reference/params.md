# Params

## `declared(params)`

- `declared(params)` drops every param the request sent that the block didn't declare. Pass it, not `params`, to a model, as in `User.create!(declared(params))`.
- `declared` isn't available in a `before` filter, which runs before coercion.

## Validators

- `requires` alone checks only that the param was sent. Add `allow_blank: false` to reject an empty or whitespace-only value.
- An `optional` param with `values:` or `regexp:` passes when it's missing. `values:` also passes `nil` unless `allow_blank: false` is set.
- Never put a required param in an `exactly_one_of` or `mutually_exclusive` set. A `:default` in a `mutually_exclusive` set raises.
- `given` tests with `blank?` and takes the declared name. The `as:` rename raises `UnknownParameter`.
- A custom validator reads `@options`. The `@option` alias is gone since 4.0.
- Since 4.1, `requires` and `optional` with a block take exactly one name.

## Coercion

- Coercion is followed by a type check.
- Since 4.1, an `Integer` param rejects a fraction, an Array param with a block rejects an element that isn't a Hash, and a multi-type collection rejects a value it can't coerce.
- Since 4.1, a required param with `values` rejects `nil` in a nested scope.
- `coerce_with` runs on `nil` but not on a missing param.
- `Array[JSON]` wraps a single object in an array. For a strict shape, use `type: Array, coerce_with: JSON`.
- A block with no `type:` raises `MissingGroupType`. A `default` that fails its own `values:` raises `IncompatibleOptionValues` when the API loads.
- Since 4.0, an Array or Set of an unsupported type raises `ArgumentError` when the API loads.

## Reusable params

- Define `params :pagination do ... end` inside `helpers`, then `use :pagination`. An unknown name raises when the API compiles.

## Route params

- A `route_param` overrides a regular param of the same name. `type:` validates it.
- A dot in a path value starts the format suffix, so the value is cut short and the request still returns 200. Percent-encode the dot, or allow it with a `requirements:` pattern.
