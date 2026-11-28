# Routes, requests, authorization, and jobs

## Application structure, since 11

- `bootstrap/app.php` configures the app with `Application::configure()->withRouting()->withMiddleware()->withExceptions()`. It replaced the HTTP and console kernels, the exception handler class, and the default service providers.
- `routes/api.php` and `routes/channels.php` are opt-in, through `install:api` and `install:broadcasting`. Scheduled tasks go in `routes/console.php` with the `Schedule` facade.
- `withRouting(health: '/up')` adds a health route.

## Requests and authorization

- A form request's `authorize()` returning false answers 403. Read input through `validated()` or `safe()`.
- `Gate::authorize` throws an `AuthorizationException`, rendered as 403. Routes take the `can` middleware, and 13 adds `#[Authorize]`.
- Gates and policies deny guests unless the user parameter is nullable.

## Jobs and deferred work

- A job implements `ShouldQueue`. A model passed to its constructor is serialized as its identifier and fetched again when the job runs, relations included, so loaded relations make the payload larger. Binary data needs `base64_encode`.
- `afterCommit` and `ShouldBeUnique` are available. 13 adds `Queue::route()`.
- `defer()` runs a callback after the response is sent, and skips it on a 4xx or 5xx response unless `->always()` is called. Import it with `use function Illuminate\Support\defer;` where Swoole defines its own.
- `Concurrency::run` runs closures in parallel, on the `process` driver by default, or `fork` or `sync`.
- `once()`, since 11, caches a callback's result for the request.
