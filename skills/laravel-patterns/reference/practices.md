# Practices

From the Laravel docs.

## `Application::configure()->withRouting()->withMiddleware()->withExceptions()`

`info`. On the slim structure, `routes/api.php` and `routes/channels.php` come only through `install:api` and `install:broadcasting`, scheduled tasks go in `routes/console.php` with the `Schedule` facade, and `withRouting(health: '/up')` serves the health route.

## `$request->validated()` in a form request's controller

`info`. A form request whose `authorize()` returns false answers 403 before the controller runs. Read input through `validated()` or `safe()`.

## `Gate::authorize('update', $post)`

`info`. It throws `AuthorizationException`, rendered as 403. Routes take the `can` middleware, and 13 controllers the `#[Authorize]` attribute. Gates and policies deny guests unless the user parameter is nullable. Group a model's rules in a policy rather than in gates.

## `Model::preventSilentlyDiscardingAttributes()`

`info`. It throws when `fill` meets an attribute that isn't fillable, instead of dropping it. Call it in `AppServiceProvider::boot` for local development, beside `Model::preventLazyLoading(! $this->app->isProduction())`.

## `chunkById(100, ...)` when the loop updates the filtered column

`warning`. `chunk` gives inconsistent results when the callback changes a column the query filters on. Use `chunkById` or `lazyById`.

## `lazy()` over `cursor()` for large result sets

`info`. `cursor` can't eager load, and PDO still buffers every row, so it eventually runs out of memory. `lazy` runs the query in chunks.

## `defer(fn () => ...)`

`info`. Runs the callback after the response is sent, and skips it on a 4xx or 5xx response unless `->always()` is chained. Under Swoole, import it with `use function Illuminate\Support\defer;`.

## `Concurrency::run([...])`

`info`. Runs closures in parallel on the `process` driver by default. The `fork` driver works only from the CLI; `sync` is the third driver.

## Sanctum for your own SPA

`info`. Authenticate a first-party SPA with Sanctum's cookie sessions, not API tokens. The SPA and API share a top-level domain.

## `implements ShouldDispatchAfterCommit` on an event

`info`. The event waits for the open transaction to commit and is dropped if it rolls back.

## `->onOneServer()` on a scheduled task

`info`. It needs a central cache on the `database`, `memcached`, `dynamodb`, or `redis` driver, and a closure task needs a name to take part.

## `APP_PREVIOUS_KEYS`

`info`. When rotating `APP_KEY`, list the old keys here, so data encrypted with them still decrypts.
