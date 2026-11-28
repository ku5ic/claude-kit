---
name: angular-patterns
description: Angular patterns for signals, control flow, OnPush and zoneless, SSR hydration, sanitization, and 20 to 22 changes. Load before any edit in an Angular app, however small, and for Angular questions.
---

# Angular patterns

Default assumption: Angular 22, released June 2026, on TypeScript 6.0 and Node 22.22, 24.15, or 26.

- 22 is active to June 2027. 21 and 20 get LTS fixes only, 20 until 2026-11-28. A rule tagged with a version applies only when the app's Angular packages are on it.
- TypeScript itself is typescript-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                      | Read                                                     |
| --------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing a signal, an effect, a component input, a template, or a `@defer`   | [reference/components.md](reference/components.md)       |
| Raising the Angular version, or changing change detection or the builder    | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Angular code, or rendering it on the server | [reference/anti-patterns.md](reference/anti-patterns.md) |
