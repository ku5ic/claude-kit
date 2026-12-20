# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: params and validators, errors and callbacks, versions and mounting, routes, auth, and entities.

## `Model.create!(params)`

`failure`. It takes every param the request sent, declared or not. `declared(params)` filters out the params passed but not declared. Pass `declared(params)`.

## `declared(params)` in a `before` filter

`warning`. `declared` isn't available there, since `before` filters run before coercion. Call it in the endpoint.

## `requires :name` with no `allow_blank: false`

`warning`. `requires` only checks that the param was sent, so an empty or whitespace-only value passes. Add `allow_blank: false` where a value must be present.

## `optional :status, values: %w[a b]` with no `allow_blank: false`

`warning`. A missing key, a `nil`, and any value that coerces to `nil` pass the `values:` check. Add `allow_blank: false` to reject blanks while still allowing the key to be absent.

## `regexp:` with no `allow_blank: false`

`warning`. The validator passes when the param is sent with no value, for `requires` and `optional` alike. Add `allow_blank: false`.

## `mutually_exclusive` with a required param

`failure`. Two required params in one set make the endpoint useless, since no request is ever valid. A `:default` in a `mutually_exclusive` set raises too. Keep required params out of the set.

## `given :type` after `optional :kind, as: :type`

`warning`. `given` takes the name a param is declared with, not the `as:` rename, and the renamed one raises `UnknownParameter`.

## A custom validator class named `Length`

`failure`. A custom validator registers under its underscored class name for every API in the process, so `Length` replaces the built-in `length` validator everywhere. Pick a name no built-in uses.

## State set in `validate_param!`

`warning`. Each validator is instantiated once, at route definition, and frozen. Do setup in `initialize`.

## A bare `rescue` around `error!`

`warning`. `error!` raises `Grape::Exceptions::Halt`, a `StandardError`, so `rescue => e` swallows the error response. Rescue `Grape::Exceptions::Halt` first and re-raise it.

## `rescue_from`, `use`, or `http_basic` declared below a route

`warning`. On 4.0 and 4.1 it skips the routes above it, and so do `before`, `after`, and `helpers`. From 4.2 each reaches every route of its scope. Declare it above the routes, in a namespace that holds only the ones it covers, so every version agrees.

## `http_basic { ... } unless configuration[:public]` in a class body

`failure`. `configuration[:public]` is a placeholder there and always truthy, so the authentication is never declared. Move the condition into a `mounted` block.

## `mount RackApp` under an API with `http_basic`

`failure`. A mounted Rack app is called directly, so the API's authentication, callbacks, and middleware don't run for it. Wrap the app with its own authentication before mounting it.

## `rescue_from StandardError` before `rescue_from MyError`

`warning`. In a scope the handler registered first wins, so the narrower one never runs. Register the specific class first.

## `rescue_from :all` as the only handler

`warning`. It acts like a bare `rescue`: an exception that isn't a `StandardError` must be rescued explicitly, and `InvalidVersionHeader` is never caught, even by `:all`.

## Cleanup in an `after` callback

`warning`. `after` doesn't run when the API fails. Put code that must run in `finally`.

## An older version mounted first

`warning`. Mount newer versions before older ones.

## `version 'v1', strict: true` with `cascade` left on

`info`. A missing or wrong `Accept` header answers 404, not 406. Set `cascade: false` to get 406.

## `version 1.10`

`failure`. Before 4.2, a Float is turned into a String, so `1.10` becomes `"1.1"`. From 4.2 it raises `ArgumentError`. Write `version '1.10'`.

## The Grape app first in `Rack::Cascade`

`warning`. A 404 or 405 from Grape sends the request on to the next app, which may answer with the wrong 404 page. Mount the Grape app last.

## A catch-all 404 route anywhere but the end

`failure`. It accepts every request, so routes after it never match. Define it at the very end of the API.

## Side effects in a remounted API's namespace or params blocks

`warning`. Remounting runs them once per mount. Per-mount logic goes in `mounted do`.

## `get ':filename'` with a dotted value

`warning`. A dot starts the format suffix, so a captured segment never holds one: the value fails to route or arrives cut short, and the declared type makes no difference. Percent-encode the dot, or allow it with a requirement.

## `http_basic` comparing credentials with `==`

`warning`. The README asks for a comparison that isn't open to a timing attack. Use a constant-time compare.

## Two `expose :foo` with different conditions

`warning`. grape-entity exposures with the same name and conditions silently overwrite one another. Give each a distinct name.
