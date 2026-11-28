# Endpoints

## Order of declarations

- `version`, `format`, `content_type`, and `prefix` apply only to routes declared after them.
- Since 4.0, `use`, `helpers`, `before`, `after`, and `rescue_from` declared below a route don't reach it. Declare them above the routes they cover.
- `before` and `after` callbacks are inherited whether declared before or after a `mount`.

## Errors

- `rescue_from :all` acts like Ruby's bare `rescue`. Rescue other exceptions explicitly. `InvalidVersionHeader` is never caught, even by `:all`.
- In a scope, the handler registered first wins.
- `rescue_from :grape_exceptions` is opt-in. Since 4.0 it outranks a catch-all class handler, and a handler for one Grape class still wins over it.
- Since 4.0, a handler returning a Hash is no longer an error response. Call `error!(message, status)`.
- Since 4.0, backtraces and `original_exception` appear only with `backtrace: true`. A failed error render returns 500.
- `error!` raises `Grape::Exceptions::Halt`, which Grape renders without `rescue_from`. It's a `StandardError`, so a bare `rescue => e` around it catches it. Rescue `Grape::Exceptions::Halt` first and re-raise.
- Since 4.1, `error!` raises instead of throwing `:error`, so a transaction around it rolls back.

## Versioning and mounting

- Mount newer versions before older ones. A request no version matches falls through to the next Rack app.
- Strategies are `:path` (the default), `:header`, `:accept_version_header`, and `:param`. A version param in the request body isn't read.
- `strict: true` returns 406 for a missing or wrong `Accept` header only with `cascade: false`. Otherwise the response is 404.
- Write a version as a String. A Float raises `ArgumentError`, and `version '1.10'` stays `1.10`.
- Behind `Rack::Cascade`, mount the Grape app last, or its 404 falls through to the next app.
- A catch-all 404 route goes at the very end of the API.
- Remounting runs the namespace and params blocks once per mount, so keep side effects out of them. Per-mount logic goes in `mounted do`.

## Format

- `format :json` serves JSON only. Another extension returns 404, and `?format=xml` returns 406.
- A request body of an unsupported type returns 415, and so does one with no Content-Type unless `default_format` is set.

## Responses

- POST returns 201 and the rest 200 by default.
- `body false` returns 204 with no body or content type. Set `status` after it for another code.
- `present obj, with: Entity` needs the grape-entity gem. Since 4.0, `present` no longer finds a top-level `::Entity`.

## Authentication

- `http_basic` runs its block in the endpoint and covers the namespace and its children, not its parents. Compare credentials in a way that isn't open to a timing attack.
- `http_digest` is gone since 4.0. OAuth2 isn't built in.
