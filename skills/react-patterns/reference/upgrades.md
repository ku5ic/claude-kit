# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 19.3 | Strict Mode double-invokes Effects during hydration too | Give every Effect a cleanup that undoes its setup, so a hydrated tree survives the extra cycle |
| 19.2 | `useEffectEvent` reads the latest props and state from inside an Effect without making them dependencies | It in place of suppressing `exhaustive-deps` for logic that shouldn't re-run the Effect (`practices.md`) |
| 19.2 | `<Activity mode="hidden">` keeps a subtree's state while it's hidden | It in place of unmounting a tab or panel whose state must survive |
| 19.0 | `react-server-dom-*` before 19.0.9, 19.1.10, 19.2.9, and 19.3.1 has two unauthenticated remote code execution flaws, CVE-2025-55182 and CVE-2026-126187, and several denial-of-service ones. The 2025 fixes, 19.0.4 to 19.2.4, don't cover the second | At least 19.0.9, 19.1.10, 19.2.9, or 19.3.1 in any app that uses React Server Components, or the framework release that bundles it |
| 19.0 | `ReactDOM.render`, `ReactDOM.hydrate`, `unmountComponentAtNode`, and `findDOMNode` are removed | `createRoot`, `hydrateRoot`, `root.unmount()`, and DOM refs |
| 19.0 | `propTypes` checks are ignored, `defaultProps` on function components, legacy context, string refs, and `React.createFactory` are removed | TypeScript, default parameters, `contextType` or `createContext`, and ref callbacks |
| 19.0 | `react-dom/test-utils` is removed except `act`, which moved to `react`, and `react-test-renderer` is deprecated | `import { act } from "react"`, and React Testing Library |
| 19.0 | `ref` is a prop on function components, and a ref callback may return a cleanup | Take `ref` as a prop in place of `forwardRef`; with TypeScript, give a ref callback a block body, not an implicit return |
| 19.0 | `<Context>` renders as a provider | `<ThemeContext value={theme}>` in place of `<ThemeContext.Provider>` |
| 19.0 | Render errors are no longer re-thrown; uncaught ones go to `window.reportError`, caught ones to `console.error` | `onUncaughtError` and `onCaughtError` on `createRoot` for error reporting |
| 19.0 | `useFormState` is renamed `useActionState` | `useActionState`, whose reducer takes the previous state first |
| 19.0 | `javascript:` URLs in `src` and `href` are an error | Remove `javascript:` URLs |
| 19.0 | Types: `useRef` needs an argument, the global `JSX` namespace and `ReactChild`, `ReactFragment`, and `VFC` are removed | `useRef(undefined)` or an initial value, and `React.JSX`; run `types-react-codemod preset-19` |
| 19.0 | Actions, `use`, `useActionState`, `useFormStatus`, and `useOptimistic` | These APIs only on 19+; below 19, `onSubmit` and `useState` |
| 18.3 | React 18.3 warns on every API React 19 removes | Upgrade to 18.3 and clear its warnings before moving to 19 |
| Compiler 1.0 | React Compiler is stable and supports React 17 and later; on 17 and 18 it needs `target` and the `react-compiler-runtime` package | Pin its exact version without good test coverage, and set `target` below React 19 |
