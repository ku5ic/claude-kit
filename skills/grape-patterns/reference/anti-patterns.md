# Anti-patterns

Severity rubric: `skills/report-format`.

## `params` passed to a model

`failure`. `Model.create!(params)` takes every param the request sent, declared or not. Pass `declared(params)`.

## `requires` with no `allow_blank: false`

`warning`. `requires` only checks that the key was sent, so an empty string passes. Add `allow_blank: false` where a value must be present.

## `optional` with `values:` and no `allow_blank: false`

`warning`. A missing or `nil` value passes the `values:` check. Add `allow_blank: false` when `nil` isn't a valid choice.

## A bare `rescue` around `error!`

`warning`. `Grape::Exceptions::Halt` is a `StandardError`, so the rescue swallows the error response. Rescue `Grape::Exceptions::Halt` first and re-raise.

## `rescue_from` declared below its routes

`warning`. Since 4.0 it doesn't reach routes declared above it, and neither do `use`, `helpers`, `before`, or `after`. Move it above them.

## An older version mounted first

`warning`. Mount newer versions before older ones.

## `strict: true` with `cascade` left on

`info`. The missing-header response is 404, not the 406 `strict:` suggests. Set `cascade: false` to get 406.

## A Float version

`warning`. `version 1.10` raises `ArgumentError`. Write `version '1.10'`.

## `http_basic` comparing with `==`

`warning`. The README asks for a comparison that isn't open to a timing attack. Use a constant-time compare.

## `return` in an endpoint block

`info`. Deprecated since 3.x. Use `next`.
