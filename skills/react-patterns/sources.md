# react-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- React docs: https://react.dev/
- React versions: https://react.dev/versions
- Rules of React: https://react.dev/reference/rules
- React changelog: https://github.com/facebook/react/blob/main/CHANGELOG.md
- React blog: https://react.dev/blog

### Version notes

Checked: 2026-12-20 against https://react.dev/versions, https://registry.npmjs.org/react, https://github.com/facebook/react/blob/main/CHANGELOG.md, and the posts at https://react.dev/blog/2026/09/09/react-19-3, https://react.dev/blog/2025/10/01/react-19-2, https://react.dev/blog/2024/12/05/react-19

- 19.3 (2026-09-09, latest 19.3.1 on 2026-10-14): `<ViewTransition>` and Fragment refs stable, `browser()`, Trusted Types, Strict Mode Effects during hydration. 19.2.x, 19.1.x, and 19.0.x take security backports, the latest for CVE-2026-126187 on 2026-10-14.
- 19.2 (2025-10-01): `<Activity>`, `useEffectEvent`, `cacheSignal`, partial pre-rendering; eslint-plugin-react-hooks 6 with flat config.
- 19.0 (2024-12-05): Actions, `use`, `useActionState`, `useFormStatus`, `useOptimistic`; the legacy APIs removed. React Compiler 1.0 followed on 2025-10-07.

### Claims

- 19.3.1 latest: https://registry.npmjs.org/react-dom/latest
- Row gating by the installed version, Server Components left to the framework: kit choice, 909e23e9

## reference/upgrades.md

### Claims

- 19.3 Strict Mode Effects during hydration: https://react.dev/blog/2026/09/09/react-19-3
- 19.2 `useEffectEvent` and `<Activity>`: https://react.dev/blog/2025/10/01/react-19-2, https://react.dev/reference/react/useEffectEvent, https://react.dev/reference/react/Activity
- RSC security fixes: https://github.com/facebook/react/security/advisories/GHSA-xqc2-xf4c-x3h3, https://github.com/facebook/react/security/advisories/GHSA-h3gv-c5rc-p453, https://react.dev/blog/2025/12/03/critical-security-vulnerability-in-react-server-components, https://react.dev/blog/2025/12/11/denial-of-service-and-source-code-exposure-in-react-server-components
- 19.0 removals, replacements, `act`, `react-test-renderer`, types: https://react.dev/blog/2024/04/25/react-19-upgrade-guide
- 19.0 `ref` as a prop, ref cleanup, `<Context>` provider, error reporting, `useActionState`, the 19-only APIs: https://react.dev/blog/2024/12/05/react-19, https://github.com/facebook/react/blob/main/CHANGELOG.md
- 18.3 warnings: https://github.com/facebook/react/blob/main/CHANGELOG.md
- Compiler 1.0 and React 17 and 18 targets: https://react.dev/blog/2025/10/07/react-compiler-1, https://react.dev/reference/react-compiler/target

## reference/anti-patterns.md

### Claims

- Rules of Hooks: https://react.dev/reference/rules/rules-of-hooks. `rules-of-hooks` and the other `react-hooks` rules on by default: https://react.dev/reference/eslint-plugin-react-hooks, https://raw.githubusercontent.com/facebook/react/main/packages/eslint-plugin-react-hooks/src/index.ts
- Suppressed dependencies, the compilation-error rule: https://react.dev/learn/removing-effect-dependencies, https://react.dev/learn/lifecycle-of-reactive-effects
- Object dependencies: https://react.dev/reference/react/useEffect
- Mirrored and derived state, the `initial` prefix: https://react.dev/learn/you-might-not-need-an-effect, https://react.dev/learn/choosing-the-state-structure. `set-state-in-effect`: https://react.dev/reference/eslint-plugin-react-hooks/lints/set-state-in-effect
- Cleanup and Strict Mode: https://react.dev/reference/react/useEffect, https://react.dev/reference/react/StrictMode
- Fetch races and data libraries: https://react.dev/learn/you-might-not-need-an-effect, https://react.dev/reference/react/useEffect
- Refs during render: https://react.dev/reference/react/useRef. `react-hooks/refs`: https://react.dev/reference/eslint-plugin-react-hooks/lints/refs
- `useLayoutEffect`: https://react.dev/reference/react/useLayoutEffect
- Mutation: https://react.dev/reference/react/useState, https://react.dev/learn/updating-arrays-in-state, https://react.dev/reference/rules/components-and-hooks-must-be-pure. `immutability`: https://react.dev/reference/eslint-plugin-react-hooks/lints/immutability
- State snapshots and updaters: https://react.dev/learn/state-as-a-snapshot, https://react.dev/learn/queueing-a-series-of-state-updates
- Handlers called in render, setting state in render: https://react.dev/reference/react/useState
- Keys: https://react.dev/learn/rendering-lists, https://react.dev/reference/react/useId. `no-array-index-key`: https://github.com/jsx-eslint/eslint-plugin-react/blob/master/docs/rules/no-array-index-key.md
- `&&` with numbers: https://react.dev/learn/conditional-rendering. `jsx-no-leaked-render`: https://github.com/jsx-eslint/eslint-plugin-react/blob/master/docs/rules/jsx-no-leaked-render.md
- `||` against `??`: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Nullish_coalescing
- Nested component definitions: https://react.dev/learn/preserving-and-resetting-state, https://react.dev/learn/your-first-component. `static-components`: https://react.dev/reference/eslint-plugin-react-hooks/lints/static-components
- Components called as functions, hooks as values: https://react.dev/reference/rules/react-calls-components-and-hooks
- Hydration mismatches: https://react.dev/reference/react-dom/client/hydrateRoot
- `memo` and props built in render, custom comparers: https://react.dev/reference/react/memo. `jsx-no-bind`: https://github.com/jsx-eslint/eslint-plugin-react/blob/master/docs/rules/jsx-no-bind.md
- Context value identity: https://react.dev/reference/react/useContext. `jsx-no-constructed-context-values`: https://github.com/jsx-eslint/eslint-plugin-react/blob/master/docs/rules/jsx-no-constructed-context-values.md
- `use` with uncached promises, in `try`/`catch`, and `promise.status`: https://react.dev/reference/react/use, https://react.dev/blog/2024/12/05/react-19
- What error boundaries don't catch: https://react.dev/reference/react/Component
- `useFormStatus` in the form's own component: https://react.dev/reference/react-dom/hooks/useFormStatus
- `useOptimistic` outside an Action: https://react.dev/reference/react/useOptimistic
- State after `await` in a Transition: https://react.dev/reference/react/useTransition
- `getSnapshot` and `subscribe`: https://react.dev/reference/react/useSyncExternalStore
- `useDeferredValue` objects: https://react.dev/reference/react/useDeferredValue
- Controlled inputs: https://react.dev/reference/react-dom/components/input
- `dangerouslySetInnerHTML`: https://react.dev/reference/react-dom/components/common. `no-danger`: https://github.com/jsx-eslint/eslint-plugin-react/blob/master/docs/rules/no-danger.md

## reference/practices.md

### Claims

- Effects for external systems, events in handlers: https://react.dev/learn/you-might-not-need-an-effect, https://react.dev/reference/react/useEffect
- Strict Mode remounting, keeping it on: https://react.dev/learn/synchronizing-with-effects
- Dependencies, stable values, mutable values: https://react.dev/learn/lifecycle-of-reactive-effects, https://react.dev/learn/removing-effect-dependencies
- `useEffectEvent`: https://react.dev/reference/react/useEffectEvent
- `useSyncExternalStore` over an Effect: https://react.dev/learn/you-might-not-need-an-effect, https://react.dev/reference/react/useSyncExternalStore
- State structure, `initial` props: https://react.dev/learn/choosing-the-state-structure
- Reset with `key`: https://react.dev/reference/react/useState, https://react.dev/learn/you-might-not-need-an-effect
- Lazy initializers: https://react.dev/reference/react/useState
- State placed low, `children`: https://react.dev/reference/react/useCallback
- Props, `children`, then context: https://react.dev/learn/passing-data-deeply-with-context. Two levels: kit choice, 9786c284
- `use`: https://react.dev/reference/react/use
- Actions, `useActionState`, form resets: https://react.dev/reference/react-dom/components/form, https://react.dev/reference/react/useActionState, https://react.dev/reference/react-dom/hooks/useFormStatus
- `useOptimistic`: https://react.dev/reference/react/useOptimistic
- Controlled and uncontrolled: https://react.dev/reference/react-dom/components/input, https://react.dev/reference/react-dom/components/form
- When to memoize: https://react.dev/reference/react/useMemo, https://react.dev/reference/react/useCallback, https://react.dev/reference/react/memo. Removing just-in-case memoization: kit choice, 909e23e9
- React Compiler: https://react.dev/learn/react-compiler/introduction, https://react.dev/learn/react-compiler/installation, https://react.dev/learn/react-compiler/debugging, https://react.dev/reference/react/memo. Violations as defects: kit choice, 909e23e9
- Partial context reads: https://react.dev/reference/react/useContext, https://react.dev/reference/react/memo
- Virtualizing past 200 rows: kit choice, 9786c284
- Effect chains: https://react.dev/learn/you-might-not-need-an-effect
- Images without dimensions, client-only content and LCP: https://web.dev/articles/optimize-cls, https://web.dev/articles/optimize-lcp
- One concern per component: https://react.dev/learn/thinking-in-react. Splitting by cadence, merging near-copies, no speculative splits: kit choice, 909e23e9
- Error boundaries as classes, granularity, forms and `use`: https://react.dev/reference/react/Component, https://react.dev/reference/react-dom/components/form, https://react.dev/reference/react/use

## reference/tooling.md

### Claims

- eslint-plugin-react-hooks 7.1.1 and its `recommended` rules: https://registry.npmjs.org/eslint-plugin-react-hooks/latest, https://raw.githubusercontent.com/facebook/react/main/packages/eslint-plugin-react-hooks/CHANGELOG.md, https://raw.githubusercontent.com/facebook/react/main/packages/eslint-plugin-react-hooks/src/index.ts
- eslint-plugin-react 7.37.5, its `recommended` and peer range: https://registry.npmjs.org/eslint-plugin-react/latest, https://raw.githubusercontent.com/jsx-eslint/eslint-plugin-react/master/index.js
- React Compiler 1.0.0, skipping, Babel order: https://react.dev/learn/react-compiler/installation, https://react.dev/learn/react-compiler/debugging
