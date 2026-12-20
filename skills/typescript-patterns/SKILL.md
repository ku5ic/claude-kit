---
name: typescript-patterns
description: TypeScript patterns for strictness, any vs unknown, satisfies, unions, generics, and module boundaries. Load before any edit to a .ts, .tsx, or tsconfig file, however small, or for TS questions.
---

# TypeScript patterns

Default assumption: TypeScript 7.0 with `strict` on, per the TypeScript release notes.

A row applies when the `typescript` version in the project's `package.json` and lockfile is at least its version.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Writing, changing, or reviewing TypeScript code, or raising the `typescript` version | [reference/upgrades.md](reference/upgrades.md), [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Configuring or running `tsc`, typescript-eslint, or a cycle checker | [reference/tooling.md](reference/tooling.md) |
| Writing or changing a `tsconfig.json` | [reference/tsconfig.md](reference/tsconfig.md) |
| Writing or changing a `.d.ts` file | [reference/declaration-files.md](reference/declaration-files.md) |
