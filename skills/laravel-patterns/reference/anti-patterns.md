# Anti-patterns

Severity rubric: `skills/report-format`.

## User input in a raw expression, or as a column name

`failure`. The docs say Laravel can't guarantee a raw expression is safe from SQL injection, and never to let user input pick a column, an `order by` column included.

## `{!! !!}` around user-supplied content

`failure`. It skips escaping. `{{ }}` runs `htmlspecialchars`.

## A stored file named from the upload

`failure`. The docs say never to derive the `storeAs` or `putFileAs` name from user input, and call `getClientOriginalName` and `getClientOriginalExtension` unsafe. Use `hashName()` and `extension()`.

## An uploaded file trusted because it passed validation

`warning`. Passing image validation doesn't stop a `.php`-named file from running. Store with `hashName()` and deny PHP execution in storage directories.

## `#[Unguarded]` with request data

`failure`. The docs say to hand-craft every array an unguarded model takes.

## `APP_DEBUG=true` in production

`failure`. The docs say it should always be false there, since it can expose sensitive configuration.

## `env()` outside a config file

`warning`. After `config:cache`, `.env` isn't loaded and `env()` returns only system variables. Call it only in config files.

## A relation loaded in a loop without `with()`

`warning`. One query per row. Eager load, and turn on `preventLazyLoading` outside production.

## A route excluded from CSRF protection

`warning`. An exclusion goes in `preventRequestForgery(except: [...])` in `bootstrap/app.php`.

## `Crypt` for passwords, or `Hash` for data you need back

`warning`. `Hash` is for passwords, checked with `Hash::check`. `Crypt::encryptString` is reversible encryption keyed by `APP_KEY`.
