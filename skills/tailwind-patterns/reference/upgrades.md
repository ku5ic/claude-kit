# Upgrades

`npx @tailwindcss/upgrade` applies most 4.0 rows. It needs Node 20, and the upgrade guide says to run it on a new branch and review the diff.

| Since | Change | Do instead |
| --- | --- | --- |
| 4.3 | `@variant` takes stacked variants, `@variant hover:focus { }`, and compound ones, `@variant hover, focus { }` | One `@variant` block in place of nested ones |
| 4.2 | `start-*` and `end-*` are deprecated | `inset-s-*` and `inset-e-*` |
| 4.1 | `bg-{left,right}-{top,bottom}` and `object-{left,right}-{top,bottom}` are deprecated | `bg-{top,bottom}-{left,right}`, `object-{top,bottom}-{left,right}` |
| 4.1 | Class detection ignores `node_modules` | `@source` a library built with Tailwind |
| 4.1 | `@source inline()` generates listed classes, and `@source not inline()` blocks them | It in place of v3's `safelist` |
| 4.0 | Safari 16.4, Chrome 111, and Firefox 128 or later; older browsers aren't supported | Stay on 3.4 for older targets |
| 4.0 | The `@tailwind base; @tailwind components; @tailwind utilities;` directives are removed | One `@import "tailwindcss"` |
| 4.0 | The PostCSS plugin and CLI move to `@tailwindcss/postcss` and `@tailwindcss/cli`, and `postcss-import` and `autoprefixer` aren't needed | The new packages, or `@tailwindcss/vite` |
| 4.0 | A JavaScript config is no longer detected | `@theme` in CSS, or `@config "../../tailwind.config.js"` while migrating |
| 4.0 | `corePlugins`, `safelist`, and `separator` config options aren't supported | `@source inline()` (4.1) for a safelist |
| 4.0 | Content paths are detected, so `content: [...]` goes | `@source` for a path detection misses |
| 4.0 | `@layer utilities { }` no longer makes utilities that take variants | `@utility` |
| 4.0 | `theme()` is deprecated | `var(--color-brand)`; `theme(--breakpoint-xl)` only in a media query |
| 4.0 | Sass, Less, and Stylus aren't supported, in stylesheets or component `<style>` blocks | Plain CSS; Tailwind handles imports, nesting, and prefixes |
| 4.0 | Stacked variants apply left to right, the reverse of v3 | `*:first:pt-0` for v3's `first:*:pt-0` |
| 4.0 | The `!` important modifier goes at the end. The leading form is deprecated | `flex!`, `hover:bg-red-600/50!` |
| 4.0 | A prefix looks like a variant and always comes first | `tw:hover:bg-red-600` |
| 4.0 | A CSS variable in an arbitrary value uses parentheses | `bg-(--brand-color)` for `bg-[--brand-color]` |
| 4.0 | Commas in `grid-cols-*`, `grid-rows-*`, and `object-*` arbitrary values no longer become spaces | Underscores, `grid-cols-[max-content_auto]` |
| 4.0 | `bg-opacity-*`, `text-opacity-*`, and the other `*-opacity-*` utilities are removed | Opacity modifiers, `bg-black/50` |
| 4.0 | `shadow-sm`, `drop-shadow-sm`, `blur-sm`, `backdrop-blur-sm`, and `rounded-sm` are renamed `-xs`, and the bare names become `-sm` | `shadow-xs` for v3's `shadow-sm`, `shadow-sm` for v3's `shadow` |
| 4.0 | `outline-none` is renamed `outline-hidden`, and `outline-none` now sets `outline-style: none`, hiding the forced-colors outline | `outline-hidden` |
| 4.0 | `ring` is 1px, not 3px, and the default ring color is `currentColor`, not `blue-500` | `ring-3 ring-blue-500` for v3's `ring` |
| 4.0 | Borders and dividers default to `currentColor`, not `gray-200` | Name a color on every `border` and `divide-*` |
| 4.0 | `flex-shrink-*`, `flex-grow-*`, `overflow-ellipsis`, and `decoration-slice` are renamed | `shrink-*`, `grow-*`, `text-ellipsis`, `box-decoration-slice` |
| 4.0 | Placeholder text is the current text color at 50% opacity, not `gray-400` | Set a placeholder color where the old one matters |
| 4.0 | Buttons use `cursor: default` | A `@layer base` rule setting `cursor: pointer` on buttons to keep v3's |
| 4.0 | `space-*` and `divide-*` select `:not(:last-child)` siblings | `gap-*` in a flex or grid layout |
| 4.0 | `hover:` applies only when the primary input supports hover | `@custom-variant hover (&:hover);` for the old behavior |
| 4.0 | `transform-none` no longer resets `rotate-*`, `scale-*`, or `translate-*` | Reset each property, `focus:scale-none` |
| 4.0 | A gradient variant keeps the other stops | `via-none` to unset a stop |
| 4.0 | `container`'s `center` and `padding` options are gone | `@utility container { margin-inline: auto; }` |
| 4.0 | Container queries are in core | Drop `@tailwindcss/container-queries` |
| 4.0 | Adds `not-*`, `nth-*`, and `starting:` | `not-hover:opacity-50`, `nth-3:`, `starting:opacity-0` |
| 3.4 | Adds `*:` for direct children | `*:p-2` on the parent of children you don't control |
