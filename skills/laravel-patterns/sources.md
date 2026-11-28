# laravel-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Releases and support policy: https://laravel.com/docs/releases
- Upgrade guide: https://laravel.com/docs/upgrade
- Detection, the framework package: https://raw.githubusercontent.com/laravel/framework/13.x/composer.json

### Version notes

Checked: 2026-11-28 against https://laravel.com/docs/releases

- 13 (2026-03-17): PHP 8.3 to 8.5. Bug fixes to Q3 2027, security fixes to 2028-03-17. Model attributes, `PreventRequestForgery`.
- 12 (2025-02-24): PHP 8.2 to 8.5. Security fixes to 2027-02-24.
- 11 (2024-03-12): the slim application structure. Out of support since 2026-03-12.

## reference/eloquent.md

### Claims

- Mass assignment, strictness, chunking, model attributes, `#[Scope]`: https://laravel.com/docs/13.x/eloquent
- Eager loading: https://laravel.com/docs/13.x/eloquent-relationships
- `casts()` since 11: https://laravel.com/docs/11.x/releases
- `#[ObservedBy]`: https://github.com/laravel/framework/releases/tag/v10.44.0

## reference/http.md

### Claims

- Application structure, `once()`: https://laravel.com/docs/11.x/releases
- Health route: https://laravel.com/docs/13.x/deployment
- Form requests: https://laravel.com/docs/13.x/validation
- Authorization: https://laravel.com/docs/13.x/authorization
- Jobs: https://laravel.com/docs/13.x/queues and https://laravel.com/docs/releases
- `defer()`: https://laravel.com/docs/13.x/helpers
- `Concurrency`: https://laravel.com/docs/13.x/concurrency

## reference/upgrades.md

### Claims

- 12 to 13: https://laravel.com/docs/upgrade
- 11 to 12: https://laravel.com/docs/12.x/upgrade

## reference/anti-patterns.md

### Claims

- Raw expressions and column names: https://laravel.com/docs/13.x/queries
- `{!! !!}`: https://laravel.com/docs/13.x/blade
- Upload names: https://laravel.com/docs/13.x/filesystem
- Upload validation: https://laravel.com/docs/13.x/validation
- `#[Unguarded]`: https://laravel.com/docs/13.x/eloquent
- `APP_DEBUG` and `env()`: https://laravel.com/docs/13.x/configuration
- Lazy loading: https://laravel.com/docs/13.x/eloquent-relationships
- CSRF exclusions: https://laravel.com/docs/13.x/csrf
- `Hash` and `Crypt`: https://laravel.com/docs/13.x/hashing and https://laravel.com/docs/13.x/encryption
