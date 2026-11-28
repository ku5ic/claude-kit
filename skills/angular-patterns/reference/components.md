# Components, signals, and templates

## Signals

| Stable in | API                                                            |
| --------- | -------------------------------------------------------------- |
| 22        | `resource` and `httpResource`. Signal Forms, `form()`          |
| 20        | `effect` and `linkedSignal`                                    |
| 19        | `output()`, `model()`, and `viewChild()`. `takeUntilDestroyed` |

- An effect is the last API to reach for. The docs say not to propagate state with one: derive it with `computed()` or `linkedSignal()`.
- `takeUntilDestroyed` completes an observable when its component is destroyed. Outside an injection context, pass it a `DestroyRef`.
- Reactive forms remain a choice for existing apps.

## Components

- Components, directives, and pipes are standalone by default since 19. NgModules aren't deprecated, and the docs recommend standalone for new code.
- The style guide prefers `inject()` to constructor injection.
- Since 22, a component without a `changeDetection` setting is `OnPush`. `ChangeDetectionStrategy.Eager` keeps the old behavior.
- The style guide prefers `class` and `style` bindings to `NgClass` and `NgStyle`.

## Templates

- `@if`, `@for`, and `@switch` are stable since 18, in place of `*ngIf`, `*ngFor`, and `*ngSwitch`.
- `@for` tracks by a unique id. `track $index` suits only a static list, and tracking by the item itself is a last resort.
- `@defer` is stable since 18. A deferred dependency must be standalone, and referencing it outside the block, in a `ViewChild` query, or through a barrel import loads it eagerly.
- Move complex template logic into a `computed`.
