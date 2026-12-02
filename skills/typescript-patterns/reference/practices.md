# Practices

## `type Message = { kind: "error"; reason: string } | { kind: "ok"; data: Data }`

`info`. Kit choice. Discriminate a union by a literal `kind` field, or `type` where it doesn't collide with a domain field, the same name across the codebase, and narrow with `if (msg.kind === "error")`.

## `type UserId = string & { readonly __brand: "UserId" }`

`info`. Kit choice. Brand IDs and money so a plain `string` or `number` isn't assignable to them, and build branded values only at boundaries: parsers, decoders, and validators. Several invariants intersect brands, `type VerifiedEmail = Email & Verified`. A validator can brand on success: Zod `z.uuid().brand<"UserId">()`, Valibot `v.pipe(v.string(), v.uuid(), v.brand("UserId"))`.

## `export function total(items: Item[]): number`

`info`. Kit choice. An exported function declares its return type, which makes the contract clear to callers; internal functions infer theirs. `isolatedDeclarations` requires it for every export.

Enforced by: `@typescript-eslint/explicit-module-boundary-types`, off by default, in no shared config.

## `import { Button } from "./components"` through an `index.ts` barrel

`info`. Kit choice. In application code, import each symbol from its source file, since a barrel makes the build compile every module it re-exports and the module graph before tree-shaking, and runs each one's top-level code. A library keeps one shallow barrel at its package entry point, none deeper.
