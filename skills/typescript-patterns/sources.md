# typescript-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- TypeScript handbook: https://www.typescriptlang.org/docs/handbook/
- tsconfig reference: https://www.typescriptlang.org/tsconfig
- TypeScript blog: https://devblogs.microsoft.com/typescript/
- typescript-eslint rules: https://typescript-eslint.io/rules/
- npm dist-tags: https://registry.npmjs.org/-/package/typescript/dist-tags

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/-/package/typescript/dist-tags and the announcements at https://devblogs.microsoft.com/typescript/announcing-typescript-7-1/, https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/, https://devblogs.microsoft.com/typescript/announcing-typescript-6-0/, https://devblogs.microsoft.com/typescript/announcing-typescript-5-9/

- 7.1 (7.1.2 on 2026-12-17): the programmatic API, content mappers, stricter distributive conditional types, `es2026`. No deprecation or removal.
- 7.0 (2026-07-08, last 7.0.2): the native Go compiler. The options 6.0 deprecated are errors, `stableTypeOrdering` is always on, `rootDir` defaults to `./`, and there's no programmatic API yet. 6.0 was the last JavaScript-based release.
- 6.0 (2026-03-23): `strict`, `module`, `target`, `noUncheckedSideEffectImports`, `libReplacement`, `rootDir`, and `types` defaults changed; `outFile`, `classic`, and the AMD-era `module` values removed.

### Claims

- 7.1.2 latest: https://registry.npmjs.org/-/package/typescript/dist-tags
- Row gating by the installed version: kit choice, 909e23e9

## reference/upgrades.md

### Claims

- 7.1 rows: https://devblogs.microsoft.com/typescript/announcing-typescript-7-1/
- 7.0 rows (native port, rejected options, `stableTypeOrdering`, `rootDir`, no API, `tsc6`, template checking, JSDoc changes, command-line files): https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/, https://devblogs.microsoft.com/typescript/announcing-typescript-7-0-rc/, https://github.com/microsoft/typescript-go/blob/main/CHANGES.md
- 6.0 rows (defaults, removals, deprecations, `ignoreDeprecations`, interop always on, `module` keyword, `assert`): https://devblogs.microsoft.com/typescript/announcing-typescript-6-0/, https://devblogs.microsoft.com/typescript/announcing-typescript-6-0-rc/. Inherited properties and default imports: https://www.typescriptlang.org/tsconfig#esModuleInterop
- 5.9 rows: https://devblogs.microsoft.com/typescript/announcing-typescript-5-9/
- 5.8 rows (`erasableSyntaxOnly`, `require()` of ESM, `assert`, `node18`): https://devblogs.microsoft.com/typescript/announcing-typescript-5-8/
- 5.7 rows (`rewriteRelativeImportExtensions`, JSON imports, typed arrays, never-initialized variables): https://devblogs.microsoft.com/typescript/announcing-typescript-5-7/
- 5.6 rows (truthy and nullish checks, `noUncheckedSideEffectImports`, `strictBuiltinIteratorReturn`): https://devblogs.microsoft.com/typescript/announcing-typescript-5-6/
- 5.5 rows (inferred predicates, 5.0 deprecations, `isolatedDeclarations`): https://devblogs.microsoft.com/typescript/announcing-typescript-5-5/
- 5.4 rows (`preserve`, `NoInfer`): https://devblogs.microsoft.com/typescript/announcing-typescript-5-4/, https://www.typescriptlang.org/docs/handbook/utility-types.html

## reference/anti-patterns.md

### Claims

- `@ts-ignore` against `@ts-expect-error`: https://www.typescriptlang.org/docs/handbook/release-notes/typescript-3-9.html. `ban-ts-comment` and its description lengths: https://typescript-eslint.io/rules/ban-ts-comment/
- `any` turns off checking: https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html. `no-explicit-any` and disable comments: https://typescript-eslint.io/rules/no-explicit-any/. The `no-unsafe-*` rules: https://raw.githubusercontent.com/typescript-eslint/typescript-eslint/v8.76.0/packages/eslint-plugin/src/configs/flat/recommended-type-checked.ts
- `as unknown as` compiles, `TS2352` fires only without overlap: https://www.typescriptlang.org/docs/handbook/2/everyday-types.html, https://raw.githubusercontent.com/microsoft/TypeScript/release-6.0/src/compiler/diagnosticMessages.json. `no-unsafe-type-assertion`: https://typescript-eslint.io/rules/no-unsafe-type-assertion/. A comment for each: kit choice, 9786c284
- No runtime check behind an assertion: https://www.typescriptlang.org/docs/handbook/2/everyday-types.html
- `!`: https://www.typescriptlang.org/docs/handbook/2/everyday-types.html. `no-non-null-assertion`: https://typescript-eslint.io/rules/no-non-null-assertion/
- Explicit predicates are no safer than `as`, "if and only if": https://www.typescriptlang.org/docs/handbook/release-notes/typescript-5-5.html
- `Function`, `Object`, boxed types, `{}`: https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html, https://www.typescriptlang.org/docs/handbook/2/functions.html, https://typescript-eslint.io/rules/no-unsafe-function-type/, https://typescript-eslint.io/rules/no-wrapper-object-types/, https://typescript-eslint.io/rules/no-empty-object-type/
- Enums are runtime code, reverse mappings, `as const` objects: https://www.typescriptlang.org/docs/handbook/2/everyday-types.html, https://www.typescriptlang.org/docs/handbook/enums.html. Rejected by type stripping: https://nodejs.org/api/typescript.html. Unions across a contract: kit choice, 909e23e9
- Enum comparisons and mixed enums: https://typescript-eslint.io/rules/no-unsafe-enum-comparison/, https://typescript-eslint.io/rules/no-mixed-enums/
- Namespaces: https://www.typescriptlang.org/docs/handbook/namespaces-and-modules.html, https://typescript-eslint.io/rules/no-namespace/, https://www.typescriptlang.org/tsconfig#erasableSyntaxOnly
- Callbacks returning `void`, optional callback parameters, overload order, unions over one-position overloads: https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html
- Type parameters used once: https://www.typescriptlang.org/docs/handbook/2/functions.html, https://typescript-eslint.io/rules/no-unnecessary-type-parameters/
- Truthiness on primitives, the `filter` bug: https://www.typescriptlang.org/docs/handbook/2/narrowing.html, https://www.typescriptlang.org/docs/handbook/release-notes/typescript-5-5.html
- Soft `private`, `useDefineForClassFields`: https://www.typescriptlang.org/docs/handbook/2/classes.html
- `readonly` is shallow: https://www.typescriptlang.org/docs/handbook/2/objects.html
- `ReturnType`, `Parameters`, `infer` use the last overload: https://www.typescriptlang.org/docs/handbook/utility-types.html, https://www.typescriptlang.org/docs/handbook/2/conditional-types.html
- Inline `type` imports leave a side-effect import: https://www.typescriptlang.org/docs/handbook/release-notes/typescript-5-0.html, https://typescript-eslint.io/rules/no-import-type-side-effects/
- A module in a cycle returned unfinished: https://nodejs.org/api/modules.html. madge: https://github.com/pahen/madge. dependency-cruiser: https://github.com/sverweij/dependency-cruiser/blob/main/doc/rules-reference.md

## reference/practices.md

### Claims

- `unknown`: https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html
- `satisfies`: https://www.typescriptlang.org/docs/handbook/release-notes/typescript-4-9.html
- `as const`: https://www.typescriptlang.org/docs/handbook/release-notes/typescript-3-4.html. `readonly` tuples as a default: https://www.typescriptlang.org/docs/handbook/2/objects.html
- `const` type parameters and `readonly` constraints: https://www.typescriptlang.org/docs/handbook/release-notes/typescript-5-0.html
- `typeof`, `in`, `instanceof`, `never` exhaustiveness: https://www.typescriptlang.org/docs/handbook/2/narrowing.html. `switch-exhaustiveness-check`: https://typescript-eslint.io/rules/switch-exhaustiveness-check/
- Discriminator named `kind` or `type`: kit choice, 9786c284
- Branded types: kit choice, 909e23e9. Zod `.brand()` and `z.uuid()`: https://zod.dev/api. Valibot `brand`: https://valibot.dev/api/brand/
- Unions over overloads, optional over trailing overloads: https://www.typescriptlang.org/docs/handbook/2/functions.html, https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html
- Explicit return types on exports: kit choice, 909e23e9. https://typescript-eslint.io/rules/explicit-module-boundary-types/. `isolatedDeclarations`: https://www.typescriptlang.org/tsconfig#isolatedDeclarations
- Variance annotations: https://www.typescriptlang.org/docs/handbook/2/generics.html, https://www.typescriptlang.org/docs/handbook/release-notes/typescript-4-7.html
- Mapped types with `as`: https://www.typescriptlang.org/docs/handbook/2/mapped-types.html
- Template literal types, ahead-of-time generation: https://www.typescriptlang.org/docs/handbook/2/template-literal-types.html. Types erased: https://www.typescriptlang.org/docs/handbook/2/classes.html
- Distributive conditional types: https://www.typescriptlang.org/docs/handbook/2/conditional-types.html
- Type-only imports elided: https://www.typescriptlang.org/docs/handbook/modules/reference.html. `TS1484` under `verbatimModuleSyntax`: https://raw.githubusercontent.com/microsoft/TypeScript/release-6.0/src/compiler/diagnosticMessages.json. Inline `type` on 4.5: https://www.typescriptlang.org/docs/handbook/release-notes/typescript-4-5.html
- Barrel files: kit choice, 9786c284. Build cost: https://vercel.com/blog/how-we-optimized-package-imports-in-next-js. Imports run module code: https://www.typescriptlang.org/docs/handbook/2/modules.html

## reference/tsconfig.md

### Claims

- `strict` default and future checks: https://www.typescriptlang.org/tsconfig#strict, https://devblogs.microsoft.com/typescript/announcing-typescript-6-0/
- `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`, `noFallthroughCasesInSwitch`, `forceConsistentCasingInFileNames`: https://www.typescriptlang.org/tsconfig. Not in `strict`: https://www.typescriptlang.org/tsconfig#strict. `forceConsistentCasingInFileNames` default from 5.0: https://devblogs.microsoft.com/typescript/announcing-typescript-5-0/. `no-fallthrough`: https://eslint.org/docs/latest/rules/no-fallthrough
- `verbatimModuleSyntax`, `isolatedModules`, `erasableSyntaxOnly`: https://www.typescriptlang.org/tsconfig#verbatimModuleSyntax, https://www.typescriptlang.org/tsconfig#isolatedModules, https://www.typescriptlang.org/tsconfig#erasableSyntaxOnly
- `module` and `moduleResolution` per runtime: https://www.typescriptlang.org/docs/handbook/modules/reference.html, https://www.typescriptlang.org/docs/handbook/modules/theory.html, https://www.typescriptlang.org/docs/handbook/modules/guides/choosing-compiler-options.html
- `target` defaults, the lowest supported target: https://www.typescriptlang.org/tsconfig#target, https://www.typescriptlang.org/docs/handbook/modules/guides/choosing-compiler-options.html
- `paths`: https://www.typescriptlang.org/docs/handbook/modules/reference.html, https://www.typescriptlang.org/tsconfig#paths
- `baseUrl`, `ts5to6`: https://www.typescriptlang.org/tsconfig#baseUrl, https://devblogs.microsoft.com/typescript/announcing-typescript-6-0/
- Project references, `tsc -b`, solution files: https://www.typescriptlang.org/docs/handbook/project-references.html
- `skipLibCheck`: https://www.typescriptlang.org/tsconfig#skipLibCheck
- Unused code to ESLint: kit choice, 909e23e9. https://typescript-eslint.io/rules/no-unused-vars/

## reference/declaration-files.md

### Claims

- Hand-written declarations drift: https://www.typescriptlang.org/docs/handbook/modules/theory.html
- `reference path` and `reference types`, `@types` in `dependencies`: https://www.typescriptlang.org/docs/handbook/declaration-files/publishing.html
- Ambient `const enum`: https://www.typescriptlang.org/docs/handbook/enums.html
- Augmentation and ambient declarations: https://www.typescriptlang.org/docs/handbook/modules/reference.html, https://www.typescriptlang.org/docs/handbook/declaration-merging.html
- Global types: https://www.typescriptlang.org/docs/handbook/declaration-files/library-structures.html
- Namespaces in `.d.ts`: https://typescript-eslint.io/rules/no-namespace/

## reference/tooling.md

### Claims

- `tsc` 7.1.2 and the `strict` family: https://registry.npmjs.org/typescript/latest, https://www.typescriptlang.org/tsconfig#strict
- typescript-eslint 8.76.0, its configs and peer range: https://registry.npmjs.org/typescript-eslint/latest, https://typescript-eslint.io/users/configs/, https://typescript-eslint.io/users/dependency-versions/, https://raw.githubusercontent.com/typescript-eslint/typescript-eslint/v8.76.0/packages/eslint-plugin/src/configs/flat/strict-type-checked.ts
- ESLint 10.17.0 and `no-fallthrough`: https://registry.npmjs.org/eslint/latest, https://raw.githubusercontent.com/eslint/eslint/main/packages/js/src/configs/eslint-recommended.js
- madge 8.0.0, dependency-cruiser 18.9.1: https://registry.npmjs.org/madge/latest, https://registry.npmjs.org/dependency-cruiser/latest
