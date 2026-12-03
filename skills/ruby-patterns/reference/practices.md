# Practices

From the Ruby docs and the RubyGems guides.

## `Point = Data.define(:x, :y)`

`info`. Use `Data` for a value object: it has no member writers, every member is required, and `with` returns a changed copy. A member holding a mutable object can still be changed through it, since `Data` doesn't freeze its members. Use `Struct` when the object is meant to change.

## `def ==(other)`, with `eql?` and `hash`

`info`. Override `==` for value equality. A class that overrides `eql?` must also override `hash`, so equal objects hash the same, and the docs' best practice for `hash` is `Array#hash` over the class and the values that matter.

```ruby
def hash = [self.class, x, y].hash
```

Enforced by: `rubocop` `Security/CompoundHash`, off by default, for a `hash` that combines values by hand.

## `def deconstruct_keys(keys)`

`info`. A class joins pattern matching by defining `deconstruct` for array patterns and `deconstruct_keys` for hash patterns. Hash patterns take symbol keys only.

## `expr => pattern` and `expr in pattern`

`info`. `=>` raises `NoMatchingPatternError` on a mismatch, and `in` returns `true` or `false`. Neither takes an `if` or `unless` guard; a trailing `if` is parsed as a modifier on the whole expression.

## `# frozen_string_literal: true`

`info`. The magic comment must sit in the file's first comment section, and it affects only that file. Interpolated strings aren't frozen by it. `+"literal"` gives a mutable copy.

Enforced by: `rubocop` `Style/FrozenStringLiteralComment`, on by default.

## `source "https://gems.example.com" do`

`info`. With an internal gem server beside rubygems.org, a public gem under an internal gem's name can be substituted for it. Assign every internal gem to its server in a `source` block.
