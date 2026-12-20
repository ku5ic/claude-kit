# javascript-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- MDN JavaScript reference: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference
- Node.js API docs: https://nodejs.org/api/
- Node.js release schedule: https://raw.githubusercontent.com/nodejs/Release/main/schedule.json
- Node.js previous releases: https://nodejs.org/en/about/previous-releases
- ECMA-262 releases: https://github.com/tc39/ecma262/releases
- TC39 finished proposals: https://github.com/tc39/proposals/blob/main/finished-proposals.md

### Version notes

Checked: 2026-12-20 against https://raw.githubusercontent.com/nodejs/Release/main/schedule.json, https://github.com/tc39/ecma262/releases, https://github.com/tc39/proposals/blob/main/finished-proposals.md, and the release announcements at https://nodejs.org/en/blog/release/v26.0.0, https://nodejs.org/en/blog/release/v25.0.0, https://nodejs.org/en/blog/release/v24.0.0

- Node 26 "Lithium" (2026-05-05; Active LTS since 2026-10-28, latest 26.15.1 on 2026-12-17). Supported: 26 Active LTS, 24 "Krypton" and 22 "Jod" Maintenance LTS; 25 and 23 are EOL, and 27 is in alpha. `Temporal` on, `--experimental-transform-types` removed, `module.register()` deprecated.
- ES2026 (Ecma approval 2026-06-30): `Error.isError`, `Array.fromAsync`, `Math.sumPrecise`, `Uint8Array` base64 and hex, `Iterator.concat`, `JSON.parse` source text, `Map` upsert. Explicit resource management and Temporal are finished proposals, for ES2027.
- Node 25 (2025-10-15) and 24 (2025-05-06): `require(esm)` stable in 25.4, type stripping stable in 25.2; `SlowBuffer`, `fs.F_OK`, and `rmdir` `recursive` removed; `url.parse()` deprecated; explicit resource management on in 24.

### Claims

- Node 26 Active LTS, 24 and 22 Maintenance LTS, 27 alpha: https://raw.githubusercontent.com/nodejs/Release/main/schedule.json. 26.15.1: https://nodejs.org/en/blog/release/v26.15.1
- ES2026 published, ES2027 draft: https://github.com/tc39/ecma262/releases, https://tc39.es/ecma262/
- Version from `engines`, `.nvmrc`, or `.tool-versions`: kit choice, 909e23e9

## reference/upgrades.md

### Claims

- CVE-2026-143945: https://nodejs.org/en/blog/vulnerability/december-2026-json-parse-vulnerability. The 2026-12-09 release: https://nodejs.org/en/blog/vulnerability/december-2026-security-releases
- Node 26 rows (`--experimental-transform-types`, `Temporal`, `writeHeader`, `_stream_*`, `module.register()`): https://nodejs.org/en/blog/release/v26.0.0, https://nodejs.org/api/deprecations.html
- ES2026 rows (`Error.isError`, `Array.fromAsync`, upsert): https://github.com/tc39/proposals/blob/main/finished-proposals.md. `instanceof Error` and realms: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error/isError. `Array.from` and async iterables: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/from
- `require(esm)` history and `ERR_REQUIRE_ASYNC_MODULE`: https://nodejs.org/api/modules.html, https://nodejs.org/en/blog/release/v22.12.0, https://nodejs.org/en/blog/release/v20.19.0
- Type stripping history and its limits: https://nodejs.org/api/typescript.html. `erasableSyntaxOnly` (TypeScript 5.8): https://devblogs.microsoft.com/typescript/announcing-typescript-5-8/
- Node 25 rows (`fs.F_OK`, `SlowBuffer`, `rmdir`, Corepack): https://nodejs.org/en/blog/release/v25.0.0, https://nodejs.org/api/deprecations.html
- ES2025 rows (import attributes, `RegExp.escape`): https://github.com/tc39/proposals/blob/main/finished-proposals.md. Import assertions dropped in Node 22: https://nodejs.org/en/blog/release/v22.0.0
- Node 24 rows (`url.parse()`, explicit resource management, `--permission`): https://nodejs.org/en/blog/release/v24.0.0, https://nodejs.org/api/deprecations.html. Dispose symbols out of experimental: https://nodejs.org/en/blog/release/v24.2.0
- `args` with `shell: true` deprecated: https://nodejs.org/api/child_process.html
- `util.is*` removed, `util.isArray` replacement: https://nodejs.org/en/blog/release/v23.0.0, https://nodejs.org/api/deprecations.html (DEP0044)
- Syntax detection on in 22.7: https://nodejs.org/api/cli.html, https://nodejs.org/en/blog/release/v22.0.0
- `createCipher` removed, `createCipheriv`: https://nodejs.org/en/blog/release/v22.0.0, https://nodejs.org/api/deprecations.html

## reference/anti-patterns.md

### Claims

- Unhandled rejections raise an uncaught exception by default: https://nodejs.org/api/cli.html, https://nodejs.org/api/process.html#event-unhandledrejection. `no-floating-promises`: https://typescript-eslint.io/rules/no-floating-promises/. `catch-or-return`: https://raw.githubusercontent.com/eslint-community/eslint-plugin-promise/main/docs/rules/catch-or-return.md
- `forEach` doesn't wait for promises: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/forEach
- Sequential awaits and unhandled rejections: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/async_function
- `async` event handlers, `'error'` with no listener: https://nodejs.org/api/events.html
- `pipe()` doesn't close the destination on error: https://nodejs.org/api/stream.html
- Throw an `Error`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/throw. `no-throw-literal`: https://eslint.org/docs/latest/rules/no-throw-literal. `only-throw-error`: https://typescript-eslint.io/rules/only-throw-error/
- The caught value and `cause` may not be an `Error`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error/cause
- Node error messages may change, match `error.code`: https://nodejs.org/api/errors.html
- `no-empty`: https://eslint.org/docs/latest/rules/no-empty
- `uncaughtException`: https://nodejs.org/api/process.html#warning-using-uncaughtexception-correctly
- `process.exit()` and stdout: https://nodejs.org/api/process.html#processexitcode, https://nodejs.org/api/process.html#a-note-on-process-io. `n/no-process-exit`: https://raw.githubusercontent.com/eslint-community/eslint-plugin-n/master/docs/rules/no-process-exit.md
- `eval` and `Function`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/eval, https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Function/Function. The rules: https://eslint.org/docs/latest/rules/no-eval, https://eslint.org/docs/latest/rules/no-new-func, https://eslint.org/docs/latest/rules/no-implied-eval, https://typescript-eslint.io/rules/no-implied-eval/
- `exec` and the shell: https://nodejs.org/api/child_process.html
- Prototype pollution through merges, spread, null-prototype objects: https://developer.mozilla.org/en-US/docs/Web/Security/Attacks/Prototype_pollution, https://nodejs.org/en/learn/getting-started/security-best-practices
- ReDoS and large `JSON` calls: https://nodejs.org/en/learn/asynchronous-work/dont-block-the-event-loop
- `Math.random()`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Math/random
- `Buffer()` constructor: https://nodejs.org/api/deprecations.html (DEP0005). `allocUnsafe`: https://nodejs.org/api/buffer.html. `n/no-deprecated-api`: https://raw.githubusercontent.com/eslint-community/eslint-plugin-n/master/docs/rules/no-deprecated-api.md
- Loose equality and `x == null`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Equality_comparisons_and_sameness. `eqeqeq`: https://eslint.org/docs/latest/rules/eqeqeq
- `??` against `||`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Nullish_coalescing
- Float comparison and `EPSILON`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number/EPSILON. `no-loss-of-precision`: https://eslint.org/docs/latest/rules/no-loss-of-precision
- Money in minor units: kit choice, 909e23e9
- Safe integers and `JSON.parse`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number, https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON/parse
- `BigInt` with `JSON.stringify` and in mixed arithmetic: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/BigInt
- `Math.round` and `-0`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Math/round
- `isNaN` and `isFinite`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/isNaN, https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/isFinite. `use-isnan`: https://eslint.org/docs/latest/rules/use-isnan. `no-restricted-globals`: https://eslint.org/docs/latest/rules/no-restricted-globals
- `typeof null`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/typeof
- `Array.isArray` across realms: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/isArray
- `console.log` as dead code: kit choice, from the dead-code rule (`skills/kit-rules/reference/change.md` section 4), in 909e23e9. `no-console`: https://eslint.org/docs/latest/rules/no-console
- `var` scoping and hoisting: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/var. `const` over `let`: kit choice, 909e23e9. `no-var`, `prefer-const`: https://eslint.org/docs/latest/rules/no-var, https://eslint.org/docs/latest/rules/prefer-const
- Implicit globals: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Strict_mode. `no-undef`: https://eslint.org/docs/latest/rules/no-undef
- `with`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/with
- `this` in callbacks: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/this. Arrow functions as methods: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
- ASI and legacy octal: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Lexical_grammar
- `no-with`, `no-octal`, `no-unreachable`, `no-unexpected-multiline` on by default: https://raw.githubusercontent.com/eslint/eslint/v10.17.0/packages/js/src/configs/eslint-recommended.js
- `sort` and `toSorted`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/sort
- `parseInt`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/parseInt
- `Date` parsing and months: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Date, https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Date/parse
- `lastIndex`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp/test, https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp/lastIndex
- Sparse arrays, `Array.from`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array, https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/from
- `for...in`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for...in
- Reviver: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON/parse
- `require` with `import`, `import()`, `createRequire`, top-level `await` exit 13: https://nodejs.org/api/esm.html. `ERR_REQUIRE_ASYNC_MODULE`, `exports` rebinding: https://nodejs.org/api/modules.html. `n/no-top-level-await`: https://raw.githubusercontent.com/eslint-community/eslint-plugin-n/master/docs/rules/no-top-level-await.md
- Lockfile committed: https://docs.npmjs.com/cli/v11/configuring-npm/package-lock-json, https://nodejs.org/en/learn/getting-started/security-best-practices
- `fs.exists` race: https://nodejs.org/api/fs.html
- Synchronous APIs in a server: https://nodejs.org/en/learn/asynchronous-work/dont-block-the-event-loop

## reference/practices.md

### Claims

- ES modules for new code: kit choice, 9786c284
- `.mjs` and `.cjs`, `"type"`: https://nodejs.org/api/packages.html
- `import()` from CommonJS, `import` of CommonJS, `createRequire`: https://nodejs.org/api/esm.html
- Side-effect imports: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/import, https://webpack.js.org/guides/tree-shaking/
- `using` and `SuppressedError`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/using. Node 24: https://nodejs.org/en/blog/release/v24.0.0. Below Node 24, `try`/`finally`: kit choice, 909e23e9
- `cause`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error/cause. `preserve-caught-error`: https://eslint.org/docs/latest/rules/preserve-caught-error, https://eslint.org/docs/latest/use/migrate-to-10.0.0
- Built-in error kinds, subclasses, `this.name`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error
- `Promise.all`, `allSettled`, `race`, `any`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Promise
- `for await...of`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for-await...of
- `Map` with user keys: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Map. Plain object for a fixed key set: kit choice, 909e23e9
- `Set` lookups: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Set
- `WeakMap`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/WeakMap
- `at()`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/at
- `Object.hasOwn`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/hasOwn. `prefer-object-has-own`, `no-prototype-builtins`: https://eslint.org/docs/latest/rules/prefer-object-has-own, https://eslint.org/docs/latest/rules/no-prototype-builtins
- Logical assignment: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Logical_nullish_assignment, https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Logical_AND_assignment
- Numeric separators: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Lexical_grammar#numeric_separators
- Optional chaining: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Optional_chaining
- Destructuring: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Destructuring
- Spread: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Spread_syntax
- Rest parameters over `arguments`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/arguments
- `npm ci`, `--ignore-scripts`: https://nodejs.org/en/learn/getting-started/security-best-practices
- `@ts-check`, `jsconfig.json`: https://www.typescriptlang.org/docs/handbook/intro-to-js-ts.html. The `tsc --checkJs` command and `"checkJs"` in `jsconfig.json`: could not verify on that page
- JSDoc tags: https://www.typescriptlang.org/docs/handbook/jsdoc-supported-types.html. `@satisfies` in 5.0: https://www.typescriptlang.org/docs/handbook/release-notes/typescript-5-0.html

## reference/package-json.md

### Claims

- `"type"`: https://nodejs.org/api/packages.html. Syntax detection: https://nodejs.org/api/cli.html
- `"exports"` closes other subpaths: https://nodejs.org/api/packages.html
- Dual package hazard: https://raw.githubusercontent.com/nodejs/package-examples/main/guide/07-dual-packages/README.md, https://nodejs.org/api/packages.html#conditional-exports
- `engines` advisory: https://docs.npmjs.com/cli/v11/configuring-npm/package-json. Active LTS minimum: kit choice, 909e23e9. eslint-plugin-n reads it: https://raw.githubusercontent.com/eslint-community/eslint-plugin-n/master/README.md

## reference/tooling.md

### Claims

- ESLint 10.17.0, `@eslint/js` 10.0.1, the 64 recommended rules: https://registry.npmjs.org/eslint/latest, https://registry.npmjs.org/@eslint/js/latest, https://raw.githubusercontent.com/eslint/eslint/v10.17.0/packages/js/src/configs/eslint-recommended.js
- eslint-plugin-promise 7.3.0 and its recommended rules: https://registry.npmjs.org/eslint-plugin-promise/latest, https://raw.githubusercontent.com/eslint-community/eslint-plugin-promise/main/index.js
- eslint-plugin-n 18.6.0 and its recommended configs: https://registry.npmjs.org/eslint-plugin-n/latest, https://raw.githubusercontent.com/eslint-community/eslint-plugin-n/master/README.md
- typescript-eslint 8.76.0 `recommended-type-checked`: https://registry.npmjs.org/typescript-eslint/latest, https://raw.githubusercontent.com/typescript-eslint/typescript-eslint/v8.76.0/packages/eslint-plugin/src/configs/flat/recommended-type-checked.ts, https://typescript-eslint.io/users/configs/
- Prettier 3.10.3 formats only: https://registry.npmjs.org/prettier/latest, https://prettier.io/docs/rationale
