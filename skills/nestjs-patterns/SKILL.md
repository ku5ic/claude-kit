---
name: nestjs-patterns
description: NestJS patterns for DI scopes, validation pipes, the request lifecycle, serialization, CORS and CSRF, and 12 upgrades. Load before any edit in a NestJS app, however small, and for NestJS questions.
---

# NestJS patterns

Default assumption: NestJS 12, released August 2026, on Node 20.19 or 22.12 and later.

- 12's packages are ESM-only. A CommonJS app loads them through `require(esm)`. 11 is `legacy` on npm.
- A rule tagged with a version applies only when the app's `@nestjs/core` is on it.
- TypeScript itself is typescript-patterns, and Express is express-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                           | Read                                                         |
| -------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| Writing a provider, a module, a pipe, a guard, an interceptor, config, or a test | [reference/building-blocks.md](reference/building-blocks.md) |
| Raising the NestJS version                                                       | [reference/upgrades.md](reference/upgrades.md)               |
| Writing, changing, or reviewing NestJS code or security setup                    | [reference/anti-patterns.md](reference/anti-patterns.md)     |
