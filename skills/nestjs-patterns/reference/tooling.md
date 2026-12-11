# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| oxlint 1.95 | `nest new` 12 generates `.oxlintrc.json` with `typescript/no-floating-promises` as an error and `no-explicit-any` off. Type-aware rules such as `no-floating-promises` run only with `--type-aware` or `options.typeAware: true`; the `typescript-starter` repo's lint script passes neither | None | `npm run lint`, `oxlint --type-aware src/ test/` |
| `@darraghor/eslint-plugin-nestjs-typed` 7.5 | `flatRecommended`, among them `all-properties-are-whitelisted`, `validation-pipe-should-use-forbid-unknown`, `uploaded-file-should-be-validated`, and `injectable-should-be-provided`. Needs ESLint and Node 24 | None | ESLint, for a project that kept ESLint |
| TypeScript 6 | `nest new` sets `emitDecoratorMetadata` and `experimentalDecorators` | None | `nest build`, `tsc` |
