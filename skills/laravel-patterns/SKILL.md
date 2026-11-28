---
name: laravel-patterns
description: Laravel patterns for mass assignment, raw queries, eager loading, Blade escaping, uploads, queues, and 13 upgrades. Load before any edit in a Laravel app, however small, and for Laravel questions.
---

# Laravel patterns

Default assumption: Laravel 13, released March 2026, on PHP 8.3 to 8.5.

- 13 gets bug fixes to Q3 2027 and security fixes to 2028-03-17. 12 gets security fixes only, to 2027-02-24. 11 and earlier are out of support.
- A rule tagged with a version applies only when the app's `laravel/framework` in `composer.lock` has it.
- PHP itself is php-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                                 | Read                                                     |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing a model, a query, a relationship, or a scope                                   | [reference/eloquent.md](reference/eloquent.md)           |
| Writing a route, a controller, a form request, a policy, a job, or `bootstrap/app.php` | [reference/http.md](reference/http.md)                   |
| Raising the Laravel version                                                            | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Laravel code, Blade, or config                         | [reference/anti-patterns.md](reference/anti-patterns.md) |
