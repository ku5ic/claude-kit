# Anti-patterns

Severity rubric: `skills/report-format`.

## `origin: true` with `credentials: true`

`failure`. `origin: true` reflects the caller's origin, so any site could send authenticated requests and read the responses. The docs say never to combine them. With no `origin` set, every adapter answers `Access-Control-Allow-Origin: *`.

## An entity with a sensitive field returned without serialization

`failure`. Mark the field `@Exclude()` and return a class instance through `ClassSerializerInterceptor`.

## `ValidationPipe` without `whitelist`

`warning`. Properties without a validation decorator reach the handler. `forbidNonWhitelisted` rejects them instead.

## Cookie sessions without CSRF protection

`warning`. Since 12.1 Nest has built-in protection from `Sec-Fetch-Site` and `Origin`. Token packages such as `csrf-csrf` need cookie or session middleware. Origins CORS allows aren't trusted for CSRF.

## Security headers set late, or not at all

`warning`. `app.useSecurityHeaders()` (12.1) or Helmet runs before any other `app.use()` call.

## `@Res()` without `passthrough: true`

`warning`. It puts the handler in library-specific mode. The handler must send the response or the request hangs, and interceptors, `@HttpCode()`, and `@Header()` stop working.

## A request-scoped provider deep in a chain

`warning`. Every class that injects it becomes request-scoped.

## `forwardRef` to paper over a dependency cycle

`info`. The docs say avoid cycles. A cycle with a request-scoped provider can inject `undefined`.

## A global pipe that needs dependencies, registered with `useGlobalPipes`

`warning`. It can't inject them. Register it as `APP_PIPE`.
