---
name: sinatra-patterns
description: Sinatra patterns for modular apps, routes, filters, settings, sessions, Rack::Protection, and host authorization. Load before any edit in a Sinatra app, however small, and for Sinatra questions.
---

# Sinatra patterns

Default assumption: Sinatra 4.2, on Rack 3 and Ruby 2.7.8 or later, per the Sinatra CHANGELOG.

A row applies when the `sinatra`, `rack`, or `rack-session` version in `Gemfile.lock` is at least the row's version.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                                                                                 | Read                                                     |
| -------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing Sinatra code, or raising the Sinatra, Rack, or rack-session version                                                            | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Sinatra code                                                                                           | [reference/anti-patterns.md](reference/anti-patterns.md) |
| Writing an app class, a route, a filter, a setting, an error handler, a response, an extension, sessions, or `Rack::Protection` config | [reference/practices.md](reference/practices.md)         |
| Configuring or running a Sinatra linter or formatter                                                                                   | [reference/tooling.md](reference/tooling.md)             |
