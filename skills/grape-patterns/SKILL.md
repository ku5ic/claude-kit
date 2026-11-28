---
name: grape-patterns
description: Grape patterns for params, validators, declared(params), rescue_from and error!, versioning, mounting, and 4.x changes. Load before any edit in a Grape API, however small, and for Grape questions.
---

# Grape patterns

Default assumption: Grape 4.1, on Ruby 3.3.1 or later and ActiveSupport 7.2 or later.

- 4.2 is in development on master and not released. Its README describes behavior 4.1 doesn't have, so check the app's `grape` version in `Gemfile.lock`.
- Ruby itself is ruby-patterns, and a Grape API mounted in Rails also follows rails-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                       | Read                                                     |
| ------------------------------------------------------------ | -------------------------------------------------------- |
| Declaring params, a validator, a coercion, or a helper       | [reference/params.md](reference/params.md)               |
| Writing `rescue_from`, `error!`, a version, a mount, or auth | [reference/endpoints.md](reference/endpoints.md)         |
| Upgrading Grape                                              | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Grape code                   | [reference/anti-patterns.md](reference/anti-patterns.md) |
