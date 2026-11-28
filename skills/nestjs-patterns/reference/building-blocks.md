# Building blocks

## The request lifecycle

Middleware, then guards (global, controller, route), then interceptors before the handler, then pipes, then the handler, then interceptors after it in reverse order. Exception filters resolve from the route, then the controller, then global.

## Providers and scopes

- `Scope.REQUEST` bubbles up the injection chain, so a controller that injects a request-scoped provider becomes request-scoped too. The docs recommend the default singleton scope unless you need otherwise, and put the cost at about 5% latency in a well-designed app.
- Lifecycle hooks don't run for request-scoped classes.
- Avoid circular dependencies. Where one can't be avoided, put `forwardRef()` on both sides, or use `ModuleRef`. Don't import modules or providers through barrel files.

## Validation

- `ValidationPipe` takes `whitelist`, which strips properties without a validation decorator, `forbidNonWhitelisted`, `transform`, `disableErrorMessages`, and, since 12, `errorFormat`. 12 adds `StandardSchemaValidationPipe` beside it.
- A DTO is a concrete class imported as a value. `@IsOptional()` lets `null` through. Array elements need `ParseArrayPipe`.
- A pipe registered with `useGlobalPipes` can't inject dependencies and doesn't reach a hybrid app's microservices. Register it as the `APP_PIPE` provider.

## Config

- `ConfigModule.forRoot` takes `isGlobal`, `validationSchema` (Standard Schema in 12), a `validate` function, `skipProcessEnv`, `cache`, and `expandVariables`. `validationSchema` doesn't validate config files.

## Serialization

- `ClassSerializerInterceptor` applies `@Exclude` and `@Expose` only to a returned class instance. A plain object wrapping one, `{ user: new UserEntity() }`, isn't serialized correctly.

## Rate limiting

- `@nestjs/throttler` takes `ttl` in milliseconds, binds `ThrottlerGuard` with `APP_GUARD`, and stores counts in memory by default. Behind a proxy, set the adapter to trust it.

## Shutdown and standalone apps

- `app.enableShutdownHooks()` is off by default. `app.close()` doesn't exit the process.
- `NestFactory.createApplicationContext(AppModule)` makes a standalone app, where middleware, guards, pipes, and interceptors don't run.

## Tests

- `Test.createTestingModule({...}).compile()`, with `overrideProvider` for fakes and `resolve()` for scoped providers. Close the app in `afterAll`.
