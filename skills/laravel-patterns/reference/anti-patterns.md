# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: SQL (raw expressions, column names, `unique` ignore, unprepared statements, MySQL typecasting, `orWhere`), output (Blade, inline templates, Markdown mail, cookies), uploads, configuration (`APP_DEBUG`, `env()`, providers), queries and events (N+1, eager-load columns, mass updates, cache flush, jobs in transactions), secrets, CSRF, authorization, and Octane state.

## `DB::raw($input)` or `orderBy($request->input('sort'))`

`failure`. Laravel can't guarantee a raw expression is safe from SQL injection, and PDO can't bind column names. Never let user input pick a column, an `order by` column included; map it through an allowlist.

Enforced by: `psalm-plugin-laravel` taint analysis, on once the plugin is installed.

## `Rule::unique('users')->ignore($request->input('id'))`

`failure`. Passing user-controlled input to `ignore` opens SQL injection. Pass the id from the authenticated user or the bound model.

## `DB::unprepared($sql)` with user values

`failure`. Unprepared statements bind nothing. Never put user-controlled values in one.

## `where('secret', 0)` on MySQL or MariaDB

`warning`. Both typecast a string column to an integer, so `0` matches a row holding `aaa`. Cast every value to its column's type before the query.

## `->where(...)->orWhere(...)` ungrouped

`warning`. An ungrouped `orWhere` behaves unexpectedly once a global scope adds its own conditions. Group it in a closure.

```php
Post::where('a', 1)->orWhere('b', 2)->get();
Post::where(fn ($q) => $q->where('a', 1)->orWhere('b', 2))->get();
```

## `{!! $value !!}` around user content

`failure`. It skips escaping, where `{{ }}` runs `htmlspecialchars`.

Enforced by: `psalm-plugin-laravel` Blade taint analysis, off until `<blade />` is set.

## `Blade::render($template)` or a `RawTemplate` built from user data

`failure`. The string is compiled and run as Blade, so injected content can run code. Never build the template from untrusted data, slot and attribute values included.

## `{{ $input }}` in a Markdown mail

`warning`. `{{ }}` escapes HTML but not Markdown. Call `Markdown::withSecuredEncoding()`.

## Cookie encryption turned off

`warning`. The docs say never to disable it, since it exposes cookies to client-side reading and tampering.

## `$file->storeAs('uploads', $file->getClientOriginalName())`

`failure`. Never derive the `storeAs` or `putFileAs` name from user input, since a name like `shell.php` can run. Use `hashName()` and `extension()`; `getClientOriginalName` and `getClientOriginalExtension` are unsafe.

## An upload trusted because it passed `image` or `extensions` validation

`warning`. Passing validation doesn't stop a `.php`-named file from running, and the user-assigned extension proves nothing. Store with `hashName()`, and deny PHP execution in storage directories.

## `APP_DEBUG=true` in production

`failure`. It should always be false there, since it can expose sensitive configuration values.

## `env('KEY')` outside a config file

`warning`. After `config:cache`, `.env` isn't loaded and `env()` returns only system variables, or `null`. Call it only in config files, and read `config()` elsewhere.

Enforced by: `larastan` `noEnvCallsOutsideOfConfig`, on by default.

## A service used inside a provider's `register()`

`warning`. Another provider may not have registered it yet. Register bindings only; listeners, routes, and anything that resolves a service go in `boot()`.

## A relation loaded in a loop without `with()`

`warning`. Each row runs its own query. Eager load with `with()`, and turn on `preventLazyLoading` outside production.

## `with('author:name')`

`warning`. When eager loading specific columns, always include `id` and the relevant foreign key columns.

## `Model::where(...)->update([...])` or `->delete()` expecting model events

`warning`. A mass update fires no `saving`, `saved`, `updating`, or `updated` events, and a mass delete no `deleting` or `deleted`. Load the models and save or delete each, or use `destroy`.

## `Cache::flush()`

`warning`. It ignores the configured prefix and removes every entry in the cache store.

## `Crypt` for passwords, or `Hash` for data you need back

`warning`. `Hash` is for passwords, checked with `Hash::check`. `Crypt::encryptString` encrypts with `APP_KEY` and decrypts back.

## `ProcessPodcast::dispatch($podcast)` inside a database transaction

`warning`. The worker can run it before the transaction commits, or after a rollback. Call `afterCommit()`, or set `after_commit` on the connection, so the job is dispatched only once the parent transactions commit and dropped on rollback.

## A route excluded from CSRF protection

`warning`. An excluded route takes cross-site requests unchecked, so exclude only routes a third party posts to, such as a payment webhook. The list goes in `preventRequestForgery(except: [...])` in `bootstrap/app.php`.

## A policy `before()` for an ability the policy doesn't define

`warning`. `before` isn't called when the policy has no method named for the ability. Define the method.

## A request, container, or config repository injected into a singleton under Octane

`warning`. The singleton keeps a stale copy on later requests. Pass the values a method needs as arguments, or inject a resolver closure. Appending to a static array leaks memory across requests.

Enforced by: `larastan` `checkOctaneCompatibility`, off by default.
