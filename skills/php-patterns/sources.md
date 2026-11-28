# php-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Supported versions: https://www.php.net/supported-versions.php
- 8.6 announcement: https://www.php.net/releases/8.6/en.php

### Version notes

Checked: 2026-11-28 against https://www.php.net/supported-versions.php

- 8.6 (2026-11-19): active to 2028-12-31, security to 2030-12-31. The releases archive listed 8.5.12 as its newest entry, with no 8.6.x yet.
- 8.5 (2025-11-20): active to 2027-12-31, security to 2029-12-31.
- 8.4 (2024-11-21): active to 2026-12-31, security to 2028-12-31.
- 8.6's `clamp()`, `\Time\Duration`, and URI builder classes appear on the announcement but not in the migration guide's core list. Not yet guidance here.

## reference/features.md

### Claims

- 8.6: https://www.php.net/manual/en/migration86.new-features.php
- 8.5: https://www.php.net/manual/en/migration85.new-features.php and https://www.php.net/manual/en/migration85.new-functions.php
- 8.4: https://www.php.net/manual/en/migration84.new-features.php and https://www.php.net/manual/en/migration84.new-functions.php
- 8.3: https://www.php.net/manual/en/migration83.new-features.php and https://www.php.net/manual/en/migration83.new-functions.php
- 8.2: https://www.php.net/manual/en/migration82.new-features.php
- 8.1: https://www.php.net/manual/en/migration81.new-features.php
- 8.0 and `match`: https://www.php.net/manual/en/migration80.new-features.php
- 8.6 session defaults: https://www.php.net/manual/en/migration86.incompatible.php

## reference/upgrades.md

### Claims

- 8.6: https://www.php.net/manual/en/migration86.deprecated.php and https://www.php.net/manual/en/migration86.incompatible.php
- 8.5: https://www.php.net/manual/en/migration85.deprecated.php and https://www.php.net/manual/en/migration85.incompatible.php
- 8.4: https://www.php.net/manual/en/migration84.deprecated.php and https://www.php.net/manual/en/migration84.incompatible.php
- 8.2: https://www.php.net/manual/en/migration82.deprecated.php

## reference/anti-patterns.md

### Claims

- `unserialize`: https://www.php.net/manual/en/function.unserialize.php
- `eval`: https://www.php.net/manual/en/function.eval.php
- `extract`: https://www.php.net/manual/en/function.extract.php
- SQL: https://www.php.net/manual/en/security.database.sql-injection.php
- File paths: https://www.php.net/manual/en/security.filesystem.php
- Passwords: https://www.php.net/manual/en/faq.passwords.php
- `rand` and `mt_rand`: https://www.php.net/manual/en/function.mt-rand.php
- `htmlspecialchars`: https://www.php.net/manual/en/function.htmlspecialchars.php
- `display_errors`: https://www.php.net/manual/en/errorfunc.configuration.php
- `==`: https://www.php.net/manual/en/language.operators.comparison.php
