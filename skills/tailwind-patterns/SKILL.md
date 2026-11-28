---
name: tailwind-patterns
description: Tailwind CSS v4 patterns for @theme config, v3-to-v4 changes, and variants. Load before any edit to a class list, stylesheet, or tailwind.config.*, however small, and for Tailwind questions.
---

# Tailwind patterns

Default assumption: Tailwind v4 with CSS-first config.

- `@tailwindcss/postcss` or `@tailwindcss/vite` in `package.json`, or `@import "tailwindcss"` in CSS: v4.
- A `tailwind.config.js` or `.ts` and no v4 sign: v3, and the v3 lines apply.
- Both: mid-migration. Treat it as v4 and expect leftover v3 patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                         | Read                                                     |
| ------------------------------------------------------------------------------ | -------------------------------------------------------- |
| Setting up v4, writing `@theme`, or reading a theme value in CSS               | [reference/setup.md](reference/setup.md)                 |
| Stacking variants, or using `not-`, `nth-*`, `starting:`, or a container query | [reference/variants.md](reference/variants.md)           |
| Writing, changing, or reviewing a class list or stylesheet                     | [reference/anti-patterns.md](reference/anti-patterns.md) |
