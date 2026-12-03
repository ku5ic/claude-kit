# Declaration files

## A hand-written `.d.ts` beside a `.js` file

`warning`. The compiler trusts a declaration file to describe its JavaScript exactly, so a hand-written, moved, or renamed one drifts silently from the code. Generate declarations with `declaration` or `isolatedDeclarations`.

## `/// <reference path="..." />` in a published declaration file

`warning`. Use `/// <reference types="..." />` for a dependency, and an `import` to reach a module file.

## `declare const enum` in a published declaration file

`failure`. Consumers with `isolatedModules` can't use an ambient `const enum`, and values inlined from one version of a dependency can disagree with the version loaded at run time, so code takes the wrong branch. Don't publish them; `preserveConstEnums` turns them into regular enums.

## `declare module "lib" { ... }` in a file with a top-level `import` or `export`

`warning`. The same syntax is an augmentation of `"lib"` in a module and an ambient declaration in a script, so adding an import changes what the block means. An augmentation can only patch existing declarations, not add top-level ones or augment a default export.

## `declare global { interface Options { ... } }` in a library's declarations

`warning`. Globals collide across declaration files. Declare types only under the global the library itself defines.

## `@types/*` that a published declaration imports, listed in `devDependencies`

`warning`. Consumers don't get it installed. List it in `dependencies`, and depend on the published `@types` package rather than copying its declarations.

## `namespace` in a declaration file

`info`. An ambient namespace in a `.d.ts` file describes a global or a UMD library, and `@typescript-eslint/no-namespace` allows it by default. In `.ts` source, it's a Trap (`anti-patterns.md`).
