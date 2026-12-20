# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 4.2, 4.1.1, 4.0.2, 3.3.6 | Fixes GHSA-5xm8-8cc5-hhjg, rated critical: an API served directly, or a subclass of it, skipped an `http_basic`, `auth`, or `use` that read `configuration`, so its routes answered without it | The fixed patch of the installed line, since 4.1.0 is still open; then check that each such API answers 401 |
| 4.2 | ActiveSupport 8.0 and Rack 3.1 are the minimums, so Rails 7.2 and Rack 2.2 and 3.0 are dropped, and `Grape::Util::Header` is removed | Upgrade Rails and Rack first; `Rack::Headers` |
| 4.2 | `use`, `auth`, `http_basic`, callbacks, `rescue_from`, and `helpers` reach every route of their scope, the ones declared above them too, and a public route above an `http_basic` answers 401 | A namespace that holds only the routes to cover |
| 4.2 | `version`, `format`, `prefix`, and other settings declared after a namespace no longer reach it | Declare settings above the namespaces they apply to |
| 4.2 | A mounted API keeps what its superclass declares: helpers, callbacks, middleware, `auth`, `prefix`, `version`, and `format` | Check the paths of mounted subclasses, and drop a callback repeated as a workaround |
| 4.2 | `API.configure` values reach every mount and subclass | `mount Admin, with: { public: false }` to keep a mount as it was |
| 4.2 | `==`, `!=`, and `!` on `configuration[:key]` in a class body raise `UnevaluatedConfiguration` | Compare inside a `mounted` block |
| 4.2 | A `rescue_from :all` in a namespace or mounted API outranks the enclosing scope's handlers | Re-test errors raised under a nested catch-all |
| 4.2 | `version` raises `ArgumentError` on a Float, `nil`, or a positional options Hash | `version '1.10', using: :header, vendor: 'acme'` |
| 4.2 | An upload's tempfile is deleted once the response closes | Copy the file before handing its path to a job |
| 4.2 | A missing `requires` param reports only `is missing`, and its other validators don't run | Update specs that match the second message |
| 4.2 | With several versions, a request none of them serves answers 404, not the last version's 406 | `cascade: false` on the last version to keep the 406 |
| 4.2 | A format with no formatter raises `InvalidFormatter` for a body that isn't a String | Register a `formatter` |
| 4.2 | A `values:` Proc that needs more than one argument raises `ArgumentError` when the API is defined | A custom validator |
| 4.2 | Rails with `eager_load` compiles mounted APIs at boot, so a middleware's `initialize` runs before the workers fork | Open connections and start threads on the first request |
| 4.2 | Deprecated until 5.0: `declared` in `before_validation`, and a custom validator that reads `@scope`, takes the scope in `initialize`, or omits it from `validate` | `declared` in `after_validation`; `validation_error!(attr_name, message)` |
| 4.2 | `Grape.config.allow_undeclared_params = false` answers 400 to an undeclared param, and 5.0 makes it the default | Set it to `false` in the test suite now |
| 4.1 | Ruby 3.3.1 is the minimum | Upgrade Ruby first |
| 4.1 | `error!` raises `Grape::Exceptions::Halt` instead of throwing `:error`, skips `rescue_from` (`:all` included), and rolls back a transaction it leaves | Rescue `Halt` first where code rescues around `error!` |
| 4.1 | `logger` applies only to the API it's set on and the mounted APIs that set none | Set `logger` on each API that needs its own |
| 4.1 | Stricter params: `Integer` rejects a fraction, a nested required param with `values:` rejects `nil`, an Array param with a block rejects a non-Hash element, and a multi-type collection rejects a value it can't coerce | Expect 400 where these used to pass |
| 4.1 | `requires` and `optional` with a block take exactly one name, else `ArgumentError` | One `requires` per block |
| 4.1 | A mounted Rack app is routed as ANY, and `Rack::Head` wraps the router, so `insert_before Rack::Head` and `insert_after Rack::Head` raise when the API compiles | `insert 0` to put a middleware first |
| 4.1 | A header version with a hyphen, such as `2024-06-20`, is read whole | Declare the whole version |
| 4.1 | `ErrorResponse` is a plain frozen class, no longer a `Data` | `ErrorResponse.new` instead of `#with` |
| 4.0 | Removed: `http_digest`, the versioner's `pattern:` option, `Router.normalize_path`, and the custom validator's `@option` alias | `@options` in a custom validator |
| 4.0 | A positional options Hash for `auth`, `http_basic`, or `desc` raises `ArgumentError` | Keyword arguments |
| 4.0 | The `presence:` option of `requires` and `optional` is deprecated, and `desc`'s `default` key is renamed `default_response`; `default` still works and warns | `default_response` |
| 4.0 | `grape/testing` must be required explicitly | `require 'grape/testing'` in the test helper |
| 4.0 | An error response carries a backtrace only with `backtrace: true`, and a failed error render answers 500; `raise_rendering_errors = true` restores the raise | Pass `backtrace: true` where it's wanted |
| 4.0 | A `rescue_from` handler that returns or throws a Hash is no longer an error response | `error!(message, status)` |
| 4.0 | An Array or Set of an unsupported type raises `ArgumentError` when the API is defined | A class-level `parse`, `coerce_with:`, or `documentation: { type: Foo }` |
| 4.0 | An endpoint with helpers is a subclass of `Grape::Endpoint`, so `instance_of?` and `class.name` differ | `is_a?(Grape::Endpoint)` |
| 4.0 | Path params come back tagged UTF-8, not ASCII-8BIT | Check code that compared their encoding |
| 4.0 | `Endpoint.new` takes `http_methods:` for `method:` and `api:` for `for:` | The new keywords |
| 3.3 | Ruby 3.3 is the minimum, and `version` takes explicit keywords, so an unknown one raises | `using:`, `cascade:`, `parameter:`, `strict:`, or `vendor:` |
| 3.3 | `rescue_from` meta selectors (`:all`, `:grape_exceptions`) can't be combined with exception classes | Separate `rescue_from` calls |
| 3.3 | An exception raised inside a `rescue_from` handler is caught and answered with a generic 500 | `raise_rescue_handler_errors` (4.1) to let it propagate |
| 3.0 | Configuration moved from `ActiveSupport::Configurable` to `Dry::Configurable` | Update code that reads Grape's config |
