# Anti-patterns

Severity levels: the report-format skill.

Contents: stories and CSF, `play` functions and `mount`, mocks and actions, accessibility checks, and story ids.

## `storiesOf('Button', module)`

`failure`. Removed in 8.0. Write CSF: a default export meta and named story exports.

Enforced by: `eslint-plugin-storybook` `no-stories-of`, off in `recommended`, on in `csf-strict`; TypeScript `TS2305` on the import.

## `title: 'Components/' + name`, or a computed `id` or tag

`failure`. The meta's `title` and `id`, and every tag, must be static strings Storybook can read without running the file.

## `title: 'Button'` in two story files

`warning`. A `title` should be unique, not reused across files.

## CSF Next and CSF 3 stories in one file

`failure`. CSF Next can be adopted file by file, but the formats can't be mixed in the same file.

## `userEvent.click(button)` or `expect(...)` without `await` in `play`

`failure`. Every `userEvent` call and every `expect` in a `play` function is awaited, so it's logged and debuggable in the Interactions panel.

Enforced by: `eslint-plugin-storybook` `await-interactions`, on in `recommended`; at 10.6.9 it recognizes imports from `@storybook/test`, not `storybook/test`.

## `canvas.getByTestId('submit')` first

`info`. Query the way a user finds the element: by role, then label, placeholder, and text. `data-testid` is a last resort.

## `canvas.getByRole('dialog')` for a dialog rendered outside the story root

`warning`. `canvas` queries only the story root. Query a portal with `screen` from `storybook/test`, which starts from the document.

## `play: async (context) => { await context.mount() }`

`failure`. `mount` works only when destructured from the context, `async ({ mount }) => { await mount() }`, and the framework must transpile to ES2017 or newer.

## `await mount(<Button />)` without the story's args

`warning`. Mounting a component skips the story's render, so forward `args` to it.

## `afterEach` that resets state

`warning`. It runs after the story, so resetting there hides the story's end state. Return a cleanup function from `beforeEach` instead.

## `sb.mock()` in a story file

`failure`. Mocked modules register only in `.storybook/preview.*`. Stories change a registered mock's behavior; they can't register one.

## `sb.mock('@/lib/session.ts')`, an alias or subpath import

`failure`. A local module path for `sb.mock` must not use an alias or subpath import.

## A mock file in TypeScript or CommonJS

`failure`. Mock files are JavaScript with ES modules, and export the same named exports as the original.

## `argTypesRegex: '^on.*'` with a `play` function that checks a callback

`warning`. Inferred args aren't spies in `play`. Assign `fn()` to each callback arg the `play` function checks.

## A callback arg that isn't an `fn()` spy

`info`. Assign `fn()` from `storybook/test`, as in `onClick: fn()`, which Storybook spies on and logs as an action.

## React's `useState` mixed with Storybook's hooks in a story's `render`

`warning`. Don't mix them. Use Storybook's own hooks from `storybook/preview-api` for state and effects in a story.

## A story's `parameters: { myAddon: { items: ['b'] } }` expected to add to the meta's `['a']`

`warning`. Parameters deep-merge objects, but arrays and other values are overwritten.

## `a11y: { test: 'off' }` to silence real violations

`failure`. `'off'` is only for stories that don't need testing, such as one showing an anti-pattern. Use `'todo'` for a known issue not fixed yet, and `'error'` for the rest.

## `a11y: { test: 'todo' }` as the project's CI gate

`warning`. `'todo'` gives no error, warning, or output in CI; only `'error'` fails it. Set `'error'` project-wide in `.storybook/preview.*`, and mark known issues `'todo'` per story.

## A passing a11y panel treated as WCAG conformance

`warning`. axe catches up to 57% of WCAG issues and audits uncompiled code. Check keyboard behavior, focus order, and screen reader output with the static checklist (`wcag-audit`) and by hand.

## A story URL or `<Story id>` built from the story's `name`

`warning`. The id comes from the title and the export name; `name` changes only the display text. Build it from the title and the export key.

## Tags imported from another story file

`warning`. Importing tags across stories isn't supported.
