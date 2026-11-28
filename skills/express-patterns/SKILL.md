---
name: express-patterns
description: Express patterns for 5.x routes and async errors, middleware order, body parsing, trust proxy, and security. Load before any edit in an Express app, however small, and for Express questions.
---

# Express patterns

Default assumption: Express 5.3, released October 2026, on Node 18 or later.

- 5.x and 4.x are both supported, each in its latest release only. A rule tagged 5 applies only when the app's `express` in `package.json` is 5.x.
- JavaScript itself is javascript-patterns, and TypeScript is typescript-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                          | Read                                                     |
| --------------------------------------------------------------- | -------------------------------------------------------- |
| Writing a route path, a router, middleware, or an error handler | [reference/routing.md](reference/routing.md)             |
| Moving an app from Express 4 to 5                               | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Express code                    | [reference/anti-patterns.md](reference/anti-patterns.md) |
