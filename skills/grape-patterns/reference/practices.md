# Practices

From the Grape README at the 4.2.2 tag, and grape-entity.

Contents: declared params, coercion, reusable and route params, declaration order, errors, versions, formats, responses, entities, and auth.

## `declared(params, include_missing: false)`

`info`. `declared` filters out undeclared params, includes declared optional ones that weren't passed, and applies `as:` renames. With `include_missing: false`, a param with a `nil` value is still returned, since `nil` isn't missing. It doesn't evaluate `given` blocks unless passed `evaluate_given: true`.

## `requires :tags, type: Array[JSON]`

`info`. Coercion is followed by a type check. `Array[JSON]` wraps a single object in an array; for a strict shape, use `type: Array, coerce_with: JSON`. A custom coercion method runs on `nil` but not on a missing param. A block with no `type:` raises `MissingGroupType`, and a `default` that fails its own `values:` raises `IncompatibleOptionValues` when the API is defined.

## `helpers do params :pagination do`

`info`. Define reusable params inside `helpers`, then `use :pagination`. A name `use` can't find raises when the API class is defined on 4.1, and when the API compiles from 4.2, so call `compile!` at boot outside Rails.

## `route_param :id, type: Integer`

`info`. A `route_param` takes precedence over a regular param of the same name. With a requirement and a type both given, the requirement decides what the route matches and the type what the endpoint sees.

## `before`, `after`, and `mount`

`info`. `version`, `format`, `content_type`, and `prefix` apply only to routes declared after them. Before 4.2 they also reach a namespace declared above them, and from 4.2 they don't. `before` and `after` callbacks are inherited whether declared before or after a `mount`.

## `rescue_from :grape_exceptions`

`info`. It's opt-in. Since 4.0 it outranks a catch-all class handler, and a handler for one Grape exception class still wins over it.

## `version 'v1', using: :header, vendor: 'acme'`

`info`. The strategies are `:path`, `:header`, `:accept_version_header`, and `:param`. A request no version matches goes on to the next Rack app. A version param in the request body isn't read.

## `format :json`

`info`. The API serves only that format: another extension answers 404 and `?format=xml` answers 406. A body of an unsupported type answers 415, and so does one with no `Content-Type` unless `default_format` is set.

## `status 202` and `body false`

`info`. Grape answers 201 for POST, 204 for a DELETE with no content, and 200 for the rest. `body false` answers 204 with no body or content type. Set `status` after it for another code.

## `present user, with: UserEntity`

`info`. It needs the grape-entity gem. Since 4.0, `present` no longer picks up a top-level `::Entity` constant on its own.

## `http_basic do |username, password|`

`info`. It covers the namespace and its children, not its parents. OAuth2 isn't built in; the README points to Doorkeeper, warden-oauth2, or rack-oauth2.
