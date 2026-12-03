# Practices

Contents: Effects (external sync only, events in handlers, dependencies, Effect Events, external stores), state (structure, derived values, resets, lazy init, where it lives), `use` and Actions, forms and inputs, rendering cost (memoization, the React Compiler, context, lists), component boundaries, and error boundaries.

## `useEffect` for a subscription, a timer, a browser API, a widget, or a connection

`info`. Effects synchronize with a system outside React and run only on the client. Put logic caused by a user's interaction, analytics on a click included, in the event handler, and keep in an Effect only what runs because the component appeared.

## `useEffect` re-running twice in development

`info`. Strict Mode mounts, cleans up, and mounts again in development to expose a missing cleanup. Fix the Effect so it survives a remount, and keep Strict Mode on rather than guarding the Effect with a ref.

## The dependency array

`info`. List every reactive value the Effect, memo, or callback reads, meaning props, state, and anything declared in the component body. React compares them with `Object.is`. The `set` function from `useState` and a `useRef` object are stable and may be left out, and a mutable value such as `ref.current` or `location.pathname` can't be a dependency. To drop one, prove it isn't reactive by moving it out of the component.

## `const onConnected = useEffectEvent(() => showToast(theme))`

`info`. On 19.2+, an Effect Event reads the latest props and state without making them dependencies. Call it only inside Effects, never in render. Leave it out of the dependency array, and don't use it to hide a dependency the Effect does depend on.

## `useSyncExternalStore(subscribe, getSnapshot)`

`info`. Subscribe to an external store with `useSyncExternalStore`, not an Effect that copies it into state. Prefer `useState` and `useReducer` when the data can live in React.

## `const [fullName, setFullName] = useState(first + " " + last)`

`info`. Don't store what you can compute from props or other state during render, and avoid state that contradicts, duplicates, or deeply nests other state. A prop meant only as a starting value is named `initial...` or `default...`.

## `<Profile key={userId} />`

`info`. A different `key` resets a component's state. Use it to reset state when an identity prop changes, in place of an Effect.

## `useState(() => parseStoredTodos())`

`info`. `useState(compute())` calls `compute()` on every render although only the first result is used. Pass the function itself for a non-trivial initial value.

## `const [draft, setDraft] = useState("")` in a parent only its child reads

`info`. Keep state in the component that uses it, and don't lift it further than needed, since a parent whose state changes on every keystroke re-renders its whole subtree. A component that wraps others takes them as `children`, which skips re-rendering them.

## `<Page user={user}>` passed through layers that never read `user`

`info`. Kit choice. Start by passing props, then extract components and pass JSX as `children`, and reach for context when distant parts of the tree need the same data. Two levels is the working threshold, and the test is whether a new reader needs several files to find where a prop comes from.

## `const data = use(dataPromise)`

`info`. On 19+, `use` reads a promise or a context, and isn't a Hook, so it can be called in loops and conditions. The promise must be cached so the same instance is reused across renders. A `<Suspense>` boundary shows while it's pending, and the nearest error boundary shows if it rejects.

## `<form action={saveAction}>` and `useActionState(reducer, initialState)`

`info`. On 19+, an Action handles a mutation through React. The form runs the function in a Transition, child controls read its pending state with `useFormStatus`, and React resets uncontrolled fields after it succeeds, a returned validation error included. `useActionState` returns `[state, dispatchAction, isPending]`, and its reducer gets the previous state first and the form data second. A throwing Action cancels the queued ones and shows the nearest error boundary.

## `useOptimistic(currentValue)`

`info`. On 19+, the optimistic value renders only while an Action is in progress, and the real value renders once it settles, with no manual rollback.

## `<input value={v} onChange={...} />` against `<input defaultValue={v} />`

`info`. A field is controlled, its value in state written by `onChange`, or uncontrolled, its value in the DOM. An input can't switch between them over its lifetime. With a form Action, inputs can stay uncontrolled.

## `useMemo`, `useCallback`, and `memo`

`info`. Memoize only when the value is a context value, a prop of a `memo` component, a hook dependency, or an expensive computation, about 1 ms or more. Memoization is a performance optimization, so a component that breaks without it has a bug to fix first.

## `useMemo` or `useCallback` added just in case

`info`. Kit choice. Remove memoization that meets none of the cases above, rather than memoizing everything, which the docs call harmless.

## React Compiler

`info`. The compiler is stable and optional, and it memoizes components and hooks that follow the Rules of React. In new code, rely on it and keep `useMemo` and `useCallback` for precise control. Leave existing `useMemo` and `useCallback` in place or test before removing them, since removing them can change the output, while `React.memo` can be removed. A component the lint rules flag is skipped by the compiler, and a `"use no memo"` comes out once its cause is fixed.

## A component `eslint-plugin-react-hooks` flags while the compiler runs

`warning`. Kit choice. Treat each Rules of React violation as a defect to fix, not as a skipped optimization to accept.

## A context read by components that need only part of it

`info`. Every consumer re-renders when the value changes, `memo` or not. To re-render only for part of it, split the component. Read the context in an outer component and pass the part to a memoized child as a prop.

## A list past about 200 visible rows

`info`. Kit choice. Virtualize it with `react-window` or `@tanstack/react-virtual`, or sooner for heavy rows. Profile the real interaction before changing the strategy.

## `useEffect(() => setB(f(a)), [a])` followed by an Effect on `b`

`info`. Each `set` in the chain re-renders the component and its children. Compute what you can during render, and update the rest together in the event handler.

## An image or embed without `width` and `height`

`info`. It shifts the layout when it loads. Above-the-fold content that renders only after client JavaScript delays the largest paint, so render it on the server where the framework allows.

## `function Dashboard()` rendering the header, the feed, and the settings form

`info`. A component should be concerned with one thing, and when it grows past that, decompose it into subcomponents. Split out a part whose state the parent doesn't need, and keep the state there.

## A header that updates on auth and a feed that updates on every keystroke, in one component

`info`. Kit choice. Split two concerns that re-render at different rates and memoize the slow one, merge two near-copies into one component with two configurations (`skills/kit-rules/reference/change.md` section 8), and don't split for reuse or an abstraction that doesn't exist yet.

## Error boundaries

`info`. Error boundaries are class components, and not every component needs its own. Wrap a `<form>` whose Action can throw, and a component whose `use(promise)` can reject.
