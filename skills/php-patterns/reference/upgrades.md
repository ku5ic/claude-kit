# Upgrades

## Deprecated

| In  | Deprecated                                                                                                                                                                                                                               |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 8.6 | `return` in `finally`; `__construct` or `__destruct` returning a value; `define()`'s third argument; `is_double`, `is_long`, `is_integer`, `doubleval`; `spl_object_hash`; `metaphone`; the mbregex functions, to be removed in 9.0      |
| 8.5 | The casts `(boolean)`, `(integer)`, `(double)`, `(binary)`; the backtick operator; a semicolon after `case`; `null` as an array offset; `curl_close`. `__sleep` and `__wakeup` are soft-deprecated for `__serialize` and `__unserialize` |
| 8.4 | Implicitly nullable parameters, `T $a = null`, for `?T $a = null`; `trigger_error()` with `E_USER_ERROR`; `lcg_value()`; a class named `_`                                                                                               |
| 8.2 | Dynamic properties, unless the class has `#[\AllowDynamicProperties]`; `"${var}"` interpolation, for `"{$var}"`; `utf8_encode` and `utf8_decode`                                                                                         |

## Removed or changed

- 8.4 removed the `E_STRICT` error level, and deprecated its constant.
- 8.5 removed the `disable_classes` INI setting, always builds in opcache, and warns on lossy float-to-int casts.
- 8.6 changes the session INI defaults (features.md), and `trim` strips `\f`.
