# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 3.5 | Reactive Props Destructure is on by default: `const { foo = 1 } = defineProps<Props>()` stays reactive, and native defaults need no factory | Destructure with defaults in place of `withDefaults`; pass a destructured prop to `watch` or a composable as a getter, `() => foo` |
| 3.5 | `useTemplateRef("input")` | It in place of a `ref(null)` whose name must match the `ref` attribute |
| 3.5 | `useId()` generates ids stable across server and client | It for form and ARIA ids that must match between server and client |
| 3.5 | `onWatcherCleanup()` registers a cleanup from inside a watcher, synchronously, before any `await` | It in place of the `onCleanup` argument where the cleanup is registered before the first `await` |
| 3.5 | `deep` takes a number for the maximum traversal depth | `deep: 1` in place of `deep: true` where one level is enough |
| 3.5 | `<Teleport defer>` resolves its target after the current mount or update | `defer` where the target is rendered by Vue in the same tick |
| 3.5 | Lazy hydration with `defineAsyncComponent({ hydrate: hydrateOnVisible() })`, and `data-allow-mismatch` for unavoidable mismatches | Lazy hydration for below-the-fold components; `data-allow-mismatch` only for a mismatch that can't be removed |
| 3.5 | Template refs inside `v-for` fill an array | Expect the array order not to follow the source array |
| 3.4 | `defineModel()` is stable, the recommended way to implement a component `v-model` | `defineModel()` in place of a `modelValue` prop and an `update:modelValue` emit (`practices.md`) |
| 3.4 | `watch` takes `once: true`, and a computed receives its previous value | `once: true` in place of stopping the watcher by hand |
| 3.4 | A computed triggers effects only when its value changes | Return the previous object from a computed that would otherwise build an equal new one |
| 3.4 | `v-bind` same-name shorthand, `:id` for `:id="id"` | The shorthand, where the project uses it consistently |
| 3.4 | Reactivity Transform, `app.config.unwrapInjectedRef`, the `v-is` directive, and `@vnodeXXX` listeners are removed, and the global `JSX` namespace is no longer registered | Plain `ref` and `.value`, `is="vue:..."`, `@vue:XXX`, and `jsxImportSource` in tsconfig |
| 3.4 | Hydration mismatch errors name the mismatched node, with details in production behind `__VUE_PROD_HYDRATION_MISMATCH_DETAILS__` | Turn the flag on to debug a production mismatch |
