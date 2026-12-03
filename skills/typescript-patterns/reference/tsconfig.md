# tsconfig.json

Contents: `strict` and the flags outside it, module settings (`verbatimModuleSyntax`, `isolatedModules`, `erasableSyntaxOnly`, `module`, `moduleResolution`, `target`, `paths`), project references, and settings that aren't findings.

## `"strict": false`

`failure`. `strict` is on by default from 6.0, so off is an explicit choice, and a newer release may add checks under it. Turn it back on. Below 6.0, set `"strict": true`.

## `noUncheckedIndexedAccess` off

`warning`. On 4.1+, it adds `undefined` to indexed access on arrays and index signatures, so `arr[0]` is `T | undefined`. `strict` doesn't include it. Turn it on.

## `exactOptionalPropertyTypes` off

`warning`. On 4.4+, `{ x?: T }` means `T` or absent, so assigning `undefined` to it is an error. Turn it on.

## `noImplicitOverride` off

`warning`. On 4.3+, an overriding method needs the `override` keyword, so a renamed base method doesn't leave a subclass silently out of sync. Turn it on.

## `noFallthroughCasesInSwitch` off

`warning`. On 1.8+, a non-empty `case` needs `break`, `return`, or `throw`. Turn it on.

Enforced by: ESLint `no-fallthrough`, on in `js.configs.recommended`, which typescript-eslint's configs don't add.

## `"forceConsistentCasingInFileNames": false`

`warning`. It makes import paths match the casing on disk, and defaults to `true` from 5.0. Below 5.0, set it to `true`.

## `verbatimModuleSyntax` off

`warning`. On 5.0+, imports and exports are emitted as written, and a type imported without `type` is an error (`TS1484`). It replaces `importsNotUsedAsValues` and `preserveValueImports`, and implies `isolatedModules`. Turn it on.

## `isolatedModules` off where Babel, swc, or esbuild transpile

`warning`. A single-file transpiler can't tell whether a name is a type, so `isolatedModules` reports the code it can't transpile alone, such as exporting a name that refers only to a type, or an ambient `const enum` member.

## `erasableSyntaxOnly` off where Node runs the `.ts` files

`warning`. On 5.8+, it reports the TypeScript constructs with runtime behavior, which Node's type stripping fails on. Turn it on.

## `"module"` and `"moduleResolution"`

`warning`. Node apps: `"module": "nodenext"`, or `node20` for Node 20 and later; `esnext` and `commonjs` are wrong for code Node runs. Bundled code, Bun, and `tsx`: `"module": "preserve"`, or `esnext` with `"moduleResolution": "bundler"`. A published library: `"module": "node18"`, since `bundler` hides compatibility issues from consumers without a bundler. Never `node10` or `classic`, which 7.0 rejects.

## `"target"`

`info`. Match the runtime. `nodenext` implies `esnext` and `node20` implies `es2023`, so a Node app can leave it unset. A library sets the lowest target it supports.

## `"paths"` aliases the runtime can't resolve

`failure`. `paths` doesn't change the import paths `tsc` emits, so an alias that type-checks can crash at run time. Use it only when a bundler or runtime has the same mapping, never in a published library, and use workspaces in a monorepo.

## `"baseUrl"`

`warning`. It was meant for AMD loaders, is deprecated in 6.0, and is an error in 7.0. Delete it; the `ts5to6` tool adjusts `baseUrl` and `rootDir` for 6.0.

## `"composite": true` and `"references"` in a monorepo

`info`. Project references need `composite` in each referenced project, with declaration emit left on and every implementation file matched by `include` or `files`, and a `references` array in the consumer. Build with `tsc -b`, since plain `tsc` doesn't build dependencies, and give a solution `tsconfig.json` `"files": []` so it doesn't compile files twice.

## `"skipLibCheck": true`

`info`. Not a finding: it's the recommended setting, trading the checking of declaration files for build time.

## `noUnusedLocals` and `noUnusedParameters`

`info`. Kit choice. Leave both off and let `@typescript-eslint/no-unused-vars` report unused code, which its docs recommend over the compiler flags.

Enforced by: `@typescript-eslint/no-unused-vars`, on in `recommended`.
