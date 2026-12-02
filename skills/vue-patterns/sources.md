# vue-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Vue guide: https://vuejs.org/guide/
- Vue API: https://vuejs.org/api/
- Vue core releases: https://github.com/vuejs/core/releases
- Vue core changelog: https://github.com/vuejs/core/blob/main/CHANGELOG.md
- Pinia: https://pinia.vuejs.org/

### Version notes

Checked: 2026-12-02 against https://registry.npmjs.org/vue, https://github.com/vuejs/core/blob/main/CHANGELOG.md, https://github.com/vuejs/core/blob/minor/CHANGELOG.md, https://blog.vuejs.org/posts/vue-3-5, https://blog.vuejs.org/posts/vue-3-4

- 3.5 (2024-09-03, latest 3.5.46 on 2026-11-20): Reactive Props Destructure on by default, `useTemplateRef`, `useId`, `onWatcherCleanup`, numeric `deep`, deferred Teleport, lazy hydration, `data-allow-mismatch`. 3.6 is at 3.6.0-rc.17 (2026-11-27), with opt-in Vapor Mode.
- 3.4 (2023-12-29): `defineModel` stable, `v-bind` shorthand, `once`, computed previous values; Reactivity Transform, `v-is`, and the global `JSX` namespace removed.

### Claims

- 3.5.46 latest, 3.6 RC: https://registry.npmjs.org/vue, https://github.com/vuejs/core/blob/minor/CHANGELOG.md
- Row gating, Vue 2 out of scope: kit choice, 9786c284

## reference/upgrades.md

### Claims

- 3.5 rows: https://blog.vuejs.org/posts/vue-3-5, https://vuejs.org/guide/components/props.html, https://vuejs.org/guide/essentials/watchers.html, https://vuejs.org/api/reactivity-core.html, https://vuejs.org/guide/built-ins/teleport.html, https://vuejs.org/guide/essentials/template-refs.html, https://vuejs.org/guide/scaling-up/ssr.html
- 3.4 rows: https://blog.vuejs.org/posts/vue-3-4, https://vuejs.org/guide/components/v-model.html, https://vuejs.org/guide/best-practices/performance.html

## reference/anti-patterns.md

### Claims

- `v-if` with `v-for`, keys: https://vuejs.org/style-guide/rules-essential.html, https://vuejs.org/guide/essentials/list.html. Rules: https://eslint.vuejs.org/rules/no-use-v-if-with-v-for.html, https://eslint.vuejs.org/rules/require-v-for-key.html
- `v-html`, `v-memo`: https://vuejs.org/api/built-in-directives.html. `no-v-html`: https://eslint.vuejs.org/rules/no-v-html.html
- URL injection, untrusted templates, `<script>`, mounting on user content: https://vuejs.org/guide/best-practices/security.html
- Destructuring, replacing, and primitives in `reactive`: https://vuejs.org/guide/essentials/reactivity-fundamentals.html. The `reactive` dev warning: https://raw.githubusercontent.com/vuejs/core/main/packages/reactivity/src/reactive.ts
- Shallow nesting: https://vuejs.org/api/reactivity-advanced.html
- Computed side effects, `sort` and `reverse`: https://vuejs.org/guide/essentials/computed.html, https://vuejs.org/guide/essentials/list.html. Rules: https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/docs/rules/no-side-effects-in-computed-properties.md, https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/docs/rules/no-async-in-computed-properties.md
- Prop mutation: https://vuejs.org/guide/components/props.html. `no-mutating-props`: https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/docs/rules/no-mutating-props.md
- `defineModel` defaults: https://vuejs.org/guide/components/v-model.html. `no-define-model-default`: https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/docs/rules/no-define-model-default.md
- Destructured props into `watch`: https://vuejs.org/guide/components/props.html
- Native event names in `emits`, no bubbling: https://vuejs.org/guide/components/events.html. `require-explicit-emits`: https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/docs/rules/require-explicit-emits.md
- Fallthrough attributes: https://vuejs.org/guide/components/attrs.html
- Deep watchers, `watchEffect` and `await`, `onWatcherCleanup` timing, async watchers: https://vuejs.org/guide/essentials/watchers.html. Rules: https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/docs/rules/no-watch-after-await.md, https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/docs/rules/no-lifecycle-after-await.md
- `onUpdated` loops: https://vuejs.org/api/composition-api-lifecycle.html
- SSR side effects, browser globals, hydration mismatches, cross-request pollution: https://vuejs.org/guide/scaling-up/ssr.html
- Composables called synchronously: https://vuejs.org/guide/reusability/composables.html
- `storeToRefs`, setup store state: https://pinia.vuejs.org/core-concepts/. `useStore()` before `await`: https://pinia.vuejs.org/cookbook/composing-stores.html. Escaping SSR state: https://pinia.vuejs.org/ssr/

## reference/practices.md

### Claims

- `ref` as the primary API: https://vuejs.org/guide/essentials/reactivity-fundamentals.html. `reactive` for one long-lived object: kit choice, 9786c284
- `toRefs` and `toRef`: https://vuejs.org/api/reactivity-utilities.html
- Shallow APIs, `triggerRef`, `markRaw`: https://vuejs.org/guide/best-practices/performance.html, https://vuejs.org/api/reactivity-advanced.html
- `<script setup>` for new SFCs: kit choice, 9786c284. Runs per instance: https://vuejs.org/api/sfc-script-setup.html. The Options API isn't deprecated: https://vuejs.org/guide/extras/composition-api-faq.html
- Type-only props, runtime props for validators: kit choice, 9786c284. One form per component, no local variables: https://vuejs.org/guide/typescript/composition-api.html, https://vuejs.org/api/sfc-script-setup.html
- `withDefaults` and factories: https://vuejs.org/guide/typescript/composition-api.html, https://vuejs.org/api/sfc-script-setup.html
- `defineModel`: https://vuejs.org/guide/components/v-model.html
- Emits: https://vuejs.org/guide/typescript/composition-api.html, https://vuejs.org/guide/components/events.html
- `defineSlots`, `defineExpose`: https://vuejs.org/api/sfc-script-setup.html, https://vuejs.org/guide/essentials/template-refs.html
- `watch` against `watchEffect`, getters, `immediate`, flush timing, cleanup: https://vuejs.org/guide/essentials/watchers.html, https://vuejs.org/api/reactivity-core.html
- Template refs and `null`: https://vuejs.org/guide/essentials/template-refs.html, https://vuejs.org/guide/typescript/composition-api.html
- Provide and inject: https://vuejs.org/guide/components/provide-inject.html, https://vuejs.org/guide/typescript/composition-api.html. Local data in props: kit choice, 9786c284
- Composables: https://vuejs.org/guide/reusability/composables.html. Composable before a store: kit choice, 9786c284
- Pinia over Vuex: https://vuejs.org/guide/scaling-up/state-management.html. Setup stores and `$reset`: https://pinia.vuejs.org/core-concepts/state.html
- `KeepAlive`: https://vuejs.org/guide/built-ins/keep-alive.html
- `Suspense`: https://vuejs.org/guide/built-ins/suspense.html
- `Teleport`: https://vuejs.org/guide/built-ins/teleport.html, https://vuejs.org/guide/scaling-up/ssr.html

## reference/tooling.md

### Claims

- eslint-plugin-vue 10.12.1, its configs and severities: https://registry.npmjs.org/eslint-plugin-vue/latest, https://eslint.vuejs.org/user-guide/, https://raw.githubusercontent.com/vuejs/eslint-plugin-vue/master/lib/configs/flat/vue3-essential.ts
- Uncategorized rules: https://eslint.vuejs.org/rules/
- @vue/eslint-config-typescript 14.9.0: https://registry.npmjs.org/@vue/eslint-config-typescript/latest, https://github.com/vuejs/eslint-config-typescript
- vue-tsc 3.3.14 and `vueCompilerOptions`: https://registry.npmjs.org/vue-tsc/latest, https://raw.githubusercontent.com/vuejs/language-tools/master/packages/language-core/README.md
