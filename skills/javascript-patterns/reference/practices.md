# Practices

Contents: modules (ESM, `.mjs` and `.cjs`, `import()`, `createRequire`, side-effect imports), errors (`using`, `cause`, subclasses), promises (`all`, `allSettled`, `race`, `any`, `for await`), collections (`Map`, `Set`, `WeakMap`), syntax (`at`, `Object.hasOwn`, logical assignment, separators, `?.`, destructuring, spread, rest parameters), installs (`npm ci`, scripts), and JSDoc with `@ts-check`.

## `import` and `export` in new code

`info`. Kit choice. New code is an ES module; CommonJS (`require`, `module.exports`) stays only in code that's already CommonJS.

## `.mjs` and `.cjs`

`info`. A `.mjs` file is always an ES module and a `.cjs` file always CommonJS, whatever the nearest `package.json` says. Use them for the one file that needs the other system.

## `await import("./esm-module.js")` from CommonJS

`info`. CommonJS loads an ES module with `import()`, or with `require()` when the module graph has no top-level `await` (`upgrades.md`). In an ES module, `import` loads CommonJS in most cases; `module.createRequire()` covers the rest.

## `import "./setup.js"` and imports nothing uses

`info`. An import runs the module's top-level code before the importing module's code, even when no binding is used, and a bundler keeps side effects it can't prove absent. Remove an import nothing uses, and keep a side-effect import only where its effect is the point.

## `using handle = openResource()`

`info`. On Node 24+, `using` and `await using` dispose a resource that has `[Symbol.dispose]` or `[Symbol.asyncDispose]` at the end of its block, in place of a hand-written `try`/`finally`. When disposal throws on top of another error, the errors are aggregated in a `SuppressedError`. Below Node 24, or with a toolchain that can't parse `using`, keep `try`/`finally`.

## `throw new Error("Database connection failed", { cause: err })`

`info`. When rethrowing with a more specific message, pass the caught error as `cause`, so the original stays reachable.

Enforced by: `preserve-caught-error`, on by default from ESLint 10.

## `class NotFoundError extends Error`

`info`. Throw the most specific built-in error (`TypeError`, `RangeError`, `SyntaxError`, `URIError`, `ReferenceError`, `AggregateError` for a batch). When callers branch on the kind, define a subclass that sets `this.name`, and check it with `instanceof`.

## `Promise.all(tasks)` against `Promise.allSettled(tasks)`

`info`. `Promise.all` rejects on the first rejection, so use it when one failure should fail the batch. `Promise.allSettled` fulfills once every input settles, with an object per input that says whether it fulfilled or rejected.

## `Promise.race(tasks)` against `Promise.any(tasks)`

`info`. `Promise.race` settles with the first promise to settle, fulfilled or rejected. `Promise.any` fulfills with the first to fulfill, and rejects with an `AggregateError` only when every input rejects.

## `for await (const chunk of stream)`

`info`. The loop awaits each value before asking for the next, so it runs one at a time, and an early `break` or throw calls the iterator's `return()` for cleanup. For concurrency over a sync iterable, `Promise.all(Array.from(iterable, fn))`; to collect an async iterable, `Array.fromAsync` on ES2026+.

## `const cache = new Map()` for keys from input

`info`. Kit choice. A `Map` holds only the keys put into it, so user-provided keys can't collide with or override the prototype. Use a `Map` for keys from input or data and for non-string keys, and a plain object for a fixed set of keys known in the code. A `Map` keys objects by identity, iterates in insertion order, and has `size`.

## `seen.has(id)` on a `Set`

`info`. A `Set` lookup is sublinear on average, faster than an array's `includes` on the same number of elements. Use a `Set` for unique values and seen-checks.

## `const meta = new WeakMap()`

`info`. A `WeakMap` attaches data to an object you don't own without keeping the object alive. Its keys are objects or non-registered symbols, and it can't be iterated.

## `array.at(-1)`

`info`. `at()` counts back from the end with a negative index, in place of `array[array.length - 1]`.

## `Object.hasOwn(obj, key)`

`info`. It works on `Object.create(null)` objects and on objects that override `hasOwnProperty`, which `Object.prototype.hasOwnProperty.call(obj, key)` exists to work around.

Enforced by: `prefer-object-has-own`, off by default; `no-prototype-builtins`, on by default, reports `obj.hasOwnProperty(key)`.

## `options.retries ??= 3`

`info`. `a ??= b` assigns only when `a` is `null` or `undefined`, `a ||= b` only when it's falsy, and `a &&= b` only when it's truthy. Write an `if` when the condition isn't obvious from the operator.

## `1_000_000`

`info`. Numeric separators group digits. One underscore at a time, never at the end, and never after a leading `0`; `100__000`, `100_`, and `0_1` are syntax errors.

## `user?.profile?.name`

`info`. Optional chaining short-circuits to `undefined` when the value before `?.` is `null` or `undefined`, for property access (`?.prop`, `?.[key]`) and calls (`fn?.()`). Its result can't be assigned to.

## `const { retries = 3, id: userId } = options`

`info`. A destructuring default applies only when the property is missing or `undefined`, never for `null`. `{ id: userId }` renames, and destructuring `null` or `undefined` throws a `TypeError`.

## `const copy = { ...original }`

`info`. Spread copies one level deep, so nested objects stay shared with the original, and it skips non-enumerable properties and the prototype.

## `function sum(...values)`

`info`. Use rest parameters in place of `arguments`, an array-like object without array methods that, in sloppy mode, stays in sync with simple parameters.

## `npm ci` in CI

`info`. `npm ci` fails when the lockfile and `package.json` disagree, where `npm install` ignores the lockfile. Install with `--ignore-scripts` where dependency install scripts aren't needed.

## `// @ts-check` with JSDoc types

`info`. In a `.js` file, `// @ts-check` on the first line makes TypeScript report type errors, in the editor and in `tsc --noEmit --allowJs --checkJs`; without it, they're silent. For the whole project, `jsconfig.json` with `"checkJs": true`, plus `"strict": true`.

## `/** @param {string} name */`

`info`. The JSDoc tags TypeScript reads: `@param {Type} name`, `@returns {Type}`, `@type {Type}` (`/** @type {string[]} */ ([])`), `@typedef {{ id: string, name: string }} User`, `@template T` for generics, and on TypeScript 5.0+ `@satisfies {Type}`, which checks a value against a type without widening it.
