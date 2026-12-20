# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: unsafe input (`unserialize`, `eval`, `extract`, SQL, paths, shell commands, uploads, mail headers), secrets (passwords, tokens, comparisons), output and errors, sessions, comparisons and return values, and INI settings used as a boundary.

## `unserialize($input)`

`failure`. Never pass untrusted input, whatever `allowed_classes` says, since building objects can load and run code. Use `json_decode`; for data you stored yourself, check it with `hash_hmac` first.

Enforced by: `psalm` `TaintedUnserialize`, on by default since Psalm 7.22.

## `eval($code)` with any part from input

`failure`. The manual calls `eval` very dangerous and says not to pass it user-provided data unless validated first.

Enforced by: `psalm` `TaintedEval`, on by default since Psalm 7.22; `phpcs` `Squiz.PHP.Eval`, off by default.

## `extract($_GET)`

`failure`. Don't use `extract` on untrusted data. Where it can't be avoided, pass a non-overwriting flag such as `EXTR_SKIP`.

Enforced by: `psalm` `TaintedExtract`, on by default since Psalm 7.22.

## `"... WHERE id = $id"`

`failure`. Bind every value through a prepared statement; `addslashes` is no substitute. Binding carries data only, so an `ORDER BY` column or direction goes through an allowlist.

```php
$db->query("SELECT * FROM t ORDER BY $col");
$db->prepare('SELECT * FROM t WHERE id = ?')->execute([$id]);
```

Enforced by: `psalm` `TaintedSql`, on by default since Psalm 7.22.

## `fopen($dir . $_GET['file'])`

`failure`. A path from the request can climb out of the directory, and the manual says `basename()` alone still has flaws. Allow only known names.

Enforced by: `psalm` `TaintedFile` and `TaintedInclude`, on by default since Psalm 7.22.

## `exec("convert $input")`

`failure`. Escape each user-supplied argument with `escapeshellarg()`. `escapeshellcmd()` on the whole string still lets the attacker add arguments.

Enforced by: `psalm` `TaintedShell`, on by default since Psalm 7.22.

## `$_FILES['f']['name']` or `['type']` trusted

`failure`. The name, `full_path`, and MIME type come from the client and aren't checked by PHP. Generate the stored name, and move the file with `move_uploaded_file()`, which overwrites an existing destination.

## `mail($to, $subject, $body, "From: $input")`

`failure`. Outside data in `additional_headers` can inject headers. Sanitize it, and sanitize `additional_params`, which `escapeshellcmd` still lets add arguments to the sendmail command.

## `md5($password)`, `sha1`, or `hash('sha256', ...)`

`failure`. These hashes are fast, so their output is trivial to brute force. Use `password_hash` and check with `password_verify`, never by rehashing and comparing, which leaks timing.

## `mt_rand()` or `rand()` for a token or key

`failure`. `mt_rand` must not be used for cryptography, and `rand` is its alias. Use `random_int`, `random_bytes`, or `Random\Randomizer`.

## `$token === $_GET['token']`

`warning`. A plain comparison leaks timing. Use `hash_equals($known, $userInput)`, with the user-supplied string second.

## `htmlspecialchars($s, ENT_COMPAT)`

`warning`. A flag set without `ENT_QUOTES` leaves single quotes unescaped. The default since 8.1 is `ENT_QUOTES | ENT_SUBSTITUTE | ENT_HTML401`.

Enforced by: `phpcs` `PHPCompatibility.ParameterValues.NewHTMLEntitiesFlagsDefault`, when `testVersion` spans 8.0 and 8.1.

## `display_errors = On` in production

`warning`. The manual says never on production systems. Turn on `log_errors` with an `error_log` path instead.

## `session_regenerate_id(true)`

`warning`. Deleting the old session at once races concurrent requests and disables hijack detection. Mark the old session with a destroy timestamp instead.

## `filter_var($input)` with no filter

`warning`. The default `FILTER_DEFAULT` is `FILTER_UNSAFE_RAW`, so nothing is filtered. Name the filter.

## `$a == $b` between values of different types

`warning`. Loose comparison juggles types. Use `===` and `!==`. Since 8.0, `0 == "a"` is false.

Enforced by: `phpstan-strict-rules` `disallowedLooseComparison`, on once the extension is installed; Psalm `LooseEqualityComparison`, only info by default.

## `if (strpos($haystack, $needle) == false)`

`warning`. `strpos`, `array_search`, `preg_match`, and `file_get_contents` can return `0` or `""`, which loosely equal `false`. Test with `=== false`, or use `str_contains`.

## `in_array($needle, $haystack)`

`warning`. Without `strict`, `true` matches any truthy string. Pass `true` as the third argument unless every type is known.

Enforced by: `phpstan-strict-rules` `strictFunctionCalls`, on once the extension is installed.

## `$total == 0.3`

`warning`. Floats aren't compared for equality. Compare their difference against an epsilon.

## `json_decode($json)` unchecked

`warning`. It returns `null` when the input can't be decoded. Pass `JSON_THROW_ON_ERROR` to get a `JsonException`.

## `open_basedir` or `disable_functions` as a security boundary

`warning`. The manual says neither can be relied on: `open_basedir` doesn't cover Unix sockets, and `disable_functions` can be circumvented.
