---
name: sinatra-patterns
description: Sinatra patterns for modular apps, routes, filters, settings, sessions, Rack::Protection, and host authorization. Load before any edit in a Sinatra app, however small, and for Sinatra questions.
---

# Sinatra patterns

Default assumption: Sinatra 4.2, on Rack 3 and Ruby 2.7.8 or later.

- 4.0 dropped Rack 2. A rule applies only when the app's `sinatra` version in `Gemfile.lock` has it.
- Ruby itself is ruby-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                       | Read                                                     |
| ---------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing a route, a filter, a helper, a setting, or an extension              | [reference/app.md](reference/app.md)                     |
| Touching sessions, `Rack::Protection`, `host_authorization`, or static files | [reference/protection.md](reference/protection.md)       |
| Writing, changing, or reviewing Sinatra code                                 | [reference/anti-patterns.md](reference/anti-patterns.md) |
