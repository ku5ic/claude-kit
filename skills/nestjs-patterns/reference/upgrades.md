# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 12.7.3 | On Fastify, a one-argument async function passed to `enableCors()` throws `TypeError` at startup; before, it fell back to the `@fastify/cors` defaults | `enableCors({ delegator: async (req) => ... })` |
| 12.7 | `FileTypeValidator` with no `fileType` rejects every file. Before, it accepted every file | Pass `fileType`, and check older apps for a validator without one |
| 12.7 | A guard whose `Observable` completes without a value denies access, not `EmptyError` | Emit `true` or `false` explicitly |
| 12.7, 11.2.13 | `ParseArrayPipe({ items: String })` rejects an array or object item instead of joining it into a string | Expect 400 for nested input |
| 12.7 | A multipart field name nests at most 5 levels, was 32 | `limits.fieldNestingDepth` for a form that nests deeper |
| 12.7 | `ParseFilePipe` hands its validators the files of `FileFieldsInterceptor()` one at a time | Check each file's `fieldname` in a custom validator |
| 12.7 | A value passed to `MiddlewareConsumer.apply()` that isn't a class or function fails startup. Before, it was dropped | Pass the class, not an instance or a `{ default }` import |
| 12.6.3 | On Express, which matches paths in any case, `GET /users` and `GET /Users` are the same route, so `duplicate: 'error'` aborts bootstrap | Remove the case-only duplicate |
| 12.6.1 | Since `@fastify/middie` 9.3.7, the Fastify adapter needs Node 20.19 or 22.12 and later. 11.2.12 has the same requirement | Upgrade Node first |
| 12.6 | A method that overrides a `@Res({ passthrough: true })` handler with a plain `@Res()` no longer inherits `passthrough` | Repeat `passthrough: true` on the override |
| 12.5 | `WsAdapter` caps a client message at `maxPayload`, 1 MB by default, was 100 MB. Express and Node multipart requests default to at most 1000 parts | Raise the limit only for a gateway or route that needs it |
| 12.5 | An `@Optional()` dependency that exists but fails to build at request time fails its consumer | Fix the dependency's construction |
| 12.5, 11.2.10 | Fix advisories, among them a multipart many-fields crash on Express and Node (GHSA-c8fr-c7pf-58pf) and Fastify middleware bypasses in 12.0.2, 12.1.3, and 12.4.1 (GHSA-9c5c-9qcx-q35q, GHSA-c987-fv5x-hmpg, GHSA-fvjq-6m4v-mw3m) | 12.5 or later, or 11.2.10 or later |
| 12.5, 12.2 | `@nestjs/core` and the platform packages pass each other new route matching, so they move together | Upgrade every `@nestjs/*` package in one change |
| 12.2 | `ValidationPipe` sets `validationError.target: false` unless the options set it | Pass `validationError.target: true` for an `exceptionFactory` that reads `error.target` |
| 12.2 | Arrays and primitives sent for a validated class are rejected with 400 | Validate arrays with `ParseArrayPipe` |
| 12.2 | `FileTypeValidator` matches a string `fileType` up to the end of the name, so `font/woff` no longer accepts `font/woff2` | List each accepted type |
| 12.2 | On TCP, Redis, NATS, MQTT, and RabbitMQ, an `@EventPattern()` handler that replies to `ClientProxy#send()` logs a deprecation warning, and the next major stops the reply | `@MessagePattern()` for request-response |
| 12.1.3 | `useSecurityHeaders()` turns off Express's `x-powered-by` | Drop a separate `app.disable('x-powered-by')` |
| 12.1 | `app.useSecurityHeaders()` sets Helmet 8's defaults, and `app.enableCsrfProtection()` checks `Sec-Fetch-Site` and `Origin`. Both are opt-in | Call them in place of Helmet and a token package |
| 12.1 | A subclass that doesn't redeclare its constructor inherits the parent's `@Optional()` parameters again | A subclass with its own constructor repeats `@Optional()` |
| 12.0.2 | An `Error` with a `statusCode` property is no longer treated as an HTTP error | Throw an `HttpException` |
| 12.0 | Every package is ESM-only. A CommonJS app loads them through `require(esm)`, and Jest loads them only on Node 24.9 or later | Vitest, the default for ESM projects, or Node 24.9 for Jest |
| 12.0 | The CLI's `new`, `generate`, and `upgrade` need Node 22.22.3, 24.15, or 26, and `@nestjs/schematics` 12 needs TypeScript 6 | Upgrade Node and TypeScript before the CLI |
| 12.0 | New projects lint with oxlint | tooling.md |
| 12.0 | Lifecycle hooks run by component hierarchy level, which can change init and shutdown order | Don't rely on the old order between sibling modules |
| 12.0 | A subclass with its own constructor no longer inherits `@Optional()`, and Nest throws `UnknownDependenciesException` | Repeat `@Optional()` in the subclass |
| 12.0 | `@nestjs/config` validates with Standard Schema | Joi 18 or later, with its settings under `validationOptions.libraryOptions` |
| 12.0 | Terminus removes `HealthIndicator` and `HealthCheckError`, and a throw inside an indicator no longer answers 503 | `HealthIndicatorService`, returning `down` for a 503 |
| `@nestjs/config` 12.1 | A variable a `validationSchema` declares and removes is no longer merged back, and with `skipProcessEnv: true` undeclared variables from `process.env` aren't served | Declare every variable the app reads |
| `@nestjs/config` 12.0 | An object schema such as Zod's `z.object()` no longer drops undeclared variables, which stay reachable through `process.env` and `ConfigService` | Don't rely on the schema to hide a variable |
| `@nestjs/terminus` 12.2 | `HttpHealthIndicator` is deprecated | `FetchHealthIndicator` |
| `@nestjs/throttler` 6.7 | IPv6 addresses are masked to a `/64` before they're used as the tracker, so stored counters reset once on upgrade | Expect one reset |
| 11.0 | Node 20 or later. Express 5 and Fastify 5 are the adapters | Upgrade Node first |
| 11.0 | Express 5 route paths name their wildcards and use braces for optional parts. Regexp characters aren't supported | `/*splat` or `/{*splat}` |
| 11.0 | Fastify 5 allows only CORS-safelisted methods by default, and the `(.*)` middleware path is gone | List `PUT`, `PATCH`, and `DELETE` in `methods`; `*splat` for middleware |
| 11.0 | `@nestjs/cache-manager` runs on Keyv. Cached data is `{ value, expires }` | A `KeyvRedis` store for Redis |
| 11.0 | `Reflector.getAllAndOverride` returns `T \| undefined`, and `getAllAndMerge` an object, not a one-element array | Handle `undefined`, and read the object |
| 11.0 | Shutdown hooks run in the reverse order of their init hooks | Don't rely on the old order |
| 11.0 | `@nestjs/config` 4 lets internal config win over the environment | `skipProcessEnv` to stop `get()` reading `process.env` |
| 11.0 | Dynamic modules are matched by object reference, not a hash, so a test can see two instances | `Test.createTestingModule(..., { moduleIdGeneratorAlgorithm: 'deep-hash' })` for the old matching |
