# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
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
