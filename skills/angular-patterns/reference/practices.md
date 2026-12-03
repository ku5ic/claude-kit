# Practices

Contents: components, dependency injection, signals and effects, forms, HTTP, change detection, server rendering, routing, and tests.

## `@Component({ ... })` with no `standalone: false`

`info`. Components, directives, and pipes are standalone by default since 19. NgModules aren't deprecated, and the docs recommend standalone for all new code.

Enforced by: `@angular-eslint/prefer-standalone`, on by default in `tsRecommended`.

## `private readonly store = inject(Store)`

`info`. The style guide prefers `inject()` to constructor parameters. `inject()` works only in an injection context, a constructor or a field initializer, and throws `NG0203` elsewhere.

Enforced by: `@angular-eslint/prefer-inject`, on by default in `tsRecommended`.

## `protected` and `readonly` on component members

`info`. The style guide prefers `protected` for members only the template reads, and `readonly` for properties Angular initializes, such as `input()`, `output()`, and queries.

Enforced by: `@angular-eslint/prefer-signals`, off by default, reports a signal property that isn't `readonly`.

## `changeDetection: ChangeDetectionStrategy.OnPush`

`info`. `OnPush` is the default since 22, and before it, a recommended step towards zoneless. A component re-checks when a signal its template reads changes, so hold its state in signals.

Enforced by: `@angular-eslint/prefer-on-push-component-change-detection`, on by default in `tsRecommended`, for an explicit `Eager` or `Default`.

## `computed()`, `linkedSignal()`, then `effect()`

`info`. Effects are the last API to reach for, and are for syncing signal state to imperative APIs that aren't signals. Prefer `ResizeObserver`, `MutationObserver`, and `IntersectionObserver` to an effect where they fit.

## `input({ transform: booleanAttribute })` over a setter

`info`. Prefer input transforms to getters and setters, keep transforms pure, and avoid costly getters and setters. `model()` inputs take no transform.

## `form()` from Signal Forms

`info`. Signal Forms, stable since 22, work best in new apps built on signals, and reactive forms remain a solid choice in an existing app that uses them.

## `withInterceptors([authInterceptor])`

`info`. The docs recommend functional interceptors, whose behavior is more predictable than class-based ones.

## Platform-specific providers over `isPlatformBrowser`

`info`. Prefer providers per platform to runtime checks with `isPlatformBrowser` or `isPlatformServer`, and run browser-only setup in `afterNextRender`, keeping the rendered content the same on both.

## `PendingTasks` for work server rendering must wait for

`info`. The server serializes the page once no pending task remains. Register async work the page depends on with `PendingTasks`.

## A resolver that fetches only what the page needs

`info`. Navigation waits while resolvers run. Keep them light, give them timeouts, and handle their errors, since an unhandled one ends in a `NavigationError`.

## `ngZone.runOutsideAngular(() => chart.init())` in a zone-based app

`info`. Library calls that trigger change detection for no reason slow a zone-based app. Call those APIs outside the Angular zone.

## `fixture.detectChanges()` in a zoneless test

`info`. To keep tests close to production, avoid `fixture.detectChanges()` where you can.
