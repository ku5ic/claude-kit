---
name: php-patterns
description: PHP patterns for strict comparison, enums, property hooks, unsafe input, and 8.4 to 8.6 deprecations. Load before any edit to a .php file or composer.json, however small, and for PHP questions.
---

# PHP patterns

Default assumption: PHP 8.6, released November 2026.

- A feature applies only when the project's PHP version has it. Check `require.php` in `composer.json`. The feature table gives the version each arrived in.
- Supported: 8.6, 8.5, and 8.4 get active support, and 8.3 and 8.2 security fixes only. 8.2 leaves security support at the end of 2026.
- Laravel is laravel-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                 | Read                                                     |
| ---------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing a class, an enum, a type, or a feature from a recent release   | [reference/features.md](reference/features.md)           |
| Raising the PHP version, or calling an API a recent release deprecated | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing PHP code                               | [reference/anti-patterns.md](reference/anti-patterns.md) |
