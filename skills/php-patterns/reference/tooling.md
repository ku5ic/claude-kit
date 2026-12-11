# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| PHPStan 2.3.7 | Level 0 with no config file; a config file must set `level`, 0 to 10 | `phpstan/phpstan-strict-rules` (`disallowedLooseComparison`, `strictFunctionCalls`), `phpstan-deprecation-rules` | `vendor/bin/phpstan analyse`, `phpstan.neon` |
| Psalm 7.24.1 | Error level 2; taint analysis runs by default since 7.22 and reports `TaintedSql`, `TaintedShell`, `TaintedFile`, `TaintedUnserialize`, and the rest | None | `vendor/bin/psalm`, `psalm.xml` |
| PHP_CodeSniffer 4.0.4 with PHPCompatibility 10 | PSR12 since 4.0. PHPCompatibility, a 10.0.0 alpha, reports deprecated and removed features, and newer ones too once `testVersion` is set | `Generic.PHP.RequireStrictTypes`, `Squiz.PHP.Eval`; `testVersion` set to the project's range | `vendor/bin/phpcs`, `phpcs.xml` |
| PHP-CS-Fixer 3.95.32 | `@PSR12` with no config file | The risky `strict_comparison`, `strict_param`, and `declare_strict_types` | `vendor/bin/php-cs-fixer check`, `.php-cs-fixer.dist.php` |
| Rector 2.9.2 | The sets `rector.php` names; an empty `withPhpSets()` reads the PHP version from `composer.json` | `withPhpSets()` to rewrite deprecated constructs on an upgrade | `vendor/bin/rector process --dry-run`, `rector.php` |
| Composer 2.11.3 `audit` | Checks installed packages against security advisories; `update`, `require`, and `remove` block versions an advisory names by default | None | `composer audit` |
