# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 11.0 | Node 22.12 and TypeScript 5.9 or later; `@storybook/test-runner` is unsupported | Upgrade Node and TypeScript first; `@storybook/addon-vitest` with Vitest 4 |
| 11.0 | Minimums: Vite 6.3, webpack 5.101, React 18, Next.js 15, Angular 21, SvelteKit 3, and Vitest 4 for the Vitest addon. Yarn PnP and Create React App support is removed | Upgrade the framework and bundler first |
| 11.0 | `argTypes` is removed from the story context, so reading `context.argTypes` throws | Read `args`, or pass what the decorator needs as a parameter |
| 11.0 | `parameters.options.storySort` in the preview is no longer read | `storySorts` in `.storybook/main.*` |
| 11.0 | `parameters.viewport.defaultViewport` is removed | `globals.viewport` on a meta or story, `initialGlobals` in the preview |
| 11.0 | `storybook/test` is based on Vitest 5, so a mock called with `new` needs a `function` or `class` implementation | `fn(function () { ... })`, never an arrow function |
| 11.0 | `storybook dev` blocks embedding from any origin but `localhost` and `127.0.0.1`, a LAN address or tunnel included | Embed a built Storybook; don't leave `security.insecureRemoteIframeEmbed` or `security.insecureIframeMessaging` on |
| 11.0 | `@storybook/nextjs`, the webpack framework, is deprecated and goes in 12 | `@storybook/nextjs-vite` |
| 11.0 | `ExternalDocs`, `ExternalDocsContainer`, and `parameters.componentSubtitle` are removed | `parameters.docs.subtitle` |
| 11.0 | The Docs code panel is on by default with `@storybook/addon-docs`, and `storybook dev` no longer opens a browser | `parameters.docs.codePanel: false` to opt out; `--open` |
| 10.6 | `@storybook/csf-plugin` is removed, and `vue-docgen-api` is deprecated | Drop the plugin; `vue-component-meta` for Vue docgen |
| 10.5 | `ExternalDocs` and `ExternalDocsContainer` from `@storybook/addon-docs` are deprecated, for removal in 11 | Stop rendering docs pages outside Storybook through them |
| 10.0 | Storybook is ESM-only: `main.*` and presets must be valid ESM, and `moduleResolution` must support the `types` condition | ESM `main.*`; `bundler`, `node16`, or `nodenext` |
| 10.0 | Node 20.19 or 22.12 and later | Upgrade Node first |
| 10.0 | The undocumented `dev-only`, `docs-only`, and `test-only` tags are removed | Remove a tag with `!`, such as `tags: ['!dev']` |
| 9.0 | `@storybook/test` moves to `storybook/test`, and many `@storybook/*` packages move into `storybook` | `import { fn, expect } from 'storybook/test'` |
| 9.0 | `@storybook/addon-essentials` is removed: actions, controls, interactions, and viewport are in core, and `@storybook/addon-docs` is installed on its own | Drop the essentials addon and add `@storybook/addon-docs` |
| 9.0 | `@storybook/blocks` merges into `@storybook/addon-docs/blocks`, and `@storybook/addon-storysource` is removed | `@storybook/addon-docs/blocks`; `docs.codePanel` for source |
| 9.0 | The test addon is `@storybook/addon-vitest` | Rename `@storybook/experimental-addon-test` |
| 9.0 | The a11y addon's `manual` parameter is removed, and `element` is replaced by `context` | `globals.a11y.manual`; `parameters.a11y.context` |
| 9.0 | `globals` in `preview.*` is removed, after 8.2 renamed it | `initialGlobals` |
| 9.0 | `experimental_afterEach` is stable | `afterEach` |
| 9.0 | `docs.autodocs` in `main.*` is removed, after 8.1 deprecated it | `tags: ['autodocs']` |
| 8.6 | `parameters.a11y.test` replaces the experimental `ally-test` tag | `'error'` for the tag, `'off'` for `'!ally-test'`, and `'todo'` for known issues |
| 8.5 | The a11y addon checks `body`, not `#storybook-root` | Expect violations outside the story root |
| 8.1 | `parameters.componentSubtitle` is deprecated | `parameters.docs.subtitle` |
| 8.0 | `@storybook/testing-library` is deprecated | `@storybook/test`, then `storybook/test` on 9 |
| 8.0 | `*.stories.mdx`, stories defined in MDX, is dropped | `npx storybook@latest migrate mdx-to-csf --glob "src/**/*.stories.mdx"` |
| 8.0 | Implicit actions can't be used during rendering, since `onX` props are no longer spies | `fn()` on each callback arg |
