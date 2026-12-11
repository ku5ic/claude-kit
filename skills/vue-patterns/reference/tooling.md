# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| eslint-plugin-vue 10.12 | `flat/essential` as errors: `no-use-v-if-with-v-for`, `require-v-for-key`, `no-mutating-props`, `no-side-effects-in-computed-properties`, `no-async-in-computed-properties`, `no-ref-as-operand`, `no-watch-after-await`, `no-lifecycle-after-await`, `valid-define-props`; `flat/strongly-recommended` and `flat/recommended` add warnings, among them `require-explicit-emits` and `no-v-html` | `flat/recommended`; `no-define-model-default`, `no-ref-object-reactivity-loss`, `require-explicit-slots` | `eslint .` with `pluginVue.configs["flat/recommended"]` in `eslint.config.js` |
| @vue/eslint-config-typescript 14.9 | typescript-eslint's configs adapted to `.vue` files, no Vue rules of its own | `vueTsConfigs.recommendedTypeChecked` | `withVueTs(...)` in `eslint.config.js` |
| vue-tsc 3.3 | `tsc` over `.vue` files, with template type checks | `vueCompilerOptions.strictTemplates` | `vue-tsc --noEmit` |
