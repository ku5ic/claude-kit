# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ESLint 10.16 | `js.configs.recommended` from `@eslint/js` 10.0.1, 64 rules, among them `no-undef`, `no-empty`, `no-with`, `no-octal`, `use-isnan`, `no-prototype-builtins`, `preserve-caught-error` | `eqeqeq`, `no-var`, `prefer-const`, `no-eval`, `no-new-func`, `no-implied-eval`, `no-throw-literal`, `prefer-object-has-own`, `no-console` | `eslint .`, configured in `eslint.config.js` |
| eslint-plugin-promise 7.3 | `flat/recommended`: `catch-or-return`, `always-return`, `no-return-wrap`, `param-names` as errors | None for the Traps here; `catch-or-return` keys on `.then()` chains | Added to `eslint.config.js` |
| eslint-plugin-n 18.6 | `recommended-module` and `recommended-script`: `no-deprecated-api`, `no-process-exit`, `no-unsupported-features/*`, `no-missing-import`, and others | `no-top-level-await` in a package others `require()` | Added to `eslint.config.js`; reads `engines.node` |
| typescript-eslint 8.74 | `recommended-type-checked`: `no-floating-promises`, `no-misused-promises`, `only-throw-error`, `no-implied-eval`, `prefer-promise-reject-errors` | None; the type-checked config is the one to use | `eslint .` with `parserOptions.projectService` |
| Prettier 3.10 | Formatting only, no correctness rules | None | `prettier --check .` |
