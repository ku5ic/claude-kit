# v4 setup

## v4 setup

- The main CSS file: one `@import "tailwindcss"`, never the v3 `@tailwind base; @tailwind components; @tailwind utilities;` triple.
- Config: `@theme` blocks in CSS. Never create a `tailwind.config.js` in a v4 project; one is dead code unless a CSS file loads it with `@config`.
- Theme keys: `--<namespace>-<name>`, with namespaces such as `color`, `font`, `text`, `spacing`, `breakpoint`, `radius`, `shadow`, `animate`. Each key generates its utility (`--color-brand` gives `text-brand`, `--breakpoint-3xl` gives `3xl:`).
- Extending the default theme: any `--<namespace>-<name>` token in `@theme` extends it, so drop v3's `theme.extend`.
- Content paths: v4 detects them, so drop v3's `content: [...]`.
- New colors: `oklch()`, as in `--color-brand: oklch(0.7 0.15 250)`.
- Custom utility classes: `@utility`, not v3's `@layer utilities { ... }`.
- Plugins: container queries are built in; typography and forms are still separate `@tailwindcss/*` plugins. Check before installing one.

## Theme values in CSS

- Reading a theme value: `var(--color-brand)`. There's no read function in v4.
- An alpha-modified color: `--alpha(var(--color-brand) / 50%)`. v3's `theme()` helper survives in v4 only for compatibility.
