# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| `tsc` 7.0.2 | `strict`, on by default: `alwaysStrict`, `noImplicitAny`, `noImplicitThis`, `strictNullChecks`, `strictBindCallApply`, `strictBuiltinIteratorReturn`, `strictFunctionTypes`, `strictPropertyInitialization`, `useUnknownInCatchVariables` | `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`, `noFallthroughCasesInSwitch`, `verbatimModuleSyntax`, `erasableSyntaxOnly` where Node strips types | `tsc --noEmit`, configured in `tsconfig.json` |
| typescript-eslint 8.74, for TypeScript up to 6.0 | `recommended`: `no-explicit-any`, `ban-ts-comment`, `no-unsafe-function-type`, `no-wrapper-object-types`, `no-empty-object-type`, `no-namespace`, `no-unused-vars`; `recommended-type-checked` adds `no-unsafe-*`, `no-floating-promises`, `no-unsafe-enum-comparison` | `strict-type-checked` for `no-non-null-assertion`, `no-mixed-enums`, `no-unnecessary-type-parameters`; `switch-exhaustiveness-check`, `no-import-type-side-effects`, `no-unsafe-type-assertion` | `eslint .` with `parserOptions.projectService` |
| ESLint 10.16 | `js.configs.recommended`, which holds `no-fallthrough`; typescript-eslint's configs don't add it | None | `eslint .`, with `js.configs.recommended` listed in `eslint.config.js` |
| madge 8.0, dependency-cruiser 18.9 | Nothing until run or configured | madge `--circular`; dependency-cruiser's `no-circular` rule (`"to": { "circular": true }`) | `madge --circular src`; `depcruise src` with `.dependency-cruiser.js` |
