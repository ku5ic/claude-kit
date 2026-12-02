# Practices

## `reactive({ ... })` for one long-lived object

`info`. Kit choice. Use `reactive` over `ref` only for one object that lives as long as the component, has many properties, and is mutated in place. Use `ref` when a consumer destructures it or a top-level property is a primitive.

## `<script setup lang="ts">` for a new SFC

`info`. Kit choice. A new single-file component uses `<script setup>`, not `defineComponent({ setup })`. Its code runs once per component instance. The Options API isn't deprecated, so existing Options API code stays valid.

## `defineProps<{ id: string; count?: number }>()`

`info`. Kit choice. In a TypeScript project, use the type-only form, and the runtime form, `defineProps({ id: { type: String, required: true } })`, when a prop needs a validator. One component can't use both, and the argument can't reference variables declared in `<script setup>`.

## Props for data local to one component tree

`info`. Kit choice. Keep data that one component tree uses in props, and use provide and inject for cross-cutting values such as theme, locale, or the current user.

## A composable before a Pinia store

`info`. Kit choice. Reach for a composable first for shared logic, and a Pinia store only for state several distant consumers read or mutate.
