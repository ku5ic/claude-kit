# Practices

Contents: values and assertions (`unknown`, `satisfies`, `as const`, `const` type parameters), narrowing (`typeof`, `in`, `instanceof`, discriminated unions, exhaustive `switch`), branded types, signatures (unions over overloads, return types, variance), type-level code (mapped and template literal types, conditional types), and modules (type-only imports, barrel files).

## `const value: unknown = JSON.parse(text)`

`info`. Use `unknown` for a value whose type isn't known, and narrow it before use; `unknown` keeps the checks `any` turns off.

## `const palette = { ... } satisfies Record<Color, string>`

`info`. On 4.9+, `satisfies` checks a value against a type and keeps the value's own, narrower type; an annotation widens it to the annotated type. Annotate only when widening is the point.

## `const routes = { home: "/" } as const satisfies Record<string, \`/${string}\`>`

`info`. `as const` keeps the literals and makes them `readonly`, and `satisfies` checks them against the contract. Use the pair for route tables, permission maps, and literal-typed config. `as const` applies only directly to a literal expression.

## `const pair = [1, 2] as const`

`info`. `as const` makes an array literal a `readonly` tuple, `readonly [1, 2]`. Tuples are rarely changed after creation, so a `readonly` tuple type is a good default.

## `function defineRoutes<const T extends readonly string[]>(routes: T): T`

`info`. On 5.0+, a `const` type parameter infers a passed literal's exact shape, so callers skip `as const`. Give it a `readonly` constraint, since with a mutable one inference falls back to the constraint, and it affects only literals written in the call.

## `typeof value === "string"`

`info`. `typeof` narrows to `"string"`, `"number"`, `"bigint"`, `"boolean"`, `"symbol"`, `"undefined"`, `"object"`, or `"function"`. `typeof null` is `"object"`, so an `"object"` check still needs `!== null`.

## `"swim" in animal`

`info`. `in` narrows between object types that share no discriminator. A property optional in both types keeps both on each side of the check.

## `error instanceof HttpError`

`info`. `instanceof` narrows by prototype chain, for values constructed with `new`.

## `type Message = { kind: "error"; reason: string } | { kind: "ok"; data: Data }`

`info`. Kit choice. Discriminate a union by a literal `kind` field, or `type` where it doesn't collide with a domain field, the same name across the codebase, and narrow with `if (msg.kind === "error")`.

## `default: return assertNever(msg)` at the end of a `switch` over a union

`info`. Since nothing is assignable to `never`, passing the narrowed value to `assertNever(x: never): never`, or assigning it to a `never` variable, fails the typecheck when a variant is added and not handled.

Enforced by: `@typescript-eslint/switch-exhaustiveness-check`, off by default, in no shared config.

## `type UserId = string & { readonly __brand: "UserId" }`

`info`. Kit choice. Brand IDs and money so a plain `string` or `number` isn't assignable to them, and build branded values only at boundaries: parsers, decoders, and validators. Several invariants intersect brands, `type VerifiedEmail = Email & Verified`. A validator can brand on success: Zod `z.uuid().brand<"UserId">()`, Valibot `v.pipe(v.string(), v.uuid(), v.brand("UserId"))`.

## `function len(x: string | unknown[])` in place of two overloads

`info`. Prefer a union parameter to overloads when possible, and an optional parameter to overloads that differ only in trailing parameters with the same return type.

## `export function total(items: Item[]): number`

`info`. Kit choice. An exported function declares its return type, which makes the contract clear to callers; internal functions infer theirs. `isolatedDeclarations` requires it for every export.

Enforced by: `@typescript-eslint/explicit-module-boundary-types`, off by default, in no shared config.

## `interface State<in out T>`

`info`. Variance annotations, on 4.7+, are almost never needed. Write one only for an identified need, such as a deeply recursive type in a library, and never one that contradicts the type's structural variance.

## `{ [K in keyof T as \`on${Capitalize<K & string>}\`]: () => void }`

`info`. Rename keys with an `as` clause in a mapped type, and filter keys out by mapping them to `never`.

## `` type Pixels = `${number}px` ``

`info`. A template literal type constrains a string's shape. Types are erased at run time, so a value crossing a network or storage boundary still needs a runtime validator, and a large union of strings is better generated ahead of time.

## `T extends string ? A : B`

`info`. A conditional type distributes over a union in `T`; wrap both sides in brackets, `[T] extends [string]`, to stop it. Reach for one only when an overload or a plain union can't express the type.

## `import type { User } from "./user"`

`info`. Type-only imports and exports, `import type` and `export type`, are always removed from the output, and `verbatimModuleSyntax` (5.0+) requires them. Mixing a value and types from one module, on 4.5+: `import { run, type Result } from "./mod"`.

## `import { Button } from "./components"` through an `index.ts` barrel

`info`. Kit choice. In application code, import each symbol from its source file, since a barrel makes the build compile every module it re-exports and the module graph before tree-shaking, and runs each one's top-level code. A library keeps one shallow barrel at its package entry point, none deeper.
