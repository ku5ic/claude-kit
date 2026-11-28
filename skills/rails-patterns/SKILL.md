---
name: rails-patterns
description: Rails patterns for params.expect, Active Record queries and callbacks, migrations, Zeitwerk, and security. Load before any edit in a Rails app, however small, and for Rails questions.
---

# Rails patterns

Default assumption: Rails 8.1.

- 8.1 is current stable. 8.0 is the other series on the maintenance page.
- A rule applies only when the app's `rails` version in `Gemfile.lock` has it. Check before suggesting one.
- Ruby itself is ruby-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                   | Read                                                     |
| ------------------------------------------------------------------------ | -------------------------------------------------------- |
| Writing a controller action, strong parameters, a redirect, or a session | [reference/controllers.md](reference/controllers.md)     |
| Writing a query, a model, a callback, an enum, or a migration            | [reference/active-record.md](reference/active-record.md) |
| Upgrading Rails, or adding a class under `app/` or `lib/`                | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Rails code                               | [reference/anti-patterns.md](reference/anti-patterns.md) |
