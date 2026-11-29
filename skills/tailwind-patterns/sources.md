# tailwind-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Changelog: https://raw.githubusercontent.com/tailwindlabs/tailwindcss/main/CHANGELOG.md
- v3-to-v4 upgrade guide: https://tailwindcss.com/docs/upgrade-guide
- v4 docs: https://tailwindcss.com/docs
- npm dist-tags: https://registry.npmjs.org/-/package/tailwindcss/dist-tags

### Version notes

Checked: 2026-11-29 against https://raw.githubusercontent.com/tailwindlabs/tailwindcss/main/CHANGELOG.md, https://registry.npmjs.org/-/package/tailwindcss/dist-tags, https://tailwindcss.com/docs/upgrade-guide

- 4.3 (2026-05-08, latest 4.3.5 on 2026-11-06): stacked and compound variants in `@variant`. 4.2 (2026-02-18) deprecated `start-*` and `end-*`; 4.1 added `@source inline()` and ignores `node_modules`.
- 4.0 (2025-01-21): CSS-first config, automatic detection, the renames and default changes in upgrades.md. Safari 16.4, Chrome 111, Firefox 128.
- 3.4 (2023-12-19): `*:` for direct children. 3.4.19 is `v3-lts` on npm. No v5 exists.

### Claims

- 4.3 default, `v3-lts`: https://registry.npmjs.org/-/package/tailwindcss/dist-tags, https://raw.githubusercontent.com/tailwindlabs/tailwindcss/main/CHANGELOG.md
- v4 signs: https://tailwindcss.com/docs/installation/using-vite, https://tailwindcss.com/docs/installation/using-postcss, https://tailwindcss.com/docs/upgrade-guide

## reference/upgrades.md

### Claims

- 4.3, 4.2, 4.1, 3.4 rows: https://raw.githubusercontent.com/tailwindlabs/tailwindcss/main/CHANGELOG.md
- 4.0 rows, the upgrade tool: https://tailwindcss.com/docs/upgrade-guide. `theme()` and `corePlugins`: https://tailwindcss.com/docs/functions-and-directives. Detection: https://tailwindcss.com/docs/detecting-classes-in-source-files. `not-*`, `nth-*`, `starting:`, container queries in core: https://tailwindcss.com/blog/tailwindcss-v4

## reference/anti-patterns.md

### Claims

- Dynamic class names, `node_modules` and `@source`: https://tailwindcss.com/docs/detecting-classes-in-source-files
- Conflicting classes, reuse through components: https://tailwindcss.com/docs/styling-with-utility-classes
- Arbitrary color: kit choice, 909e23e9. One-off values: https://tailwindcss.com/docs/styling-with-utility-classes
- `animate-[...]`: https://tailwindcss.com/docs/animation, https://tailwindcss.com/docs/theme
- `dark:` with a toggle: https://tailwindcss.com/docs/dark-mode
- `sm:` for mobile, breakpoint units: https://tailwindcss.com/docs/responsive-design
- `peer`, `*:` overrides: https://tailwindcss.com/docs/hover-focus-and-other-states
- `hover:` as an enhancement, preprocessors: https://tailwindcss.com/docs/upgrade-guide
- `@apply` length: kit choice, 909e23e9. `@variant` in custom CSS: https://tailwindcss.com/docs/adding-custom-styles
- `@reference`: https://tailwindcss.com/docs/functions-and-directives
- `@theme inline`, top-level `@theme`: https://tailwindcss.com/docs/theme
- Unstyled lists: https://tailwindcss.com/docs/preflight
- Body copy size: kit choice, 9786c284
- Rules: https://raw.githubusercontent.com/schoero/eslint-plugin-better-tailwindcss/main/README.md, https://raw.githubusercontent.com/francoismassart/eslint-plugin-tailwindcss/v4/src/index.ts, https://raw.githubusercontent.com/tailwindlabs/tailwindcss-intellisense/main/packages/vscode-tailwindcss/package.json

## reference/practices.md

### Claims

- Namespaces, `:root`, `initial`: https://tailwindcss.com/docs/theme
- `oklch()`: kit choice, 909e23e9. The OKLCH default palette: https://tailwindcss.com/docs/colors
- `var()`, `theme()`, `--alpha()`: https://tailwindcss.com/docs/theme, https://tailwindcss.com/docs/functions-and-directives, https://tailwindcss.com/docs/upgrade-guide, https://tailwindcss.com/docs/colors
- `@utility`, `@layer components`: https://tailwindcss.com/docs/adding-custom-styles
- `@plugin`: https://tailwindcss.com/docs/functions-and-directives, https://github.com/tailwindlabs/tailwindcss-typography, https://github.com/tailwindlabs/tailwindcss-forms
- Container queries: https://tailwindcss.com/docs/responsive-design
- Motion: https://tailwindcss.com/docs/hover-focus-and-other-states
- `sr-only`: https://tailwindcss.com/docs/display

## reference/tooling.md

### Claims

- IntelliSense defaults: https://raw.githubusercontent.com/tailwindlabs/tailwindcss-intellisense/main/packages/vscode-tailwindcss/package.json
- `eslint-plugin-better-tailwindcss`: https://registry.npmjs.org/eslint-plugin-better-tailwindcss/latest, https://raw.githubusercontent.com/schoero/eslint-plugin-better-tailwindcss/main/README.md
- `eslint-plugin-tailwindcss`: https://registry.npmjs.org/eslint-plugin-tailwindcss/latest, https://raw.githubusercontent.com/francoismassart/eslint-plugin-tailwindcss/v4/src/index.ts, https://raw.githubusercontent.com/francoismassart/eslint-plugin-tailwindcss/v4/README.md
- `prettier-plugin-tailwindcss`: https://registry.npmjs.org/prettier-plugin-tailwindcss/latest, https://github.com/tailwindlabs/prettier-plugin-tailwindcss
- `@tailwindcss/upgrade`: https://registry.npmjs.org/@tailwindcss/upgrade/latest, https://tailwindcss.com/docs/upgrade-guide
