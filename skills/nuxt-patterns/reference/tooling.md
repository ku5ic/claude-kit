# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| @nuxt/eslint 1.17 | `@eslint/js` recommended, eslint-plugin-vue `flat/recommended`, typescript-eslint `strict` when TypeScript is installed, and `nuxt/prefer-import-meta`, `nuxt/no-page-meta-runtime-values`, `nuxt/no-nuxt-config-test-key` | `features.typescript.tsconfigPath` for type-aware rules | The `@nuxt/eslint` module's generated `.nuxt/eslint.config.mjs`, run with `eslint .` |
| `nuxt typecheck` (CLI 4.1) | vue-tsc over the project, or Golar | `typescript.typeCheck: "build"` to check during `nuxt build` | `nuxt typecheck` |
| Nuxt dev diagnostics | Coded dev warnings, such as `NUXT_E3004` for one key with mismatched options and `NUXT_E3003` for a fetch after mount | None | `nuxt dev` |
