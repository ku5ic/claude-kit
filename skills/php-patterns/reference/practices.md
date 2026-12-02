# Practices

From the PHP manual.

## `session.use_strict_mode`, `session.cookie_httponly`, `session.cookie_secure`

`warning`. The manual calls strict mode mandatory for secure sessions and says almost every application needs `httponly`. A site served only over HTTPS turns on `cookie_secure`. Before 8.6, strict mode and `httponly` are off by default.
