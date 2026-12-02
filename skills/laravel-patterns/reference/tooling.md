# Tooling

PHPStan, Psalm, and `composer audit` themselves are php-patterns.

| Tool                        | Default rule set                                                                                                                    | Rules to turn on                          | Runs in                                                                   |
| --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- | ------------------------------------------------------------------------- |
| Pint 1.32.3                 | The `laravel` preset, a style set with no correctness rule; installed in new apps                                                   | None                                      | `./vendor/bin/pint`, `--test` to check only                               |
| Larastan 3.15.0             | PHPStan with Laravel's types; `noEnvCallsOutsideOfConfig`, `noModelMake`, `noUnnecessaryCollectionCall`, and `checkModelAppends` on | `checkOctaneCompatibility`                | `./vendor/bin/phpstan analyse`, `phpstan.neon` including `extension.neon` |
| psalm-plugin-laravel 4.24.0 | Psalm taint analysis with Laravel sources and sinks, such as a request value reaching `orderBy`; Blade templates aren't analysed    | `<blade />` in `psalm.xml`, for `{!! !!}` | `./vendor/bin/psalm-laravel analyze`                                      |
