---
name: svelte-patterns
description: Svelte 5 patterns for runes, props, snippets, effects, attachments, and Svelte 4 migration. Load before any edit to a .svelte file or rune module, however small, and for Svelte questions.
---

# Svelte patterns

Default assumption: Svelte 5.59, released November 2026.

- Svelte 5 shipped in October 2024. A rule tagged with a 5.x minor applies only when the app's `svelte` is on it.
- A component that uses a rune, or sets `runes: true`, is in runes mode, and legacy features stop working in it. `export let`, `$:`, `$$props`, or `$$restProps` put a component in legacy mode.
- TypeScript itself is typescript-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                        | Read                                                     |
| ----------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing state, a derived value, an effect, props, a snippet, or an attachment | [reference/runes.md](reference/runes.md)                 |
| Moving a component from Svelte 4 syntax, or touching `svelte/legacy`          | [reference/migration.md](reference/migration.md)         |
| Writing, changing, or reviewing a Svelte component or rune module             | [reference/anti-patterns.md](reference/anti-patterns.md) |
