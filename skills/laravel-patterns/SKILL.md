---
name: laravel-patterns
description: Laravel patterns for mass assignment, raw queries, Blade escaping, uploads, queued jobs, and 11 to 13 upgrades. Load before any edit in a Laravel app, however small, and for Laravel questions.
---

# Laravel patterns

Default assumption: Laravel 13 on PHP 8.3 to 8.5, per the Laravel release notes. 13 gets bug fixes to Q3 2027 and security fixes to 2028-03-17, 12 security fixes only to 2027-02-24, and 11 and earlier none.

A row applies when `laravel/framework` in `composer.lock` is at least the row's version.

PHP itself is php-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Writing, changing, or reviewing Laravel code, Blade, or config, or raising the Laravel version | [reference/upgrades.md](reference/upgrades.md), [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Configuring Pint, Larastan, or psalm-plugin-laravel | [reference/tooling.md](reference/tooling.md) |
| Writing or changing a file in `app/Models/` | [reference/models.md](reference/models.md) |
| Writing or changing a file in `app/Jobs/` | [reference/jobs.md](reference/jobs.md) |
