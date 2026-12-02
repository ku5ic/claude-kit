# Practices

## `<Page user={user}>` passed through layers that never read `user`

`info`. Kit choice. Start by passing props, then extract components and pass JSX as `children`, and reach for context when distant parts of the tree need the same data. Two levels is the working threshold, and the test is whether a new reader needs several files to find where a prop comes from.

## `useMemo` or `useCallback` added just in case

`info`. Kit choice. Remove memoization that meets none of the cases above, rather than memoizing everything, which the docs call harmless.

## A component `eslint-plugin-react-hooks` flags while the compiler runs

`warning`. Kit choice. Treat each Rules of React violation as a defect to fix, not as a skipped optimization to accept.

## A list past about 200 visible rows

`info`. Kit choice. Virtualize it with `react-window` or `@tanstack/react-virtual`, or sooner for heavy rows. Profile the real interaction before changing the strategy.

## A header that updates on auth and a feed that updates on every keystroke, in one component

`info`. Kit choice. Split two concerns that re-render at different rates and memoize the slow one, merge two near-copies into one component with two configurations (`skills/kit-rules/reference/change.md` section 8), and don't split for reuse or an abstraction that doesn't exist yet.
