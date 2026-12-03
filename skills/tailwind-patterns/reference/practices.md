# Practices

Contents: theme tokens, reading them in CSS, custom utilities and variants, plugins, container queries, and accessibility variants.

## `@theme { --color-brand: oklch(0.72 0.11 221.19); }`

`info`. A token in a theme namespace, such as `--color-*`, `--font-*`, `--text-*`, `--spacing-*`, `--breakpoint-*`, `--radius-*`, `--shadow-*`, or `--animate-*`, makes its utilities and variants: `--color-brand` gives `text-brand`, `--breakpoint-3xl` gives `3xl:`. Use `:root` for a variable that shouldn't make a utility.

## `--color-brand` added to the default theme

`info`. Any token in `@theme` extends the default theme, so v3's `theme.extend` goes. To replace a whole namespace, set it to `initial` first, `--color-*: initial;`.

## `oklch()` for a new color

`info`. Kit choice. `oklch()` over hex or `rgb()` for a new color, matching the default palette, which is in OKLCH.

## `var(--color-brand)` to read a theme value

`info`. Read a theme value in CSS through its variable. `theme()` is deprecated, and stays only in a media query, `@media (width >= theme(--breakpoint-xl))`. Use `--alpha(var(--color-brand) / 50%)` for a color at an opacity.

## `@utility content-auto { content-visibility: auto; }`

`info`. Add a custom utility with `@utility`, which puts it in the `utilities` layer with the built-in ones. Use `@layer components` for a class that utilities should still override.

## `@plugin "@tailwindcss/typography";`

`info`. Typography and forms are still separate `@tailwindcss/*` packages, loaded with `@plugin`. Container queries need no plugin.

## `@container` on the parent, `@sm:flex` on a child

`info`. Container queries are mobile-first like breakpoints; `@max-md:` caps them, and `@container/{name}` names one.

## `motion-safe:animate-spin`

`info`. Run animations and transitions under `motion-safe:`, or undo them under `motion-reduce:`, for users who asked for reduced motion.

## `sr-only` for visually hidden text

`info`. `sr-only` hides an element visually and keeps it for screen readers; `hidden` removes it for everyone.
