# Upgrades

## 11 to 12

- Every package is ESM-only. A CommonJS app loads them through `require(esm)`. Jest loads them only on Node 24.9 or later, and Vitest is the default for ESM projects. The CLI's `new`, `generate`, and `upgrade` need Node 22.22.3, 24.15, or 26.
- Lifecycle hooks run by component hierarchy level, which can change init and shutdown order.
- A subclass with its own constructor no longer inherits `@Optional()`, and Nest throws `UnknownDependenciesException`.
- `@nestjs/config` validates with Standard Schema. Joi needs 18 or later, with its settings under `validationOptions.libraryOptions`.
- Terminus removes the old `HealthIndicator` API for `HealthIndicatorService`.
- 12.1 adds `app.useSecurityHeaders()`, which sets Helmet 8's defaults, and built-in CSRF protection from `Sec-Fetch-Site` and `Origin`.

## 10 to 11

- Node 20 or later. Express 5 and Fastify 5 are the adapters.
- Express 5 route paths name their wildcards, `/*splat` or `/{*splat}`, and use braces for optional parts. Regexp characters aren't supported.
- Fastify 5 allows only CORS-safelisted methods by default, so list `PUT`, `PATCH`, and `DELETE` in `methods`. The `(.*)` middleware path becomes a named wildcard such as `*splat`.
- `@nestjs/cache-manager` runs on Keyv. Cached data is `{ value, expires }`, and Redis goes through a `KeyvRedis` store.
- `Reflector.getAllAndOverride` returns `T | undefined`, and `getAllAndMerge` an object, not a one-element array.
- Shutdown hooks run in the reverse order of their init hooks.
- `@nestjs/config` 4 lets internal config win over the environment. `skipProcessEnv` stops `get()` reading `process.env`.
- Dynamic modules are matched by object reference, not a hash, so a test can see two instances.
