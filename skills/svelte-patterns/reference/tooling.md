# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| eslint-plugin-svelte 3.24 | `recommended`: 37 rules, among them `no-at-html-tags`, `require-each-key`, `valid-each-key`, `prefer-writable-derived`, `prefer-svelte-reactivity`, `no-dom-manipulating`, `no-unused-svelte-ignore` | `valid-compile`, to report compiler warnings | `eslint .` with `svelte.configs.recommended` in `eslint.config.js` |
| svelte-check 4.7 | Every compiler warning, accessibility hints, unused CSS, and TypeScript errors | `--fail-on-warnings` | `svelte-check`, or `sv check` |
| prettier-plugin-svelte 4.2 | Formatting only | None | `prettier --check .` |
