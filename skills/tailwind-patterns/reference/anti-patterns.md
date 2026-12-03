# Anti-patterns

Severity levels: the report-format skill.

Contents: class lists (dynamic names, conflicts, arbitrary values, variants, responsive design), stylesheets (`@apply`, `@reference`, `@theme`, preprocessors, sources), and accessibility.

## ``className={`bg-${color}-600`}``

`failure`. Tailwind scans source files as plain text, so it can't see a class built by concatenation or interpolation and never generates it. Map each value to a complete class name.

```jsx
<div className={`bg-${color}-600`} />; // wrong
const bg = { blue: "bg-blue-600", red: "bg-red-600" };
<div className={bg[color]} />; // right
```

Enforced by: `eslint-plugin-better-tailwindcss` `no-concatenated-classes`, on in `recommended`.

## `class="grid flex"`

`warning`. Two classes that set the same property resolve by stylesheet order, not class order. Never put both on one element; in a component, expose a prop instead of merging outside classes.

Enforced by: `eslint-plugin-better-tailwindcss` `no-conflicting-classes`, on in `recommended`; Tailwind CSS IntelliSense `cssConflict`, a warning by default.

## `text-[#ff0000]` where a theme color exists

`warning`. Kit choice. A theme token over an arbitrary value, which bypasses the design system; arbitrary values stay for one-off values outside the theme. Add the color to `@theme` when it recurs.

Enforced by: `eslint-plugin-tailwindcss` `no-arbitrary-value`, off by default.

## `animate-[wiggle_1s_ease-in-out_infinite]` where a named animation exists

`info`. Define `--animate-wiggle` and its `@keyframes` in `@theme`, and use `animate-wiggle`.

## `dark:bg-black` with a `[data-theme="dark"]` toggle and no `@custom-variant dark`

`warning`. `dark:` follows `prefers-color-scheme` by default, so the toggle doesn't switch it. Override the variant, `@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *));`, and use one strategy.

## `sm:text-center` meant for mobile

`warning`. Breakpoints are mobile-first, so an unprefixed utility styles mobile and `sm:` starts at the `sm` width.

## `--breakpoint-*` values in mixed units

`warning`. Use one unit for every breakpoint, or the generated variants may sort in an unexpected order.

## `peer-checked:` on an element before the `peer`

`warning`. The `peer` marker only works on previous siblings.

## `*:p-2` on the parent with `p-4` on a child to override it

`warning`. Child rules are generated after the regular ones with the same specificity, so the child's own utility doesn't win.

## `hover:` as the only way to reach a control

`warning`. `hover:` applies only on devices whose primary input supports hover. Treat hover as an enhancement.

## `@apply flex items-center gap-2 rounded-lg px-4 py-2` and longer

`warning`. Kit choice. At most three utilities per `@apply`; a longer chain becomes a component, or a class with plain properties. The docs reuse styles with a component in React, Svelte, or Vue.

## `@media (prefers-color-scheme: dark) { .card { @apply bg-black; } }`

`info`. In custom CSS, apply a variant with `@variant dark { background: black; }`.

## `@apply` in a Vue or Svelte `<style>` block or a CSS module without `@reference`

`failure`. Stylesheets bundled apart from the main CSS can't see its theme variables, custom utilities, or custom variants. Add `@reference "../app.css";`, or use the theme variables directly.

## `<style lang="scss">` or a `.scss` file in a v4 project

`failure`. v4 isn't designed for Sass, Less, or Stylus, so they can't be used for stylesheets or component `<style>` blocks.

## A component library built with Tailwind, used from `node_modules`

`warning`. Detection skips `.gitignore`d paths and `node_modules`, so the library's classes aren't generated. Register it with `@source "../node_modules/@acmecorp/ui-lib";`.

## `@theme { --font-sans: var(--font-inter); }` without `inline`

`warning`. A theme variable that references another variable can resolve to an unexpected value. Use `@theme inline`.

## `@theme` inside a selector or a media query

`failure`. Theme variables must be defined at the top level.

## `<ul class="list-none">` for a real list

`warning`. Preflight unstyles lists, and VoiceOver doesn't announce an unstyled list as a list. Add `role="list"`.

## Body copy with no `text-` size

`warning`. Kit choice. Set the base size explicitly rather than inheriting the browser default.
