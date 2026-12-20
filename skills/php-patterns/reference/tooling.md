# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| PHPStan 2.4.0 | Level 0 with no config file; a config file must set `level`, 0 to 10 | `phpstan/phpstan-strict-rules` (`disallowedLooseComparison`, `strictFunctionCalls`), `phpstan-deprecation-rules` | `vendor/bin/phpstan analyse`, `phpstan.neon` |
| Psalm 7.45.2 | Error level 2, where `MissingStrictParameter` and `LooseEqualityComparison` (7.44) only show as info; taint analysis runs by default since 7.22 and reports `TaintedSql`, `TaintedShell`, `TaintedFile`, `TaintedUnserialize`, and the rest | None | `vendor/bin/psalm`, `psalm.xml` |
| PHP_CodeSniffer 4.0.4 with PHPCompatibility 10 | PSR12 since 4.0. PHPCompatibility, a 10.0.0 alpha, reports deprecated and removed features, and newer ones too once `testVersion` is set | `Generic.PHP.RequireStrictTypes`, `Squiz.PHP.Eval`; `testVersion` set to the project's range | `vendor/bin/phpcs`, `phpcs.xml` |
| PHP-CS-Fixer 3.95.33 | `@PSR12` with no config file | The risky `strict_comparison`, `strict_param`, and `declare_strict_types` | `vendor/bin/php-cs-fixer check`, `.php-cs-fixer.dist.php` |
| Rector 2.9.7 | The sets `rector.php` names, except `LevelSetList::UP_TO_PHP_*`, deprecated and empty since 2.9.7, so they apply no rule; an empty `withPhpSets()` reads the PHP version from `composer.json` | `withPhpSets()` to rewrite deprecated constructs on an upgrade | `vendor/bin/rector process --dry-run`, `rector.php` |
| Composer 2.11.4 `audit`; 2.11.4 fixes project code running under `--no-plugins --no-scripts` | Checks installed packages against security advisories; `update`, `require`, and `remove` block versions an advisory names by default | None | `composer audit` |
