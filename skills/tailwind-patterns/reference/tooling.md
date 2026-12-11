# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| Tailwind CSS IntelliSense | `invalidApply`, `invalidScreen`, `invalidVariant`, `invalidConfigPath`, and `invalidTailwindDirective` as errors; `cssConflict`, `deprecatedAtRule`, `suggestCanonicalClasses`, and others as warnings | None | The editor, with a `.css` file that imports Tailwind on v4 |
| `eslint-plugin-better-tailwindcss` 4.11 | `recommended`, for v3 and v4: `no-concatenated-classes`, `no-unknown-classes`, and, on v4, `no-conflicting-classes`, with stylistic rules such as `no-deprecated-classes` | None | ESLint, with each rule's `entryPoint` set to the v4 CSS file |
| `eslint-plugin-tailwindcss` 4.4 | `recommended`, v4 only: `no-contradicting-classname` as an error, `no-custom-classname` and others as warnings, `no-arbitrary-value` off | `no-arbitrary-value` | ESLint, with `settings.tailwindcss.cssConfigPath` set |
| `prettier-plugin-tailwindcss` 0.8 | Sorts classes, no lint rules. On v4 it reads the theme from `tailwindStylesheet` | None | Prettier |
| `@tailwindcss/upgrade` 4.3 | A codemod, not a linter: dependencies, the JS config into CSS, and v3 class names | None | `npx @tailwindcss/upgrade`, on a new branch |
