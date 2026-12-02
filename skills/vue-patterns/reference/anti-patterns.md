# Anti-patterns

Severity levels: the report-format skill.

Contents: templates (`v-if` with `v-for`, keys, `v-html`, `v-memo`, untrusted templates and URLs), reactivity (destructuring, swapping, primitives in `reactive`, shallow nesting, side effects in computed), props and events (mutation, `defineModel` defaults, destructured props, native event names, fallthrough attributes), watchers (deep, async, created late), lifecycle and SSR (`onUpdated` loops, side effects in setup, browser globals, hydration, module state), composables, and Pinia.

## `<li v-for="user in users" v-if="user.isActive">`

`failure`. `v-if` runs before `v-for` on the same element, so the condition can't see the iteration variable and errors. Filter with a computed and loop over it, or move the `v-if` to a wrapper such as `<ul>` or a `<template>`.

Enforced by: `vue/no-use-v-if-with-v-for`, on by default in `flat/essential`.

## `v-for` on a component with no `:key`

`warning`. A key is always required on components to keep their state down the subtree, and good practice on elements. Key by a stable primitive from the data, `:key="item.id"`, never an object.

Enforced by: `vue/require-v-for-key`, on by default in `flat/essential`.

## `<div v-html="comment.body">`

`failure`. Dynamic HTML is an easy XSS vector, so use `v-html` only on trusted content and never on user-provided content. Render the value as text with `{{ }}`. The rest of the client-side XSS surface is in security-patterns `reference/anti-patterns.md`.

Enforced by: `vue/no-v-html`, on as a warning in `flat/recommended` only.

## `<a :href="user.website">` with a URL the backend didn't sanitize

`failure`. A user-provided URL can carry `javascript:`, so sanitize it on the backend before it's saved. Vue doesn't sanitize URLs.

## `createApp({ template: userInput })` or a `<script>` rendered by Vue

`failure`. A non-trusted template is arbitrary JavaScript execution. Never use user content as a template, never render a `<script>` element, and never mount Vue on nodes that hold server-rendered user content.

## `v-memo` on an element inside a `v-for`

`warning`. `v-memo` doesn't work inside `v-for`. Put it on the same element as the `v-for`, and give it the dependency array it needs.

## `const { count } = reactive({ count: 0 })`

`failure`. Destructuring a primitive property, or passing it to a function, copies a plain value that no longer updates. Use `toRefs(state)`, or `ref()` from the start. Reactive Props Destructure of `defineProps()` on 3.5+ is the exception.

## `state = reactive(newState)`

`failure`. Consumers holding the first reference stop updating once the object is replaced. Mutate the reactive object in place, or hold the value in a `ref` and assign `.value`.

## `reactive("hello")`

`warning`. `reactive()` takes object types only, and a primitive comes back unchanged with a dev warning. Use `ref()`.

## A `shallowReactive` nested inside a deep `reactive`

`warning`. Mixing shallow and deep state gives a tree with inconsistent reactivity. Keep shallow structures at the root of a component's state.

## `computed(() => { count.value++; return list.value.sort() })`

`failure`. A computed getter must not mutate other state, make async requests, or touch the DOM, and `sort()` and `reverse()` mutate their array. Compute from a copy, `[...list.value].sort()`, and treat a computed's result as read-only.

Enforced by: `vue/no-side-effects-in-computed-properties` and `vue/no-async-in-computed-properties`, on by default in `flat/essential`.

## `props.items.push(item)` or `props.user.role = "admin"`

`failure`. Props flow one way, and Vue can't cheaply stop nested mutation, so a child that edits a prop object changes the parent's data behind its back. Emit an event for the parent to apply, or use `defineModel` for an explicit two-way contract.

Enforced by: `vue/no-mutating-props`, on by default in `flat/essential`, which reports nested and in-place mutation too.

## `defineModel({ default: [] })` with no value from the parent

`warning`. A `defineModel` default the parent never sets leaves parent and child out of sync. Have the parent pass a value, or drop the default.

Enforced by: `vue/no-define-model-default`, off by default.

## `watch(foo, ...)` with `foo` destructured from `defineProps()`

`warning`. A destructured prop passed straight to `watch` or a composable is a plain value, and the compiler warns. Pass a getter, `watch(() => foo, ...)`.

## `defineEmits(["click"])` on a component that wraps a native button

`warning`. A native event name in `emits` makes the listener hear only component-emitted `click`, no longer the native one. Name component events distinctly. Component events don't bubble, so share state between distant components through provide/inject or a store, not an event chain.

Enforced by: `vue/require-explicit-emits`, on as a warning in `flat/strongly-recommended`, for emits left undeclared.

## `<template><header /><main /></template>` with no `v-bind="$attrs"`

`warning`. Fallthrough attributes have no automatic target there, and Vue warns. Bind `$attrs` explicitly. The `attrs` object isn't reactive, so use a prop for a value you need to watch.

## `watch(state, cb, { deep: true })` on a large object

`warning`. A deep watch traverses every nested property, which is expensive on large structures. Watch a getter for the field you need, `watch(() => state.user.email, ...)`, or `deep: 1` on 3.5+.

## `watchEffect(async () => { await load(); use(state.filter) })`

`warning`. `watchEffect` tracks only what it reads before the first `await`, so `state.filter` never triggers it. Read the dependencies first, or use `watch` with an explicit source.

## `onWatcherCleanup(...)` after an `await`

`failure`. It must be called synchronously, so after an `await` there's no active watcher to attach to. Register it before the first `await`, or use the `onCleanup` callback argument, which has no such limit.

## `setTimeout(() => watch(source, cb))`, or a watcher created after an `await` in `setup()`

`warning`. A watcher created asynchronously isn't bound to the component and leaks unless stopped by hand. Create watchers synchronously in setup.

Enforced by: `vue/no-watch-after-await` and `vue/no-lifecycle-after-await`, on by default in `flat/essential`.

## Changing component state in `onUpdated`

`failure`. Mutating state in the updated hook likely triggers an infinite update loop. Derive the value with a computed, or react to the source with a watcher.

## `setInterval(...)` at the top level of `<script setup>` in an SSR app

`failure`. Setup runs on the server, where unmount hooks never run, so the timer stays around forever. Start side effects that need cleanup in `onMounted`.

## `window.innerWidth` or `document.title` read in setup during SSR

`failure`. Browser globals throw on the server. Read them in `onMounted`, which runs only in the browser.

## `<p><div>...</div></p>`, `Math.random()`, or a local date in SSR output

`warning`. The server HTML and the client render differ, which is a hydration mismatch. Fix the nesting, and render random or time-zone-dependent output on the client only, with `v-if` and `onMounted`.

## `export const user = ref(null)` at module scope in an SSR app

`failure`. Module instances are reused across server requests, so per-user state leaks to other users, cross-request state pollution. Create state per request, through the framework, a per-request app instance, or Pinia. In a client-only SPA a module-scope ref is one shared instance, which is fine.

## `useMouse()` called inside `setTimeout` or after an `await` in `setup()`

`warning`. Composables must be called synchronously in `<script setup>` or `setup()`. `<script setup>` is the one place they may follow an `await`.

## `const { name } = useUserStore()`

`warning`. Destructuring a Pinia store loses reactivity. Use `storeToRefs(store)` for state and getters, and destructure actions directly.

## A setup store that returns only some of its state

`failure`. A setup store must return every state property. Unreturned or readonly state breaks SSR, devtools, and plugins.

## `useOtherStore()` after an `await` inside a store

`warning`. In SSR, a `useStore()` call after an `await` can reach the wrong Pinia instance. Call every `useStore()` before the first `await`.

## Pinia state serialized into SSR HTML without escaping

`failure`. Unescaped state is an XSS hole. Serialize it with an escaping serializer such as `devalue`.
