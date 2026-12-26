# Audit checks

A row of `tokens.tsv` is a candidate. Read its line before it's a finding, and report only rows under the target.

- Hard-coded. A `hard-coded` row, with the tokens that hold the value in `see`. It's a finding when one of those tokens is meant for that use. `rg` finds what the command doesn't compare, a length in an inline style object and a named color. A value with no token is a lower `info` finding.
- Unused. A `token` row with 0 uses, once `rg` finds no theme access in code either. A token that sets a dependency's theme, such as a component library's, is used by that dependency, so check the package first. `?` uses makes the token `unverified`, with the reason in `see`, such as a class name built from a string (`bg-${x}`).
- Undefined. An `undefined` row. One with `fallback` as its value is `info`. When `see` says a dependency may set it, find where that dependency does, or mark it `unverified`.
- Duplicate. A `duplicate` row, a token that isn't an alias and has the value of the one in `see` in every theme. The finding is the missing alias. Two that mean different things and only happen to match aren't one.
- Contrast. Foreground and background pairs come from naming (`on-*`, text on surface) or from use together in a component. Resolve each alias to its color and run `kit contrast` once per mode. Mark a pair `unverified` when a color won't resolve, the command can't read its format, or the background is see-through.
