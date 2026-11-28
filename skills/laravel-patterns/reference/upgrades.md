# Upgrades

## 12 to 13

- PHP 8.3 or later, and `laravel/framework ^13.0`, `phpunit ^12`, `pest ^4`, `tinker ^3.0`.
- The CSRF middleware is `PreventRequestForgery`, with `Sec-Fetch-Site` origin checks. `VerifyCsrfToken` stays as a deprecated alias.
- The cache config gains `serializable_classes`, false by default.
- `upsert` on MySQL or MariaDB throws when `uniqueBy` is empty.
- Cache and session prefixes are hyphenated. Moving session `serialization` from `php` to `json` ends active sessions.
- `withoutGlobalScope` inside a nested `where` closure removes the scope from the whole query.
- Creating a model instance while a model boots throws.
- The `JobAttempted` event exposes `$exception`, not `$exceptionOccurred`, and `QueueBusy::$connection` is `$connectionName`.

## 11 to 12

- `HasUuids` makes UUIDv7. `HasVersion4Uuids` keeps the old behavior, and `HasVersion7Uuids` is removed.
- Carbon 3 is required.
- The `image` rule rejects SVG unless written `image:allow_svg`.
- The `local` disk's root is `storage/app/private`.
- `Concurrency::run` with an associative array returns results by key.
- The container respects constructor and property defaults, so a `?Carbon $date = null` stays null.
- With duplicate route names, the first route registered wins.
