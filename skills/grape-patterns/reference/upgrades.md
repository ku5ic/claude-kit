# Upgrades

## 4.1 (2026-10-31)

- Ruby 3.3.1 or later.
- `error!` raises `Grape::Exceptions::Halt` instead of throwing `:error`.
- `logger` applies only to the API it's set on.
- Stricter params: `Integer` rejects fractions, required params with `values` reject `nil` when nested, Array params with a block reject non-Hash elements, and multi-type collections reject what they can't coerce.
- Mounted Rack apps are routed as ANY, and `Rack::Head` wraps the router.
- Header versions with hyphens, such as `2024-06-20`, are read whole.
- Added: the `:jsonl` and `:md` formatters and the `raise_rescue_handler_errors` setting.

## 4.0 (2026-09-07)

- Removed: `http_digest`, the versioner `pattern` option, `Router.normalize_path`, and the deprecations announced in 3.2 and 3.3, the `@option` alias among them.
- Deprecated: the `presence:` option, and `desc`'s `default` in favor of `default_response`.
- `grape/testing` must be required explicitly.
- Backtraces only with `backtrace: true`. A failed error render returns 500, and `raise_rendering_errors = true` restores the raise.
- A rescue handler can't return a Hash, and a registration below a route no longer reaches it.
- `Endpoint.new` takes `http_methods:` for `method:` and `api:` for `for:`.

## 3.3

- Ruby 3.3 or later. `version` takes explicit keywords, so an unknown key such as `format:` raises.
- `rescue_from` meta selectors can't be combined with exception classes.
- An exception raised inside a `rescue_from` handler is caught and answered with a generic 500.

## 3.0 to 3.2

- Configuration moved to `Dry::Configurable`.
- `return` in an endpoint block is deprecated. Use `next`.
