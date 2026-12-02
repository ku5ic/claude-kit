# Models

Traps and Practices for files in `app/Models/`.

## `#[Fillable([...])]` or `#[Guarded([...])]`

`warning`. Every model is protected from mass assignment, so attributes outside `Fillable` are silently dropped by `create`, `fill`, and `update`. Declare the attribute, or on 12 and earlier the `$fillable` or `$guarded` property. A nested JSON key needs `Fillable`, since `Guarded` doesn't support one.

## `#[Unguarded]` with request data

`failure`. It turns mass-assignment protection off. Hand-craft every array passed to `fill`, `create`, and `update`.

## `protected function casts(): array`

`info`. Since 11 casts can be a method, and the 13 docs show only that form. Never name a cast after a relationship or cast the primary key, and expect `null` values to stay uncast.

## `'secret' => 'encrypted'`

`info`. An encrypted cast needs a `TEXT` column or larger, can't be queried or searched, and is keyed by `APP_KEY`.

## `$builder->select(...)` in a global scope

`warning`. It replaces the query's existing select. Use `addSelect`.

## `#[ObservedBy([UserObserver::class])]`

`info`. Registers an observer on the model itself, in place of `Model::observe()` in a service provider.

## `#[Table]`, `#[Connection]`, `#[UsePolicy]`, `#[ScopedBy]`

`info`. On 13, declare the table, connection, policy, and global scopes as class attributes, the form the 13 docs show.

## `$comment->post` inside a loop over `$post->comments`

`warning`. The child doesn't hydrate its parent, so each access runs a query. Call `chaperone()` on the `hasMany` relationship.
