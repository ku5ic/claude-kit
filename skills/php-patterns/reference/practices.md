# Practices

From the PHP manual.

## `declare(strict_types=1);`

`info`. The manual recommends strict types to stop unintended conversions. It applies per file, to the calls made from that file: a coercive file calling into a strict one is still coerced, and calls from inside internal functions are unaffected.

Enforced by: `phpcs` `Generic.PHP.RequireStrictTypes`, off by default; `php-cs-fixer` `declare_strict_types`, risky and off by default.

## `match ($x) { ... }`

`info`. A `match` arm compares strictly, with `===`, where `switch` compares loosely. Use `match` when the cases are values to compare.

## `password_hash($password, PASSWORD_DEFAULT)`

`info`. Store the result in a column that can grow past 60 bytes, 255 being a good choice. Never pass a salt. Bcrypt truncates the password at 72 bytes.

## `session.use_strict_mode`, `session.cookie_httponly`, `session.cookie_secure`

`warning`. The manual calls strict mode mandatory for secure sessions and says almost every application needs `httponly`. A site served only over HTTPS turns on `cookie_secure`. Before 8.6, strict mode and `httponly` are off by default.
