# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 7.1 | A programmatic API ships in `typescript/sync`, `typescript/async`, `typescript/ast`, and other entry points, and content mappers type-check `.vue`, `.astro`, and similar files once a mapper package is registered | A tool moves off `tsc6` once it supports the new API; run mappers with `tsc --runExternalCode`, which executes the package's code |
| 7.1 | Constraints on a type parameter are enforced inside a distributive conditional type's branches, so code that compiled on 7.0 can error | Constrain the type parameter, or wrap both sides in a tuple to stop the distribution |
| 7.1 | `es2026` is a stable `target` and `lib` | `es2026` in place of `esnext` for those APIs |
| 7.0 | The compiler is the native Go port. Every option 6.0 deprecated is an error: `target: es5`, `downlevelIteration`, `moduleResolution` `node`, `node10`, and `classic`, `module` `amd`, `umd`, `systemjs`, and `none`, `baseUrl`, `alwaysStrict: false`, and `esModuleInterop` or `allowSyntheticDefaultImports` set to `false` | Clear every 6.0 deprecation warning, with no `ignoreDeprecations`, before moving to 7.0 |
| 7.0 | `stableTypeOrdering` is always on, and code that compiles on 6.0 with it on and no `ignoreDeprecations` compiles the same on 7.0 | Turn `stableTypeOrdering` on in 6.0 to see 7.0's results first |
| 7.0 | `rootDir` defaults to `./` | Set `rootDir` to the source folder, such as `"./src"`, when the sources sit in one |
| 7.0 | No programmatic API, and no type checking of Vue, MDX, Astro, Svelte, or Angular templates, until 7.1 | On 7.0, `@typescript/typescript6` (`tsc6`) for tools that need the 6.0 API or template checking; on 7.1, the 7.1 row |
| 7.0 | JSDoc in `.js` files: `@enum` and `@class` are no longer special, a postfix `!` and a bare `?` type are gone, and values can't be used as types | Rewrite those annotations before moving `checkJs` code to 7.0 |
| 7.0 | File paths on the command line with a `tsconfig.json` present are an error | `tsc -p`, or `--ignoreConfig` to compile the named files alone |
| 6.0 | Defaults: `strict` is `true`, `module` is `esnext`, `target` is the current-year edition (`es2025`), `noUncheckedSideEffectImports` is `true`, `libReplacement` is `false`, `rootDir` is the `tsconfig.json` folder, and `types` is `[]` | Set `"strict": false` only deliberately; list in `types` every `@types` package whose globals the code uses, or `["*"]` for the old behavior |
| 6.0 | `outFile`, `moduleResolution: classic`, and `module` `amd`, `umd`, `systemjs`, and `none` are removed; the options 7.0 rejects are deprecated, silenced by `"ignoreDeprecations": "6.0"` | Move off them in 6.0 (the 7.0 rows) |
| 6.0 | `esModuleInterop` and `allowSyntheticDefaultImports` are always on | Delete `false` settings, and use a default import for a CommonJS module whose API sits on inherited properties |
| 6.0 | The `module` keyword for a namespace and `assert` on imports are deprecated | `namespace`, and `with { type: "json" }` |
| 5.9 | `ArrayBuffer` is no longer a supertype of typed arrays such as `Buffer` | Fix the calls that pass a typed array where an `ArrayBuffer` is typed |
| 5.9 | `module: node20`, which implies `target: es2023` | `node20` for code that runs on Node 20 and later |
| 5.8 | `erasableSyntaxOnly` errors on enums, namespaces with runtime code, parameter properties, and `import =` | Turn it on for code Node runs by type stripping |
| 5.8 | Under `module: nodenext`, `require()` of an ES module type-checks, and `assert { }` on an import is an error | `with { }`; `module: node18` to keep `require()` of ESM an error |
| 5.7 | `rewriteRelativeImportExtensions` rewrites relative `.ts` imports to `.js` in the output, but not `paths` aliases, extensionless imports, or computed dynamic imports | Write relative imports with the `.ts` extension when the output must run |
| 5.7 | Under `module: nodenext`, a JSON import needs `with { type: "json" }` and has no named exports | `import data from "./data.json" with { type: "json" }`, and read fields off `data` |
| 5.7 | Typed arrays are generic over their buffer type | Expect new `TS2322` and `TS2345` errors on `Buffer`, and fix each call |
| 5.7 | A variable that's never initialized is reported, even when read inside a nested function | Initialize it, or type it to include `undefined` |
| 5.6 | A condition that's always truthy or always nullish, such as a regex literal, an arrow function, or `??` on a comparison, is an error | Fix the condition |
| 5.6 | `noUncheckedSideEffectImports` checks that a side-effect import resolves; on by default from 6.0 | Fix or declare the unresolved import |
| 5.6 | `strictBuiltinIteratorReturn` is on under `strict` | Fix the errors it reports on built-in iterator results |
| 5.5 | Type predicates are inferred, so `filter` narrows on its own and some results change type | Recheck `filter` calls whose result type changed |
| 5.5 | The options 5.0 deprecated (`importsNotUsedAsValues`, `preserveValueImports`, `target: es3`, `out`, `suppressImplicitAnyIndexErrors`, and others) do nothing, and are errors from 6.0 | `verbatimModuleSyntax`, and delete the rest |
| 5.5 | `isolatedDeclarations`, which needs `declaration` or `composite`, requires annotations on exports so other tools can emit declaration files | Turn it on in a library whose declarations a tool other than `tsc` builds |
| 5.4 | `module: preserve`, which implies `moduleResolution: bundler`, `esModuleInterop`, and `resolveJsonModule` | `preserve` when a bundler or runtime reads the `.ts` files |
| 5.4 | `NoInfer<T>` blocks inference from the type it wraps | `NoInfer<T>` on a parameter that shouldn't be an inference site for `T` |
