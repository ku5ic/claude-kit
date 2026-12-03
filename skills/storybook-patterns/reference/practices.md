# Practices

Contents: CSF and args, `play` functions, mocks, the test runner, accessibility parameters, tags and decorators, and story ids and URLs.

## `export default { component: Button }` with named story exports

`info`. The default export, the meta, names the `component` and holds shared `args`, `argTypes`, `decorators`, `parameters`, and `tags`. Each named export is a story object that overrides `args` or adds `render`, `play`, or `beforeEach`. CSF Next writes the same as `preview.meta({...})` and `meta.story({...})`; match the form the project uses.

Enforced by: `eslint-plugin-storybook` `default-exports` and `story-exports`, on in `recommended`.

## `export const PrimaryButton = { ... }`

`info`. Story exports are UpperCamelCase, starting with a capital letter.

Enforced by: `eslint-plugin-storybook` `prefer-pascal-case`, a warning in `recommended`.

## `const onSubmit = fn().mockName('onSubmit')` outside `args`

`info`. A `fn()` defined outside `args` needs a name to log to the actions panel.

## `play: async ({ canvas, userEvent, args, step }) => { ... }`

`info`. The `play` function gets `canvas`, scoped Testing Library queries such as `canvas.getByRole`, plus `userEvent`, `args`, and `step` from its context. Import `expect`, `fn`, `waitFor`, and `screen` from `storybook/test`.

## `beforeEach: async ({ args }) => { args.getUsers.mockResolvedValue(users) }`

`info`. Configure a mock's behavior in the story's `beforeEach`, before the story renders. In CSF Next, wrap the arg in `mocked()` for the mock API. Reset component and module state in `.storybook/preview.*`'s `beforeEach` so it applies to every story. A cleanup needn't restore `fn()` mocks, which Storybook restores before rendering each story.

## `@storybook/addon-vitest` on a Vite-powered framework

`info`. The docs recommend the Vitest addon over `@storybook/test-runner` on a Vite-powered framework.

## `sb.mock(import('../lib/session.ts'), { spy: true })`

`info`. Register a mocked module as spy-only in most cases. It keeps the original module working while stories change its behavior and assert on it.

## `parameters: { a11y: { test: 'error' } }` in `.storybook/preview.*`

`info`. `parameters.a11y.test` decides what violations do under the Vitest addon or the test-runner: `'off'` skips the checks, `'todo'` shows them as warnings in the UI, and `'error'` fails the test in the UI and in CI. Set it project-wide, then override per meta or story.

## `tags: ['!autodocs']`

`info`. Remove a tag with a `!` prefix, at the project, meta, or story level. A component gets a docs page only when at least one of its stories is tagged `autodocs`.

## `decorators: [withTheme]` in `preview.*`, the meta, and a story

`info`. Global decorators run first, then component decorators, then story decorators, each in the order defined.

## `loaders: [async () => ({ user: await fetchUser() })]`

`info`. Args are the recommended way to manage story data; use a loader only when args can't hold it.

## `?path=/story/foo-bar--baz` for title `Foo/Bar`, export `Baz`

`info`. A story id is the title and the export name, kebab-cased and joined by `--`: title `Foo/Bar` with export `Baz` gives `foo-bar--baz`. An omitted `title` is inferred from the file's location, and an `id` in the meta replaces the title part. The Storybook UI URL is `?path=/story/<story-id>`, and one rendered story is `iframe.html?id=<story-id>&viewMode=story`.

## `export default { id: 'button', ... }` before a rename

`info`. Kit choice. Renaming an export, a title, or the directory an inferred title comes from changes the id, so search for the old id before the rename. A manual `id` in the meta keeps permalinks working through it.
