# Upgrades

`php.ini-production` sets `error_reporting = E_ALL & ~E_DEPRECATED`, so a deprecated call stays silent in production until the release that removes it.

| Since | Change | Do instead |
| --- | --- | --- |
| 8.6.1, 8.5.14, 8.4.29, 8.3.38, 8.2.37 | Security releases of 2026-12-17, among them SQL injection past MySQL string escaping under the gb18030 charset (CVE-2026-151070) and a use-after-free in the Apache module (CVE-2026-151113) | One of these or later on its line; prepared statements in place of escaping |
| Composer 2.11.4 | Security fixes, among them project code that ran in an untrusted folder even with `--no-plugins --no-scripts` | 2.11.4 or later |
| 8.6 | `session.use_strict_mode` and `session.cookie_httponly` default to 1, and `session.cookie_samesite` to `Lax` (was unset) | A cross-site POST flow sets `SameSite=None` with `session.cookie_secure=1` |
| 8.6 | A save handler passed to `session_set_save_handler()` without both `create_sid()` and `validateId()` is deprecated; strict mode needs them | Implement both on a custom session handler |
| 8.6 | `return` inside `finally` is deprecated, and so is returning a value from `__construct` or `__destruct` | Move the `return` out of `finally`; a constructor ends with a bare `return;` or none |
| 8.6 | `define()`'s `case_insensitive` argument is deprecated | Drop the third argument |
| 8.6 | `is_double`, `is_long`, `is_integer`, and `doubleval` are deprecated | `is_float`, `is_int`, `floatval` |
| 8.6 | `spl_object_hash()`, `metaphone()`, `strcoll()`, and the `SORT_LOCALE_STRING` flag are deprecated | `spl_object_id()`; intl's `Collator` for locale-aware sorting |
| 8.6 | The mbregex functions (`mb_ereg*`, `mb_split`, `mb_regex_*`) are deprecated and removed in 9.0 | `preg_*` with the `u` modifier |
| 8.6 | `trim`, `rtrim`, and `ltrim` also strip `\f` by default | Pass the character list when `\f` must stay |
| 8.6 | `fclose()`, `file_put_contents()`, and `copy()` return `false` when flushing or closing the stream fails | Check their return value with `=== false` |
| 8.6 | `preg_grep()` returns `false` instead of a partial array on a PCRE execution error | Check for `false` before using the result |
| 8.6 | Readonly properties may declare a default value, which counts as their initialization | The default on the property over assigning a constant in the constructor |
| 8.6 | Partial function application, `f(1, ?)` and `f(1, ...)`, creates a closure for the missing arguments | It over `fn($x) => f(1, $x)` |
| 8.6 | `clamp()` is added | `clamp($v, $min, $max)` over `max($min, min($max, $v))` |
| 8.5 | The casts `(boolean)`, `(integer)`, `(double)`, and `(binary)` are deprecated | `(bool)`, `(int)`, `(float)`, `(string)` |
| 8.5 | The backtick operator is deprecated | `shell_exec()`, with `escapeshellarg()` on each argument |
| 8.5 | A `case` ended with `;` and `null` as an array offset or `array_key_exists()` key are deprecated | `case x:`; an empty string as the key |
| 8.5 | `curl_close()`, `finfo_close()`, `imagedestroy()`, and `xml_parser_free()` are deprecated; the objects are freed automatically | Drop the call, or `unset()` the handle |
| 8.5 | `__sleep` and `__wakeup` are soft-deprecated | `__serialize` and `__unserialize` |
| 8.5 | `$http_response_header` is deprecated | `http_get_last_response_headers()` |
| 8.5 | Driver constants on `PDO` (`PDO::MYSQL_ATTR_*`, `PDO::PGSQL_*`, `PDO::SQLITE_*`) are deprecated | The driver subclass constant, such as `Pdo\Mysql::ATTR_USE_BUFFERED_QUERY` |
| 8.5 | Loosely comparing an uncomparable object (an enum, `CurlHandle`) with a boolean follows `(bool)$object`; `$object == $flag` used to be always false when `$flag` wasn't a literal | Compare enums with `===` against a case |
| 8.5 | Casting a float, or a float-like string, that an int can't represent warns | Check the range before the cast |
| 8.5 | The `disable_classes` INI setting is removed, and opcache is always built in and loaded | Drop `disable_classes` and `zend_extension=opcache`; `opcache.enable` still switches it |
| 8.5 | `array_first` and `array_last` are added | Them over `reset()`, `end()`, or `$a[array_key_first($a)]` |
| 8.5 | `clone($obj, ['prop' => $value])` reassigns readonly properties while cloning | It in a `with*` method of a readonly class |
| 8.4 | Implicitly nullable parameters, `T $a = null`, are deprecated | `?T $a = null` |
| 8.4 | `trigger_error()` with `E_USER_ERROR` is deprecated, the `E_STRICT` level is removed, and its constant deprecated | Throw an exception, or `exit()`; drop `E_STRICT` from masks |
| 8.4 | `lcg_value()`, `0 ** -1`, and a class named `_` are deprecated | `Random\Randomizer::getFloat()`, `fpow()`, another class name |
| 8.4 | Leaving out the `escape` argument of `fputcsv()`, `fgetcsv()`, `str_getcsv()`, and the `SplFileObject` CSV methods is deprecated | Pass `escape` explicitly |
| 8.4 | Changing `session.sid_length` or `session.sid_bits_per_character` is deprecated | Store 32-character hex session ids and leave both settings alone |
| 8.4 | `password_hash()`'s default bcrypt cost rose from 10 to 12 | `password_needs_rehash()` on login moves old hashes to the new cost |
| 8.4 | `round()` no longer pre-rounds, so 0.285, stored as 0.28499999999999998, no longer rounds up to 0.29; an invalid mode throws `ValueError` | Update tests that pinned the old results; pass a `RoundingMode` case |
| 8.4 | The JIT defaults changed to `opcache.jit=disable` and `opcache.jit_buffer_size=64M`, so a buffer size alone no longer turns it on | Set `opcache.jit` to a mode |
| 8.4 | Property hooks and asymmetric visibility (`public private(set)`) are added | A hook or `private(set)` over a private property with a getter and setter that only guard it |
| 8.4 | `#[\Deprecated]` marks functions, methods, and class constants deprecated, emitting `E_USER_DEPRECATED` | The attribute over a `@deprecated` docblock alone |
| 8.4 | `array_find`, `array_find_key`, `array_any`, and `array_all` are added | Them over a `foreach` that returns on the first match |
| 8.2 | Dynamic properties are deprecated unless the class has `#[\AllowDynamicProperties]` | Declare the property, or keep per-object data in a `WeakMap` |
| 8.2 | `"${var}"` and `"${expr}"` interpolation and `utf8_encode`/`utf8_decode` are deprecated | `"{$var}"`; `mb_convert_encoding($s, 'UTF-8', 'ISO-8859-1')` |
