# Anti-patterns

Severity levels: the report-format skill.

Contents: suppressions (`@ts-ignore`, `@ts-nocheck`), escape hatches (`any`, `as`, `as unknown as`, `!`, unchecked predicates), loose types (`Function`, `Object`, `{}`, boxed primitives), enums and namespaces, signatures (callbacks, overloads, unused type parameters), runtime gaps (truthiness filters, `private`, `readonly`, class fields, `ReturnType` of overloads), and modules (inline `type` imports, cycles).

## `// @ts-ignore`

`warning`. `@ts-ignore` stays silent once the line stops erroring, so it outlives the problem it hid. Use `// @ts-expect-error` with a description, which TypeScript reports when the error is gone.

Enforced by: `@typescript-eslint/ban-ts-comment`, on in `recommended`; `@ts-expect-error` needs a description of at least 3 characters there, 10 in `strict`.

## `// @ts-nocheck` at the top of a file

`failure`. It turns off checking for the whole file. Fix the errors, or suppress single lines with `// @ts-expect-error` and a reason.

Enforced by: `@typescript-eslint/ban-ts-comment`, on in `recommended`.

## `function parse(input: any)`

`failure`. `any` turns off type checking for the value and everything it flows into, like an `@ts-ignore` on every use. Use `unknown` and narrow it. Where `any` is the only option, mark it with `// eslint-disable-next-line @typescript-eslint/no-explicit-any` and a reason.

Enforced by: `@typescript-eslint/no-explicit-any`, on in `recommended`; `no-unsafe-assignment`, `no-unsafe-member-access`, `no-unsafe-return`, `no-unsafe-argument`, and `no-unsafe-call` report `any` flowing on, on in `recommended-type-checked`.

## `(response as any).data`

`failure`. A bare `as any` mid-expression removes every check on what follows. Narrow the value, or cast to the real type with the reason in a comment.

Enforced by: `@typescript-eslint/no-explicit-any`, on in `recommended`.

## `payload as unknown as Order`

`failure`. Kit choice. The double assertion compiles between any two types, and no default check reports it. Write it only with a comment naming why no narrower path exists and which runtime check guards the boundary.

Enforced by: `@typescript-eslint/no-unsafe-type-assertion`, off by default, in no shared config.

## `const user = data as User`

`warning`. An assertion does no runtime check, so a wrong one fails later with no error at the cast. Validate the value, or narrow it. For a literal the code writes itself, `satisfies User` checks it with no assertion (`practices.md`).

Enforced by: `@typescript-eslint/no-unsafe-type-assertion`, off by default, in no shared config.

## `user!.name`

`warning`. A non-null assertion changes nothing at run time; it's safe only where the value can't be `null` or `undefined`. Structure the code so the compiler sees that, or check the value.

Enforced by: `@typescript-eslint/no-non-null-assertion`, on in `strict`.

## `function isUser(x: unknown): x is User { return true }`

`warning`. TypeScript doesn't check an explicit predicate against its body, so it's no safer than an `as`. The body must do the runtime check its return type claims, in both directions.

## `callback: Function`, `options: Object`, `value: {}`, `name: String`

`failure`. `Function` accepts any callable and returns `any`, `Object` and the boxed `String`, `Number`, and `Boolean` types are almost never right, and `{}` is any non-nullish value, primitives included. Use a function type such as `() => void` or `(...args: never) => unknown`, `object` for any non-primitive, `unknown` for any value, and `string`, `number`, `boolean`.

Enforced by: `@typescript-eslint/no-unsafe-function-type`, `no-wrapper-object-types`, and `no-empty-object-type`, on in `recommended`.

## `export enum Status` in a contract shared with another team or service

`warning`. Kit choice. An enum is runtime code, not a type, which Node's type stripping and `erasableSyntaxOnly` reject, and a numeric enum adds a reverse mapping. Use a string-literal union or an `as const` object across a boundary; an enum may stay inside one module.

Enforced by: `erasableSyntaxOnly`, off by default.

## `if (fruit === "apple")` against an enum value, or an enum mixing numbers and strings

`warning`. Comparing an enum to a plain literal compiles, and a mixed enum behaves unexpectedly under `Object.keys` and `Object.values`. Compare with enum members, and keep each enum one kind.

Enforced by: `@typescript-eslint/no-unsafe-enum-comparison`, on in `recommended-type-checked`; `no-mixed-enums`, on in `strict-type-checked`.

## `namespace Shapes { ... }` in a `.ts` module

`warning`. Namespaces are outdated in modules, and one with runtime code fails under `erasableSyntaxOnly` and Node's type stripping. Use ES modules; a namespace belongs only in a declaration file (`declaration-files.md`).

Enforced by: `@typescript-eslint/no-namespace`, on in `recommended`, which allows `.d.ts` files by default.

## `fn: (data: any) => any` for a callback whose result is ignored

`warning`. An `any` return lets the caller use the result unchecked. Type the callback's return as `void`.

## `cb: (err?: Error, data?: string) => void` in a callback type

`warning`. An optional callback parameter means the caller may call it without that argument, and a callback with fewer parameters is already allowed. Make the parameters required unless the function is called without them.

## `function parse(x: unknown): unknown` declared before `function parse(x: string): string`

`warning`. TypeScript picks the first overload that matches, so a general overload before a specific one hides it. Put specific overloads first, and use a union parameter where overloads differ only in one argument's type.

## `function first<T>(items: unknown[]): T`

`warning`. A type parameter used once relates nothing, and can disguise an unsafe assertion. Use as few type parameters as possible, and drop one that appears in one place.

Enforced by: `@typescript-eslint/no-unnecessary-type-parameters`, on in `strict-type-checked`.

## `scores.filter((score) => !!score)`

`warning`. A truthiness check on a primitive drops `0`, `""`, and `NaN` along with `null` and `undefined`, so a score of zero vanishes. Compare with `!== undefined` or `!= null`.

## `private apiKey` for data that must stay hidden

`warning`. `private` and `protected` are checked only at compile time, so the field is readable at run time. Use a `#private` field, a closure, or a `WeakMap`.

## `readonly items: Item[]` treated as immutable

`info`. `readonly` stops reassignment of the property only; the array stays mutable, and an alias without `readonly` can change it. Use `ReadonlyArray<Item>` or `readonly Item[]` for the elements.

## `role: Role` redeclared in a subclass whose parent constructor sets `this.role`

`warning`. With `target` ES2022 or newer, or `useDefineForClassFields`, a derived class's field declaration is initialized after the parent constructor and overwrites the value the parent set. Don't redeclare a field the parent constructor sets.

## `ReturnType<typeof overloaded>`

`info`. `ReturnType`, `Parameters`, and `infer` read only the last overload signature, so the other overloads' types are lost. Write the type you need out where it isn't the last signature's.

## `import { type User } from "./user"` under `verbatimModuleSyntax`

`warning`. When every specifier is an inline `type`, the import is rewritten to `import {} from "./user"`, which still loads the module. Write `import type { User } from "./user"`.

Enforced by: `@typescript-eslint/no-import-type-side-effects`, off by default, in no shared config.

## `import { b } from "./b"` in `a.ts` while `b.ts` imports `./a`

`warning`. `tsc` compiles a cycle, but a module in a cycle can be returned before it finishes running, so an import is `undefined` at load, often through a barrel file. Extract the shared code into its own module; reordering imports isn't a fix.

Enforced by: `madge --circular`, or dependency-cruiser's `no-circular` rule, both off until configured.
