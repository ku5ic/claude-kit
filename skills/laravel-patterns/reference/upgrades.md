# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 13.48 | With routes cached, a request no route matches answers 404, not a HEAD-only 405 | Update tests that expect the 405 |
| 13.46, 12.77 | Security fix: the two-argument form of `whereNot()`, `whereRelation()`, and `wherePivot()` read a value such as `<>` as the operator, so request input could match every row (GHSA-4829-mfp9-g3rr) | Upgrade, or pass the operator: `whereNot('email', '=', $value)`; `whereNotNull()` for a null check |
| 13.46, 12.76 | Security fix: `TrustProxies` took any `X-Forwarded-Prefix`, which could point generated URLs and password reset links at another host (GHSA-mgcq-m6gm-6rf9) | Upgrade an app behind a trusted proxy |
| 13.45 | Security fix: with trusted proxies set to `*`, a client could spoof its IP through `X-Forwarded-For` on 13.20 to 13.44 (GHSA-hr84-34m6-4g4j) | Upgrade, and name the proxies in place of `*` where they're known |
| 13.45, 12.75 | The `dimensions` rule no longer passes every SVG upload; an SVG passes only when the rule explicitly allows it | Allow SVG on the rule where SVG uploads are wanted |
| 13 | Requires PHP 8.3, `laravel/framework ^13.0`, `phpunit ^12.0`, `pest ^4.0`, `tinker ^3.0`, and `laravel/boost ^2.0` | Raise them together |
| 13 | The CSRF middleware is `PreventRequestForgery`, which also checks the `Sec-Fetch-Site` header; `VerifyCsrfToken` and `ValidateCsrfToken` stay as deprecated aliases | Reference `PreventRequestForgery`, and exclude routes with `preventRequestForgery(except: [...])` |
| 13 | The cache config's `serializable_classes` is `false`, so cached PHP objects no longer unserialize | List the classes the cache stores, or cache arrays |
| 13 | `upsert` on MySQL or MariaDB throws `InvalidArgumentException` when `uniqueBy` is empty | Pass the unique columns |
| 13 | Without `CACHE_PREFIX`, `REDIS_PREFIX`, or `SESSION_COOKIE` set, the fallback cache, Redis, and session cookie names are hyphenated, so existing keys and cookies are missed | Set the three variables to keep the old names |
| 13 | The skeleton's session `serialization` is `json`; moving an app from `php` to `json` ends every active session | Keep `php` until sessions can be dropped |
| 13 | `withoutGlobalScope` or `onlyTrashed` inside a nested `where` closure applies to the whole query; it used to be ignored | Check queries that call them in a closure, which can now return excluded rows |
| 13 | A restored model collection, as in a queued job, brings back its eager-loaded relations | `withoutRelations()` where the job shouldn't carry them |
| 13 | MySQL `DELETE ... JOIN` compiles `ORDER BY` and `LIMIT`, once silently dropped; MySQL, and MariaDB before 11.8.1, may throw | Remove the clauses from joined deletes |
| 13 | Routes with an explicit domain match before routes without one | Review routes that relied on registration order across domains |
| 13 | Custom pivot classes for polymorphic pivots infer plural table names | Name the table on the pivot class |
| 13 | `symfony/polyfill-php85` defines global `array_first()` and `array_last()` below PHP 8.5, which can clash with `laravel/helpers` or custom global helpers | The `Arr` methods, such as `Arr::first`; rename custom global helpers |
| 13 | Creating a model instance while that model boots throws `LogicException` | Move the work out of `boot` |
| 13 | `JobAttempted` exposes `$exception`, not `$exceptionOccurred`, and `QueueBusy::$connection` is `$connectionName` | Update listeners that read them |
| 12 | `HasUuids` makes UUIDv7, and `HasVersion7Uuids` is removed | `HasVersion4Uuids` to keep version 4 ids |
| 12 | Carbon 3 is required | Expect `diffIn*` to return floats that can be negative |
| 12 | The `image` rule rejects SVG | `image:allow_svg` or `File::image(allowSvg: true)` only where SVG is safe to serve |
| 12 | With no `local` disk defined, its root is `storage/app/private` | Define the disk to keep `storage/app` |
| 12 | `Concurrency::run` with an associative array returns results by key | Read results by key |
| 12 | The container respects class property defaults, so `?Carbon $date = null` stays `null` | Drop code that expected an injected instance |
| 12 | Uncached routing matches the first route registered with a name, as cached routing does | Keep route names unique |
| 12 | `Schema::getTables`, `getViews`, and `getTypes` return every schema, and `getTableListing` returns schema-qualified names | Pass `schema:` or `schemaQualified:` |
| 12 | `$request->mergeIfMissing()` treats a dotted key as a nested path | Update code that expected a literal dotted top-level key |
| 11 | A column's `->change()` drops every modifier it doesn't restate, such as `unsigned`, `default`, and `comment` | Restate every modifier to keep |
| 11 | The slim application structure: `bootstrap/app.php` configures routing, middleware, and exceptions, replacing the HTTP and console kernels and the exception handler class; the guide doesn't recommend moving an upgraded 10 app onto it | Keep the old structure on an upgraded app |
| 11 | The `Limit` constructor takes seconds, and `Limit::$decayMinutes` is `decaySeconds` | `Limit::perMinute` and `Limit::perSecond`, or seconds in the constructor |
| 11 | Passwords are rehashed on login when the work factor changes; a password column not named `password` breaks it | Set `$authPasswordName` on the user model |
| 11 | The base model defines `casts()`, which clashes with a relationship named `casts` | Rename the relationship |
| 11 | `sync` queue jobs respect `after_commit` and `afterCommit` | Expect sync jobs inside a transaction to run after commit |
| 11 | Passport disables the password grant | `Passport::enablePasswordGrant()` in `AppServiceProvider::boot` where the grant is needed |
