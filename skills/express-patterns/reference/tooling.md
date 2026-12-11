# Tooling

Express ships no linter. These are the ESLint plugins that report the anti-patterns entries.

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ESLint 10 | `eslint:recommended`, which has neither `no-console` nor `require-await` | `no-console` | `eslint .` |
| typescript-eslint 8 | `recommended-type-checked` turns on `no-floating-promises` and `no-misused-promises`, with type information from `parserOptions.projectService`; `recommended` has neither | None | The same ESLint run |
| eslint-plugin-security 4 | `recommended` turns on all 15 rules as warnings, among them `detect-unsafe-regex`, `detect-non-literal-regexp`, and `detect-non-literal-fs-filename` | None | The same ESLint run, with `pluginSecurity.configs.recommended` |
| eslint-plugin-redos 4 | One rule, `redos/no-vulnerable`, checked with recheck. Needs Node 22 | `redos/no-vulnerable` | The same ESLint run, with `redosPlugin.configs.flat.recommended` |
| eslint-plugin-n 18 | `recommended`, among them `no-deprecated-api` and `no-process-exit`; `no-sync` isn't in it | `n/no-sync` with `allowAtRootLevel: true` | The same ESLint run |
