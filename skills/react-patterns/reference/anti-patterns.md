# Anti-patterns

Severity levels: the report-format skill.

Contents: hooks and effects (rules of hooks, dependencies, derived state, cleanup, races, refs, layout effects), state (mutation, stale snapshots, setting state in render), rendering (keys, `&&`, `||`, nested components, components called as functions, hydration), memoization and context, React 19 APIs (`use`, Actions, `useFormStatus`, `useOptimistic`, transitions), external stores and inputs, and unsafe HTML.

## `useEffect(() => { ... }, [options])` where `options` is an object built during render

`warning`. A new object each render makes the Effect re-synchronize after every render. Create the object inside the Effect, or depend on its primitive fields.

## `useEffect(() => { const id = setInterval(tick, 1000) }, [])` with no cleanup

`failure`. A subscription, timer, listener, or connection with no cleanup leaks, and Strict Mode's extra setup and cleanup cycle in development doubles it. Return a cleanup that undoes the setup.

## `useEffect(() => { fetch(url).then((r) => r.json()).then(setData) }, [url])`

`warning`. Responses can arrive out of order, so a stale one can overwrite a fresh one, a race condition. Ignore stale responses with a flag the cleanup sets, or use the framework's data fetching or a library such as TanStack Query or SWR.

## `useLayoutEffect` for work that doesn't measure layout

`warning`. It blocks the browser from repainting, and a state update in it flushes every remaining Effect at once. Use `useEffect` unless the Effect measures layout before paint.

## `setCount(count + 1); setCount(count + 1)`

`warning`. A state variable keeps its value for the whole render, so both calls set the same number, and code after `setCount` still reads the old value. Pass an updater, `setCount((c) => c + 1)`.

## `onClick={handleClick()}`

`failure`. It calls the handler during render, and a handler that sets state re-renders in a loop until React stops it. Pass the function, `onClick={handleClick}`.

## `key={index}` on a list that reorders, filters, or inserts

`failure`. Index keys attach state to the wrong item after the order changes. Key each item by a stable id from the data. An index is acceptable only for a list that never reorders.

Enforced by: `react/no-array-index-key`, off by default.

## `key={Math.random()}` or `key={useId()}`

`failure`. A key generated during render changes every render, so React recreates every item and its DOM and loses input inside them. Use an id from the data.

## `{items.length && <List items={items} />}`

`warning`. When the left side is `0`, React renders `0`. Make it a boolean, `items.length > 0 && ...`, or use a ternary.

Enforced by: `react/jsx-no-leaked-render`, off by default.

## `{label || <Fallback />}`

`warning`. `||` also replaces `0`, `""`, and `false`, so a real empty or zero label shows the fallback. Use `??` to fall back only on `null` and `undefined`.

## `{Article()}` or `<Button useData={useData} />`

`warning`. Components belong in JSX, not called as functions, and hooks are called inside components or hooks, never passed around as values or wrapped in higher-order hooks. Either breaks the Rules of Hooks and stops the compiler from optimizing.

## `typeof window !== "undefined"` in rendering logic

`warning`. Server and client render different output, so hydration fails, and a mismatch can attach event handlers to the wrong elements. Render the same output on both, and move browser-only values into an Effect.

## `<MemoizedChild config={{ ... }} onSelect={() => select(id)} />`

`warning`. `memo` compares props with `Object.is`, so an object, array, or function built during render makes it useless. Hoist the value to module scope, wrap it in `useMemo` or `useCallback`, or drop the `memo`.

Enforced by: `react/jsx-no-bind`, off by default, reports functions only.

## A custom `arePropsEqual` that skips a function prop

`failure`. Returning `true` while `onClick` changed keeps the component on props and state from an earlier render. Compare every prop, functions included, and avoid deep equality, which can be very slow.

## `<AuthContext value={{ user, login }}>`

`warning`. A new object every render re-renders every consumer, and `memo` doesn't stop it. Wrap the function in `useCallback` and the object in `useMemo`, unless the React Compiler memoizes the component.

Enforced by: `react/jsx-no-constructed-context-values`, off by default.

## `use(fetchUser(id))` with the promise created in render

`failure`. A promise created during render is new every render, so the Suspense fallback shows again and again. Create the promise outside render, in a Server Component or a cache, and pass it down.

## `use(promise)` inside `try`/`catch`, or a branch on `promise.status`

`warning`. `use` can't be called in a `try`/`catch` block, and reading `promise.status` or `promise.value` bypasses it. Wrap the component in an error boundary for a rejected promise.

## An error boundary expected to catch an event handler's error

`warning`. Error boundaries don't catch errors in event handlers, asynchronous code such as `setTimeout`, server rendering, or the boundary itself. An error inside `startTransition` from `useTransition` is the exception. Catch those errors where they're thrown.

## `useFormStatus()` in the component that renders the `<form>`

`failure`. It reads only a parent `<form>`, so `pending` is never `true` there. Call it in a component rendered inside the form.

## `setOptimistic(value)` outside an Action

`warning`. React warns, and the optimistic state appears briefly and reverts at once. Call it inside an Action or a `startTransition`.

## `startTransition(async () => { await save(); setDone(true) })`

`warning`. A state update after an `await` isn't part of the Transition. Wrap it in another `startTransition`.

## `getSnapshot: () => ({ todos: store.todos })` for `useSyncExternalStore`

`failure`. A snapshot that's a new object each call loops forever. Return an immutable snapshot, or a cached one, and declare `subscribe` outside the component so React doesn't re-subscribe every render.

## `useDeferredValue({ query })`

`warning`. A new object each render differs every time, causing unnecessary background re-renders. Pass a primitive or an object created outside render, and wrap the slow child in `memo`.

## `<input value={name} />` with no `onChange`, or `value={undefined}`

`warning`. A `value` with no `onChange` can't be typed into, and `undefined` or `null` switches the input between controlled and uncontrolled, which an input can't do over its lifetime. Add `onChange`, use `value={name ?? ""}`, and read `checked` for checkboxes.

## `dangerouslySetInnerHTML={{ __html: userInput }}`

`failure`. Unsanitized HTML is an XSS hole. Render the value as text, or pass only trusted, sanitized markup. The rest of the client-side XSS surface is in security-patterns `reference/anti-patterns.md`.

Enforced by: `react/no-danger`, off by default.
