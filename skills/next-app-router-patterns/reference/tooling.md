# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| eslint-config-next 16.4 | `core-web-vitals`: `@next/eslint-plugin-next` `recommended`, with `no-html-link-for-pages` and `no-sync-scripts` as errors and `no-img-element`, `no-async-client-component`, and `google-font-display` as warnings, plus eslint-plugin-react, eslint-plugin-react-hooks, and jsx-a11y rules | `eslint-config-next/typescript` for TypeScript | `eslint .` with a flat `eslint.config.mjs` |
| `next build` | Fails on client hooks or `next/headers` in the wrong layer, `server-only` in a client file, non-async `"use server"` exports, inline Server Functions in a Client Component, segment config with Cache Components, a slot without `default.js`, and `ssr: false` in a Server Component | None | `next build`, with `--debug-prerender` for prerender stack traces |
| TypeScript | `next build` runs the project's `tsc` over the whole tsconfig; the Next.js TypeScript plugin adds editor-only checks | `typedRoutes` for typed `next/link` hrefs | `next typegen && tsc --noEmit` in CI |
| `next analyze`, @next/bundle-analyzer 16.4 | Nothing until run | None | `npx next analyze` under Turbopack; `ANALYZE=true` with `withBundleAnalyzer` under webpack |
