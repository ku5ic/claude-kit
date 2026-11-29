# Practices

Contents: reactive state (`ref`, `reactive`, `toRefs`, shallow APIs, `markRaw`), components (`<script setup>`, props, defaults, `defineModel`, emits, slots, `defineExpose`), watchers (`watch`, `watchEffect`, flush timing, cleanup), template refs, provide and inject, composables, Pinia, and built-ins (`KeepAlive`, `Suspense`, `Teleport`).

## `const count = ref(0)`

`info`. `ref()` is the primary API for reactive state, since `reactive()` holds only objects, can't be replaced, and loses reactivity when destructured. Read and write `.value` in script, and a top-level ref unwraps in the template.

## `reactive({ ... })` for one long-lived object

`info`. Kit choice. Use `reactive` over `ref` only for one object that lives as long as the component, has many properties, and is mutated in place. Use `ref` when a consumer destructures it or a top-level property is a primitive.

## `const { count } = toRefs(state)`

`info`. `toRefs` gives one ref per property of a reactive object, for destructuring or returning it from a composable. It covers only properties that exist at call time, so use `toRef` for one that may not exist yet.

## `shallowRef(bigResponse)` and `triggerRef`

`info`. For a large structure replaced wholesale, `shallowRef` and `shallowReactive` track only the root, so nested objects are treated as immutable. After mutating a `shallowRef`'s inner value in place, call `triggerRef` to update.

## `markRaw(new ThirdPartyClient())`

`info`. Some values, such as a complex third-party class instance or a component object, shouldn't be made reactive. Wrap them in `markRaw`, and beware that a raw and a proxied copy of one object differ in identity.

## `<script setup lang="ts">` for a new SFC

`info`. Kit choice. A new single-file component uses `<script setup>`, not `defineComponent({ setup })`. Its code runs once per component instance. The Options API isn't deprecated, so existing Options API code stays valid.

## `defineProps<{ id: string; count?: number }>()`

`info`. Kit choice. In a TypeScript project, use the type-only form, and the runtime form, `defineProps({ id: { type: String, required: true } })`, when a prop needs a validator. One component can't use both, and the argument can't reference variables declared in `<script setup>`.

## `withDefaults(defineProps<Props>(), { labels: () => [] })` on 3.4 and earlier

`info`. Below 3.5, set defaults with `withDefaults`, wrapping each mutable default in a factory. On 3.5+, destructure with defaults (`upgrades.md`).

## `const model = defineModel<string>()`

`info`. On 3.4+, `defineModel` implements a component `v-model`, read and written through `model.value`; `defineModel<T>("foo")` backs `v-model:foo`.

## `defineEmits<{ change: [id: string] }>()`

`info`. On 3.3+, the tuple form types emits, and the call-signature form still works. Declare every emitted event, and call `defineEmits` directly in `<script setup>`, never inside a function.

## `defineSlots<{ default(props: { msg: string }): unknown }>()`

`info`. On 3.3+, `defineSlots` declares the slot contract and takes only a type parameter.

## `defineExpose({ focus })`

`info`. A `<script setup>` component is closed to template refs by default. Expose what a parent may call, before any `await`. Prefer props and emits for parent and child interaction, and use a component ref only when it's needed.

## `watch(source, (value, old) => ...)` against `watchEffect`

`info`. `watch` tracks only its explicit source and runs the callback when that source changes. `watchEffect` runs at once and tracks every reactive value it reads synchronously. Watch a reactive object's property through a getter, `() => state.count`. Use `immediate: true` to run a `watch` on setup.

## `flush: "post"`

`info`. By default a watcher runs after parent updates and before the owner's DOM updates. `flush: "post"` runs it after Vue updates the DOM. `flush: "sync"` has no batching, so keep it to simple values that don't change many times in a row.

## `watch(id, async (id, _old, onCleanup) => { ... })`

`info`. Cancel an in-flight request when the source changes. Create an `AbortController` and abort it from `onWatcherCleanup()` on 3.5+, registered before the first `await`, or from the `onCleanup` argument.

## `const input = useTemplateRef("input")`

`info`. A template ref is `null` until the component mounts and again once its element unmounts. Read it after `onMounted`, and guard for `null` in a watcher or with TypeScript.

## `provide(ThemeKey, readonly(theme))`

`info`. Provide a ref or computed, not its unwrapped value. An injected ref isn't unwrapped. Keep mutations in the provider, provide a function for descendants to call, and wrap the value in `readonly()` to stop injectors mutating it. Key it with a `Symbol` typed `InjectionKey<T>` from a shared file, since a string key types the value as `unknown`.

## Props for data local to one component tree

`info`. Kit choice. Keep data that one component tree uses in props, and use provide and inject for cross-cutting values such as theme, locale, or the current user.

## `export function useMouse() { ... return { x, y } }`

`info`. A composable is a `use...` function that returns a plain object of refs, so callers can destructure it. It does DOM side effects in `onMounted` and removes them in `onUnmounted`, and it watches a ref or getter argument with `watch` or reads it with `toValue()` inside `watchEffect`. Mixins are no longer recommended.

## A composable before a Pinia store

`info`. Kit choice. Reach for a composable first for shared logic, and a Pinia store only for state several distant consumers read or mutate.

## `defineStore("user", () => { ... return { user, signIn } })`

`info`. Use Pinia for app-wide state; Vuex is in maintenance mode. Consume a store through `useUserStore()` called at the top of setup, and give a setup store its own `$reset()` if it needs one.

## `<KeepAlive include="Dashboard">`

`info`. A conditionally cached component needs a `name`, which `<script setup>` infers from the filename. `onActivated` and `onDeactivated` also run on mount and unmount.

## `<Suspense>` around an async `setup()`

`info`. `<Suspense>` is experimental and its API may change. It has no error handling of its own, so pair it with `onErrorCaptured`.

## `<Teleport to="#modal">`

`info`. The target must be in the DOM when the `<Teleport>` mounts, or use `defer` on 3.5+. In SSR, avoid targeting `body`, or render the Teleport on mount.
