# Practices

Contents: the request lifecycle, providers and modules, middleware and filters, validation, config, rate limiting, hashing, hybrid apps, and tests.

## `@UseGuards(RolesGuard)` for an authorization check, not middleware

`info`. Middleware doesn't know which handler runs after it calls `next()`, and a guard has the `ExecutionContext`. The request lifecycle: middleware, then guards (global, controller, route), then interceptors before the handler, then pipes, then the handler, then interceptors after it in reverse order. Exception filters resolve from the route, then the controller, then global, the only component that doesn't start global.

## `constructor(private readonly cats: CatsService)`

`info`. Prefer constructor injection when the class doesn't extend another, and inject by something that exists at runtime, a class.

## `forwardRef(() => CatsService)` on both sides, or `ModuleRef`

`info`. Where a cycle can't be avoided, put `@Inject(forwardRef(() => ...))` on both sides of it, or fetch one side with `ModuleRef`.

## `@Global()` on a module

`info`. The docs say making everything global isn't a recommended design. Import the module where it's needed.

## `export function logger(req, res, next)` as middleware

`info`. Use a function when middleware needs no dependencies. Middleware registered with `app.use()` can't reach the DI container.

## `@UseFilters(HttpExceptionFilter)`

`info`. Prefer binding filters by class instead of by instance, which reduces memory, since Nest reuses one instance across the module.

## `new ValidationPipe({ whitelist: true, transform: true })`

`info`. `ValidationPipe` also takes `forbidNonWhitelisted`, `disableErrorMessages` for production environments that shouldn't expose messages, and, since 12, `errorFormat`. For schema-based validation in production, use `StandardSchemaValidationPipe`, which validates only parameters that declare a schema.

## `ConfigModule.forRoot({ isGlobal: true, cache: true, validationSchema })`

`info`. `isGlobal` saves importing the module everywhere, `cache` avoids slow `process.env` reads, and `validationSchema` or a `validate` function checks the environment at startup. `skipProcessEnv` and `expandVariables` are there when needed.

## `config.getOrThrow('PORT')`

`info`. `get()` returns `T | undefined` with `strictNullChecks`. Use `getOrThrow()` for a required value, and `infer: true` to type `get()` from the config interface.

## `ThrottlerModule.forRoot([{ ttl: 60000, limit: 10 }])`

`info`. `ttl` is in milliseconds, and the default storage is in memory. Bind `ThrottlerGuard` with `APP_GUARD` for HTTP, and use a shared store such as Redis for several servers.

## `PasswordHasher` for passwords

`info`. It hashes with scrypt and verifies in constant time. The argon2 and bcrypt packages also work as they are.

## `app.listen()` before `app.startAllMicroservices()`

`info`. A connected microservice registers its handlers as soon as `connectMicroservice()` runs, so start the app first if handlers must not receive messages before it's ready.

## `await Test.createTestingModule({ ... }).compile()`

`info`. `compile()` is asynchronous. Swap a dependency with `overrideProvider()`, fetch a scoped provider with `resolve()`, and close the app in `afterAll`. `REQUEST` and `INQUIRER` can't be auto-mocked.
