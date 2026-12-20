# php-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Supported versions: https://www.php.net/supported-versions.php
- Releases: https://www.php.net/releases/ and https://www.php.net/ChangeLog-8.php
- 8.6 announcement: https://www.php.net/releases/8.6/en.php
- Migration guides: https://www.php.net/manual/en/migration86.php, https://www.php.net/manual/en/migration85.php, https://www.php.net/manual/en/migration84.php
- Security chapter: https://www.php.net/manual/en/security.php

### Version notes

Checked: 2026-12-20 against https://www.php.net/supported-versions.php and https://www.php.net/releases/active.php

- 8.6 (8.6.0 on 2026-11-19, 8.6.1 on 2026-12-17): active to 2028-12-31, security to 2030-12-31. Secure session defaults, partial function application, readonly defaults, the mbregex deprecation. 8.5.14, 8.4.29, 8.3.38, and 8.2.37 shipped with 8.6.1 as security releases.
- 8.5 (2025-11-20): active to 2027-12-31, security to 2029-12-31. 8.4 (2024-11-21): active to 2026-12-31, security to 2028-12-31.
- 8.3 security to 2027-12-31, 8.2 to 2026-12-31. 8.1 is out of support.

### Claims

- Default 8.6 and branch status: https://www.php.net/supported-versions.php

## reference/upgrades.md

### Claims

- Deprecations hidden in production: https://raw.githubusercontent.com/php/php-src/master/php.ini-production (`error_reporting = E_ALL & ~E_DEPRECATED`)
- 2026-12-17 security releases: https://www.php.net/ChangeLog-8.php, https://raw.githubusercontent.com/php/php-src/PHP-8.6/NEWS
- Composer 2.11.4: https://github.com/composer/composer/releases/tag/2.11.4
- 8.6 rows: https://www.php.net/manual/en/migration86.deprecated.php, https://www.php.net/manual/en/migration86.incompatible.php, https://www.php.net/manual/en/migration86.other-changes.php, https://www.php.net/manual/en/migration86.new-features.php, https://www.php.net/manual/en/migration86.new-functions.php
- 8.6, PCRE with `u` as the mbregex replacement: https://www.php.net/manual/en/migration86.deprecated.php
- 8.5 rows: https://www.php.net/manual/en/migration85.deprecated.php, https://www.php.net/manual/en/migration85.incompatible.php, https://www.php.net/manual/en/migration85.new-features.php, https://www.php.net/manual/en/migration85.new-functions.php
- 8.4 rows: https://www.php.net/manual/en/migration84.deprecated.php, https://www.php.net/manual/en/migration84.incompatible.php, https://www.php.net/manual/en/migration84.other-changes.php, https://www.php.net/manual/en/migration84.new-features.php, https://www.php.net/manual/en/migration84.new-functions.php
- 8.4, `password_needs_rehash`: https://www.php.net/manual/en/function.password-needs-rehash.php
- 8.2 rows: https://www.php.net/manual/en/migration82.deprecated.php
- 8.2, `mb_convert_encoding` for `utf8_encode`: https://www.php.net/manual/en/function.utf8-encode.php

## reference/anti-patterns.md

### Claims

- `unserialize`, `hash_hmac`: https://www.php.net/manual/en/function.unserialize.php
- `eval`: https://www.php.net/manual/en/function.eval.php
- `extract`: https://www.php.net/manual/en/function.extract.php
- SQL, `addslashes`: https://www.php.net/manual/en/security.database.sql-injection.php
- File paths, `basename`: https://www.php.net/manual/en/security.filesystem.php
- Shell commands: https://www.php.net/manual/en/function.exec.php and https://www.php.net/manual/en/function.escapeshellcmd.php
- Uploads: https://www.php.net/manual/en/features.file-upload.post-method.php and https://www.php.net/manual/en/function.move-uploaded-file.php
- `mail` headers: https://www.php.net/manual/en/function.mail.php
- Password hashes: https://www.php.net/manual/en/faq.passwords.php
- `rand` and `mt_rand`: https://www.php.net/manual/en/function.mt-rand.php and https://www.php.net/manual/en/function.rand.php
- `hash_equals`: https://www.php.net/manual/en/function.hash-equals.php
- `htmlspecialchars`: https://www.php.net/manual/en/function.htmlspecialchars.php
- `display_errors`, `log_errors`: https://www.php.net/manual/en/errorfunc.configuration.php and https://www.php.net/manual/en/security.errors.php
- `session_regenerate_id`: https://www.php.net/manual/en/function.session-regenerate-id.php
- `filter_var`: https://www.php.net/manual/en/function.filter-var.php
- `==`: https://www.php.net/manual/en/language.operators.comparison.php
- `strpos` and other false-or-zero returns: https://www.php.net/manual/en/function.strpos.php, https://www.php.net/manual/en/function.array-search.php, https://www.php.net/manual/en/function.preg-match.php, https://www.php.net/manual/en/function.file-get-contents.php
- `in_array` strict: https://www.php.net/manual/en/function.in-array.php
- Float equality: https://www.php.net/manual/en/language.types.float.php
- `json_decode`, `JSON_THROW_ON_ERROR`: https://www.php.net/manual/en/function.json-decode.php and https://www.php.net/manual/en/json.constants.php
- `open_basedir`, `disable_functions`: https://www.php.net/manual/en/ini.core.php
- Psalm taint issues, on by default since 7.22: https://psalm.dev/docs/security_analysis/ and https://github.com/vimeo/psalm/releases/tag/7.22.0
- `Squiz.PHP.Eval`: https://raw.githubusercontent.com/PHPCSStandards/PHP_CodeSniffer/4.x/src/Standards/Squiz/Sniffs/PHP/EvalSniff.php
- `NewHTMLEntitiesFlagsDefault`: https://raw.githubusercontent.com/PHPCompatibility/PHPCompatibility/develop/PHPCompatibility/Sniffs/ParameterValues/NewHTMLEntitiesFlagsDefaultSniff.php
- phpstan-strict-rules: https://github.com/phpstan/phpstan-strict-rules

## reference/practices.md

### Claims

- `strict_types`: https://www.php.net/manual/en/security.variables.php and https://www.php.net/manual/en/language.types.declarations.php
- `match`: https://www.php.net/manual/en/control-structures.match.php
- `password_hash`: https://www.php.net/manual/en/function.password-hash.php
- Session settings: https://www.php.net/manual/en/session.security.ini.php and https://www.php.net/manual/en/migration86.incompatible.php
- `Generic.PHP.RequireStrictTypes`: https://github.com/PHPCSStandards/PHP_CodeSniffer
- `declare_strict_types`: https://cs.symfony.com/doc/rules/strict/declare_strict_types.html

## reference/tooling.md

### Claims

- PHPStan 2.4.0, levels: https://github.com/phpstan/phpstan/releases and https://phpstan.org/user-guide/rule-levels
- phpstan-deprecation-rules: https://github.com/phpstan/phpstan-deprecation-rules
- Psalm 7.45.2, error levels: https://github.com/vimeo/psalm/releases, https://github.com/vimeo/psalm/releases/tag/7.44.0 and https://psalm.dev/docs/running_psalm/error_levels/; `LooseEqualityComparison`, `errorLevel`: https://github.com/vimeo/psalm/blob/7.44.0/docs/running_psalm/issues/LooseEqualityComparison.md, https://github.com/vimeo/psalm/blob/7.44.0/docs/running_psalm/dealing_with_code_issues.md
- PHP_CodeSniffer 4.0.4, PSR12 default: https://github.com/PHPCSStandards/PHP_CodeSniffer/releases and https://github.com/PHPCSStandards/PHP_CodeSniffer/wiki/Version-4.0-Upgrade-Guide
- PHPCompatibility 10.0.0-alpha3, `testVersion`: https://github.com/PHPCompatibility/PHPCompatibility/releases and https://github.com/PHPCompatibility/PHPCompatibility
- PHP-CS-Fixer 3.95.33, `@PSR12` default, risky rules: https://github.com/PHP-CS-Fixer/PHP-CS-Fixer/releases, https://cs.symfony.com/doc/config.html, https://cs.symfony.com/doc/rules/strict/strict_comparison.html, https://cs.symfony.com/doc/rules/strict/strict_param.html
- Rector 2.9.7, `withPhpSets`, `LevelSetList`: https://github.com/rectorphp/rector/releases/tag/2.9.7 and https://getrector.com/documentation/set-lists
- Composer 2.11.4, `audit`, blocking: https://github.com/composer/composer/releases/tag/2.11.4, https://getcomposer.org/doc/03-cli.md, https://getcomposer.org/doc/06-config.md
