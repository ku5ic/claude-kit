# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| `eslint-plugin-storybook` 11.0 | `recommended`: `await-interactions`, `context-in-play-function`, `default-exports`, `static-csf-properties` (new in 11, in place of the removed `meta-inline-properties`), `story-exports`, `use-storybook-expect`, `use-storybook-testing-library`, and `no-renderer-packages` as errors, three style rules as warnings, and `no-uninstalled-addons` on `.storybook/main.*` | `no-stories-of` | ESLint, with `.storybook` not ignored; `storybook automigrate` adds it |
| TypeScript 7 | Reports `TS2305` on `import { storiesOf }`, since the renderer packages no longer export it | None | `tsc --noEmit` on `.stories.tsx` files |
| `@storybook/addon-a11y` 11.0 | axe-core's rules, with `region` off | None | The Storybook UI, and the Vitest addon by `parameters.a11y.test` |
