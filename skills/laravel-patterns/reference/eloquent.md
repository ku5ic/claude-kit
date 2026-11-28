# Eloquent

## Mass assignment

- Every model is protected from mass assignment by default. Declare `#[Fillable]` or `#[Guarded]` (13), or `$fillable` or `$guarded`, before calling `create` with an array.
- `#[Unguarded]` turns the protection off. The docs say to hand-craft every array passed to it.
- A nested JSON key needs `Fillable`. `Guarded` doesn't support one.

## Queries

- Eager load with `with()`: it turns 1 + N queries into 2.
- `Model::preventLazyLoading(! $this->app->isProduction())` stops lazy loading outside production. `Model::preventSilentlyDiscardingAttributes(...)` is the other strictness setting the docs show.
- When a loop updates the column it filters on, use `chunkById` or `lazyById`, not `chunk`.
- `cursor` can't eager load, and PDO still buffers its results, so the docs point to `lazy` for large sets.

## Model declarations

- Since 11, casts can be a `casts()` method. The 13 docs show only the method form.
- A local scope can be a `protected` method marked `#[Scope]`.
- `#[ObservedBy]` on the model registers an observer, in place of `Model::observe()` in a service provider.
- 13 adds class attributes such as `#[Table]`, `#[Connection]`, `#[UsePolicy]`, and `#[ScopedBy]`. The property forms aren't removed.
