# Anti-patterns

Severity rubric: `skills/report-format`.

## `unserialize` on user input

`failure`. The manual says never to pass untrusted input to it, whatever `allowed_classes` says. Use JSON.

## `eval` with user data

`failure`. The manual calls `eval` very dangerous and says not to pass it any user-provided data.

## `extract` on untrusted data

`failure`. The manual says not to. `EXTR_SKIP` is the fallback when it can't be avoided.

## SQL built from request data

`failure`. Bind every value through a prepared statement. Bound parameters carry data only, so an `ORDER BY` column or direction goes through an allowlist.

## A file path from the request

`failure`. Check submitted filenames with `basename()` or an allowlist.

## `md5`, `sha1`, or `sha256` for passwords

`failure`. The manual calls them fast and unsuitable. Use `password_hash` and `password_verify`.

## `rand` or `mt_rand` for tokens or keys

`failure`. The manual says `mt_rand` must not be used for cryptography, and `rand` is an alias of it. Use `random_int` or `random_bytes`.

## `htmlspecialchars` with flags that drop `ENT_QUOTES`

`warning`. Single quotes then pass unescaped. The default since 8.1 is `ENT_QUOTES | ENT_SUBSTITUTE | ENT_HTML401`.

## `display_errors` on in production

`warning`. The manual says never on production systems. Use `log_errors`.

## `==` between values of different types

`warning`. The manual points to `===` and `!==`. Since 8.0, `0 == "a"` is false.
