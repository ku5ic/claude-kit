# Anti-patterns

Severity rubric: `skills/report-format`.

- A hardcoded hex color where a theme token would work, such as `text-[#ff0000]`: `warning`. Use the token, or add one to `@theme`.
- An `@apply` chain longer than three utilities: `warning`. Use a CSS class with raw properties, or compose in the markup.
- `dark:` everywhere when the project already has a `[data-theme="dark"]` toggle: `warning`. Pick one strategy.
- Body copy with no `text-` size: `warning`. Set the base size explicitly.
- A conditional `@apply` inside `@media` or a selector block: `info`. Inline the utilities or extract a component.
- An `animate-[...]` arbitrary value where a named animation exists: `info`. Define `--animate-<name>` in `@theme` and reuse it.
