---
name: grape-patterns
description: Grape endpoints and params. Load before any edit or answer about a Grape API, however small, with ruby-patterns.
---

# Grape patterns

Default assumption: Grape 4.2, on Ruby 3.3.1 or later, ActiveSupport 8.0 or later, and Rack 3.1 or later, per the Grape CHANGELOG. Grape 3.3 and later get fixes, per its security policy.

A row applies when the `grape` version in `Gemfile.lock` is at least the row's version. A Grape API mounted in Rails also follows rails-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Writing, changing, or reviewing Grape code, or raising the Grape version | [reference/upgrades.md](reference/upgrades.md), [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Configuring RuboCop or a scanner for a Grape API | [reference/tooling.md](reference/tooling.md) |
