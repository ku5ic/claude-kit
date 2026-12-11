# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| eslint-plugin-react-hooks 7.1 | `recommended`: `rules-of-hooks`, `set-state-in-effect`, `set-state-in-render`, `immutability`, `refs`, `purity`, `globals`, `static-components`, `error-boundaries`, `use-memo`, `preserve-manual-memoization`, and the other compiler rules as errors; `exhaustive-deps` as a warning | None; the compiler rules are on in `recommended` from 7.0 | `eslint .` with `reactHooks.configs.flat.recommended` in `eslint.config.js` |
| eslint-plugin-react 7.37, for ESLint up to 9.7 | `recommended`: `jsx-key`, `no-danger-with-children`, `no-direct-mutation-state`, `no-find-dom-node`, `no-string-refs`, `no-unknown-property`, and others; `jsx-runtime` turns off `react-in-jsx-scope` | `no-array-index-key`, `jsx-no-leaked-render`, `no-danger`, `jsx-no-constructed-context-values`, `jsx-no-bind` | `eslint .` |
| React Compiler 1.0 | No lint rules of its own; it skips a component it can't compile safely | None | `babel-plugin-react-compiler`, first in the Babel pipeline, or the build tool's integration |
