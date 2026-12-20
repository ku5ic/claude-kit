# storybook-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

storybook.js.org pages were checked against their source, https://github.com/storybookjs/storybook/tree/v10.6.9/docs.

## SKILL.md

### References

- Releases: https://github.com/storybookjs/storybook/releases
- npm dist-tags: https://registry.npmjs.org/-/package/storybook/dist-tags
- Migration notes: https://github.com/storybookjs/storybook/blob/v10.6.9/MIGRATION.md
- Storybook docs: https://storybook.js.org/docs

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/-/package/storybook/dist-tags, https://github.com/storybookjs/storybook/releases, https://github.com/storybookjs/storybook/blob/v10.6.9/MIGRATION.md

- 11.0 (2026-12-01, latest 11.0.7 on 2026-12-16): `latest` on npm. Node 22.12 and TypeScript 5.9 minimum, `@storybook/test-runner` unsupported (the Vitest addon, Vitest 4), `ExternalDocs` and `parameters.componentSubtitle` removed, the Docs code panel on by default. https://github.com/storybookjs/storybook/blob/v11.0.1/MIGRATION.md, https://github.com/storybookjs/storybook/releases/tag/v11.0.0
- 10.6.9 (2026-11-25), with 10.6.11 the latest 10.x. 10.6.0 shipped 2026-09-02 and 10.0.0 on 2025-10-28, ESM-only.
- 9.0 (2025-05-28): packages consolidated into `storybook`, `storybook/test`, essentials in core. Older guidance removed 2026-12-02; see git history.

### Claims

- 11.0 default: https://registry.npmjs.org/-/package/storybook/dist-tags
- CSF Next next to CSF 3: https://storybook.js.org/docs/api/csf/csf-next
- Row gating: kit choice, the pattern skill standard in `skills/meta-skill/reference/pattern-skill-content.md`

## reference/upgrades.md

### Claims

- 11.0 rows: https://github.com/storybookjs/storybook/blob/v11.0.7/MIGRATION.md
- Every other row: https://github.com/storybookjs/storybook/blob/v10.6.9/MIGRATION.md

## reference/anti-patterns.md

### Claims

- `storiesOf`: https://github.com/storybookjs/storybook/blob/v10.6.9/MIGRATION.md
- Static `title`, `id`, and tags, unique titles: https://storybook.js.org/docs/writing-stories, https://storybook.js.org/docs/writing-stories/tags, https://storybook.js.org/docs/api/csf
- Mixed CSF Next: https://storybook.js.org/docs/api/csf/csf-next
- `await`, queries, `mount`, `afterEach`: https://storybook.js.org/docs/writing-tests/interaction-testing
- `canvas` and `screen`: https://storybook.js.org/docs/writing-stories/play-function
- `sb.mock` registration, paths, mock files: https://storybook.js.org/docs/writing-stories/mocking-data-and-modules/mocking-modules
- `argTypesRegex`, `fn()` args: https://storybook.js.org/docs/essentials/actions
- Hooks: https://storybook.js.org/docs/writing-stories/args, https://storybook.js.org/docs/writing-stories/decorators
- Parameter merging: https://storybook.js.org/docs/api/parameters
- `a11y.test` values, CI, the 57%: https://storybook.js.org/docs/writing-tests/accessibility-testing
- Keyboard, focus, and screen reader checks: kit choice, 67bb1290
- Story ids from `name`: https://storybook.js.org/docs/api/csf, https://storybook.js.org/docs/configure/user-interface/sidebar-and-urls
- Imported tags: https://storybook.js.org/docs/writing-tests/integrations/test-runner
- Rules: https://raw.githubusercontent.com/storybookjs/storybook/v11.0.7/code/lib/eslint-plugin/src/configs/flat/recommended.ts, https://raw.githubusercontent.com/storybookjs/storybook/v11.0.7/code/lib/eslint-plugin/src/configs/flat/csf-strict.ts, https://raw.githubusercontent.com/storybookjs/storybook/v11.0.7/code/lib/eslint-plugin/src/rules/await-interactions.ts. `TS2305`: kit probe, 9786c284

## reference/practices.md

### Claims

- Meta and story exports: https://storybook.js.org/docs/api/csf
- UpperCamelCase: https://storybook.js.org/docs/writing-stories
- Named `fn()`: https://storybook.js.org/docs/essentials/actions
- `play` context: https://storybook.js.org/docs/writing-stories/play-function, https://github.com/storybookjs/storybook/blob/v10.6.9/docs/_snippets/storybook-interactions-play-function.md
- `beforeEach` mocks, preview reset: https://github.com/storybookjs/storybook/blob/v10.6.9/docs/_snippets/interaction-test-complex.md, https://storybook.js.org/docs/writing-stories/mocking-data-and-modules/mocking-modules, https://storybook.js.org/docs/writing-tests/interaction-testing (restored mocks too). Vitest addon over the test runner: https://storybook.js.org/docs/writing-tests/integrations/test-runner. `mocked()` in CSF Next: https://github.com/storybookjs/storybook/blob/next/MIGRATION.md
- Spy-only mocks: https://storybook.js.org/docs/writing-stories/mocking-data-and-modules/mocking-modules
- `a11y.test`: https://storybook.js.org/docs/writing-tests/accessibility-testing
- Tags: https://storybook.js.org/docs/writing-stories/tags
- Decorators: https://storybook.js.org/docs/writing-stories/decorators
- Loaders: https://storybook.js.org/docs/writing-stories/loaders
- Ids and URLs: https://storybook.js.org/docs/configure/user-interface/sidebar-and-urls, https://storybook.js.org/docs/sharing/embed
- Searching for an old id: kit choice, 67bb1290

## reference/tooling.md

### Claims

- eslint-plugin-storybook: https://registry.npmjs.org/eslint-plugin-storybook/latest, https://raw.githubusercontent.com/storybookjs/storybook/v10.6.9/code/lib/eslint-plugin/src/configs/flat/recommended.ts
- `TS2305`: kit probe, 9786c284
- The a11y addon: https://storybook.js.org/docs/writing-tests/accessibility-testing
