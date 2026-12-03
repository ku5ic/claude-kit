# Anti-patterns

Severity levels: the report-format skill.

Contents: security (CORS, CSRF, headers, serialization, secrets, rate limits, uploads), validation, responses and routes, providers and scopes, global enhancers, and shutdown.

## `app.enableCors({ origin: true, credentials: true })`

`failure`. `origin: true` reflects the caller's origin, so any site can send authenticated requests and read the responses. The docs say never to combine them. With no `origin` set, every adapter answers `Access-Control-Allow-Origin: *`.

## `return this.users.findOne(id)` for an entity with a `password` field

`failure`. Mark the field `@Exclude()` and return a class instance through `ClassSerializerInterceptor`.

## `app.use(session(...))` with no `app.enableCsrfProtection()`

`warning`. On 12.1, call `app.enableCsrfProtection()`, which needs no package, before `app.init()` or `app.listen()`. Token packages such as `csrf-csrf` need session or cookie middleware first. Origins CORS allows aren't trusted for CSRF, and `GET`, `HEAD`, and `OPTIONS` are never checked, so their handlers must not change state.

## `app.useSecurityHeaders()` after other `app.use()` calls, or missing

`warning`. Call `app.useSecurityHeaders()` (12.1) right after `NestFactory.create()`, since middleware registered with `app.use()` before it runs first; calling it after `init()` or twice throws. Helmet likewise goes before any other `app.use()` call.

## `'unsafe-inline'` in `script-src`

`warning`. It gives up most of the protection CSP offers against XSS.

## `ValidationPipe` without `whitelist`

`warning`. Properties without a validation decorator reach the handler. `forbidNonWhitelisted` rejects them instead.

Enforced by: `@darraghor/eslint-plugin-nestjs-typed` `all-properties-are-whitelisted`, on in `flatRecommended`, for DTO properties with no decorator.

## `import type { CreateUserDto }` for a body, query, or param

`failure`. Type-only imports are erased at runtime, so `ValidationPipe` has no class to validate against; a DTO declared as an interface reaches the pipe as `Object`. Import the DTO class as a value.

## `@IsOptional()` on a field that mustn't be `null`

`warning`. `@IsOptional()` skips the other validators for `null` as well as `undefined`, so `{"title": null}` can reach the database. Use `@ValidateIf((_, value) => value !== undefined)`. `PartialType()` does the same unless passed `{ skipNullProperties: false }`.

## `@Body() users: CreateUserDto[]`

`warning`. TypeScript emits no metadata for generic types such as arrays, so the elements aren't validated. Use `new ParseArrayPipe({ items: CreateUserDto })`.

## `return { user: new UserEntity() }` through `ClassSerializerInterceptor`

`warning`. `@Exclude` and `@Expose` apply only to a returned class instance, so a plain object wrapping one isn't serialized correctly.

## `@Res()` without `passthrough: true`

`warning`. It puts the handler in library-specific mode. The handler must send the response or the request hangs, and interceptors, `@HttpCode()`, and `@Header()` stop working.

## `@Get(':id')` declared before `@Get('search')`

`warning`. Declare routes with parameters after any static paths. A pipe such as `ParseIntPipe` doesn't help, since routing picks the handler before any pipe runs.

## `forRoutes('cats')` expected to match the same subpaths on every adapter

`warning`. A plain string path matches subpaths differently across adapters. Put the slash inside the optional wildcard to match `/cats` and its subpaths everywhere.

## `@Injectable({ scope: Scope.REQUEST })` deep in a chain

`warning`. Every class that injects it becomes request-scoped, and request scope costs latency. Keep the default singleton scope unless a provider must be per request.

## `PassportStrategy` or an `@Cron()` class injecting a `Scope.REQUEST` provider

`warning`. Some providers must act as singletons and must not use request-scoped providers.

## `onModuleInit()` in a request-scoped class

`warning`. Lifecycle hooks aren't triggered for request-scoped classes.

## `moduleRef.get()` for a scoped provider

`warning`. `get()` retrieves only static instances. Use `resolve()` for a transient or request-scoped provider, including one that's request-scoped through its dependencies.

## `forwardRef` to paper over a dependency cycle

`info`. The docs say avoid cycles, and the instantiation order is indeterminate. A cycle with a request-scoped provider can inject `undefined`.

## `import { CatsService } from './cats'` through a barrel file

`warning`. Barrel files for module and provider classes cause circular dependencies.

## A global pipe, guard, or filter that needs dependencies, registered with `useGlobalPipes()`

`warning`. It can't inject them, and in a hybrid app it doesn't reach the connected microservices. Register it as the `APP_PIPE`, `APP_GUARD`, or `APP_FILTER` provider.

## An authentication guard registered with `app.useGlobalGuards()`

`warning`. Nest runs guards added that way after every `APP_GUARD`, so they come after the authorization guard, which then treats signed-in users as guests. Register it with `APP_GUARD`.

## `ThrottlerGuard` as `APP_GUARD` for WebSockets

`warning`. The WebSocket throttler must not be registered with `APP_GUARD` or `app.useGlobalGuards()`.

## `ThrottlerGuard` behind a proxy that isn't trusted

`warning`. `request.ip` is then the proxy's address, and the throttler counts every client behind it as one. Trust the proxy on the adapter. On Fastify and the Node adapter, a number passed as `trustProxy` trusts no proxy at all.

## `@Catch()` declared after a filter for a specific exception

`warning`. When combining a catch-everything filter with one bound to a specific type, declare the catch-everything filter first, so the specific one still handles its type.

## `new HttpExceptionFilter()` for a filter extending `BaseExceptionFilter`

`warning`. Method- and controller-scoped filters that extend `BaseExceptionFilter` must not be instantiated with `new`. Bind them by class.

## `FileInterceptor('file')` with no size limit

`warning`. Multer doesn't limit upload size by default. Use `ParseFilePipe` with `MaxFileSizeValidator`, or Multer's `limits.fileSize`.

Enforced by: `@darraghor/eslint-plugin-nestjs-typed` `uploaded-file-should-be-validated`, on in `flatRecommended`.

## `this.logger.log(\`token ${token}\`)`

`warning`. Messages and stack traces are printed as they are.

## `accessToken.key` under 32 bytes

`warning`. The authentication guide requires at least 32 bytes in `.env`, and without one the app refuses to start.

## `bcrypt.hash(password, ...)` on a password over 72 bytes

`warning`. bcrypt reads only the first 72 bytes of a password.

## `onApplicationShutdown()` with no `app.enableShutdownHooks()`

`warning`. Shutdown hooks are off by default, so the hook never runs on a signal. `app.close()` doesn't exit the process, and active intervals keep it alive.

## `@UseGuards()`, a pipe, or middleware in a `NestFactory.createApplicationContext()` app

`warning`. `NestFactory.createApplicationContext()` has no network listener, so none of them run.

## `ConfigModule.forRoot({ load: [config], validationSchema })`

`warning`. Configuration files aren't validated automatically, even with `validationSchema`, which covers environment variables.
