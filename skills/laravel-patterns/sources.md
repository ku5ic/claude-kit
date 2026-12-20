# laravel-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Releases and support policy: https://laravel.com/docs/13.x/releases
- Upgrade guides: https://laravel.com/docs/13.x/upgrade, https://laravel.com/docs/12.x/upgrade, https://laravel.com/docs/11.x/upgrade
- Docs source: https://github.com/laravel/docs/tree/13.x
- Framework releases: https://github.com/laravel/framework/releases and https://packagist.org/packages/laravel/framework
- Detection, the framework package: https://raw.githubusercontent.com/laravel/framework/13.x/composer.json

### Version notes

Checked: 2026-12-20 against https://laravel.com/docs/13.x/releases and https://packagist.org/packages/laravel/framework

- 13 (2026-03-17, v13.48.0 on 2026-12-16): PHP 8.3 to 8.6. Bug fixes to Q3 2027, security fixes to 2028-03-17. `PreventRequestForgery`, PHP attributes across models, controllers, and jobs, `Queue::route()`. No 14 is announced; the 14.x docs answer 404.
- 12 (2025-02-24, v12.77.0 on 2026-12-10): PHP 8.2 to 8.5. Bug fixes ended 2026-08-13, security fixes to 2027-02-24.
- 11 (2024-03-12): the slim application structure. Security fixes ended 2026-03-12.

### Claims

- Default 13, support table: https://laravel.com/docs/13.x/releases

## reference/upgrades.md

### Claims

- 13 rows: https://laravel.com/docs/13.x/upgrade
- 12 rows: https://laravel.com/docs/12.x/upgrade
- 11 rows: https://laravel.com/docs/11.x/upgrade and https://laravel.com/docs/11.x/releases
- 13.48: https://github.com/laravel/framework/releases/tag/v13.48.0
- Security fixes: https://github.com/laravel/framework/security/advisories/GHSA-4829-mfp9-g3rr, https://github.com/laravel/framework/pull/62805, https://github.com/laravel/framework/security/advisories/GHSA-mgcq-m6gm-6rf9, https://github.com/laravel/framework/security/advisories/GHSA-hr84-34m6-4g4j
- 13.45 and 12.75 `dimensions` and SVG: https://github.com/laravel/framework/releases/tag/v13.45.0, https://github.com/laravel/framework/pull/62716

## reference/anti-patterns.md

### Claims

- Raw expressions, column names, MySQL typecasting, `orWhere`: https://laravel.com/docs/13.x/queries
- `unique` ignore, upload validation, `extensions`: https://laravel.com/docs/13.x/validation
- `DB::unprepared`: https://laravel.com/docs/13.x/database
- `{!! !!}`, inline templates and `RawTemplate`: https://laravel.com/docs/13.x/blade
- Markdown mail: https://laravel.com/docs/13.x/mail
- Cookie encryption: https://laravel.com/docs/13.x/responses
- Upload names: https://laravel.com/docs/13.x/filesystem
- `APP_DEBUG` and `env()`: https://laravel.com/docs/13.x/configuration and https://laravel.com/docs/13.x/deployment
- Provider `register`: https://laravel.com/docs/13.x/providers
- Lazy loading, eager-load columns: https://laravel.com/docs/13.x/eloquent-relationships
- Mass update and delete events: https://laravel.com/docs/13.x/eloquent
- `Cache::flush`: https://laravel.com/docs/13.x/cache
- `Hash` and `Crypt`: https://laravel.com/docs/13.x/hashing and https://laravel.com/docs/13.x/encryption
- CSRF exclusions: https://laravel.com/docs/13.x/csrf
- Policy `before`: https://laravel.com/docs/13.x/authorization
- Jobs in transactions, `afterCommit`: https://laravel.com/docs/13.x/queues
- Octane state: https://laravel.com/docs/13.x/octane
- `checkOctaneCompatibility`: https://raw.githubusercontent.com/larastan/larastan/3.x/docs/rules.md
- psalm-plugin-laravel taint and Blade: https://github.com/psalm/psalm-plugin-laravel and https://raw.githubusercontent.com/psalm/psalm-plugin-laravel/4.x/docs/blade.md
- `noEnvCallsOutsideOfConfig`: https://raw.githubusercontent.com/larastan/larastan/3.x/extension.neon

## reference/models.md

### Claims

- Mass assignment, `Unguarded`, `addSelect`, `ObservedBy`, class attributes: https://laravel.com/docs/13.x/eloquent
- `$fillable` on 12: https://laravel.com/docs/12.x/eloquent
- `casts()` since 11: https://laravel.com/docs/11.x/releases
- Casts, encrypted casts: https://laravel.com/docs/13.x/eloquent-mutators
- `UsePolicy`: https://laravel.com/docs/13.x/authorization
- `chaperone`: https://laravel.com/docs/13.x/eloquent-relationships

## reference/jobs.md

### Claims

- Model serialization, `withoutRelations`, `base64_encode`, unique jobs, timeouts, `failed`, chains: https://laravel.com/docs/13.x/queues

## reference/practices.md

### Claims

- Application structure: https://raw.githubusercontent.com/laravel/laravel/13.x/bootstrap/app.php
- Route files, `Schedule`: https://laravel.com/docs/13.x/structure and https://laravel.com/docs/13.x/scheduling
- Health route: https://laravel.com/docs/13.x/deployment
- Form requests: https://laravel.com/docs/13.x/validation
- Authorization, policies: https://laravel.com/docs/13.x/authorization
- `preventSilentlyDiscardingAttributes`, chunking, `lazy`, `cursor`: https://laravel.com/docs/13.x/eloquent
- `defer`: https://laravel.com/docs/13.x/helpers
- `Concurrency`: https://laravel.com/docs/13.x/concurrency
- Sanctum SPA: https://laravel.com/docs/13.x/sanctum
- `ShouldDispatchAfterCommit`: https://laravel.com/docs/13.x/events
- `onOneServer`: https://laravel.com/docs/13.x/scheduling
- `APP_PREVIOUS_KEYS`: https://laravel.com/docs/13.x/encryption

## reference/tooling.md

### Claims

- Pint 1.33.0, presets, installed in new apps: https://github.com/laravel/pint/releases, https://laravel.com/docs/13.x/pint, https://raw.githubusercontent.com/laravel/pint/main/resources/presets/laravel.php
- Larastan 3.16.0, rule defaults: https://github.com/larastan/larastan/releases, https://raw.githubusercontent.com/larastan/larastan/3.x/extension.neon, https://raw.githubusercontent.com/larastan/larastan/3.x/docs/rules.md
- psalm-plugin-laravel 4.29.1: https://github.com/psalm/psalm-plugin-laravel/releases and https://raw.githubusercontent.com/psalm/psalm-plugin-laravel/master/README.md
