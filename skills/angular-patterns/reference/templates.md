# Templates

For component templates, in a `.html` file or a `template:` string.

## `@for (item of items; track item)`, or `track $index` over a list that changes

`warning`. Track a property that uniquely identifies each item. `$index` suits only a static collection, and the item itself is a last resort that makes updates much slower.

Enforced by: the compiler's `NG8115` `uninvokedTrackFunction`, a warning by default, for a track function never called.

## `@defer` around a component that isn't standalone, or one also used outside the block

`warning`. Non-standalone dependencies, ones a `ViewChild` query references, and ones imported through a barrel file load eagerly, whatever the trigger. Import the standalone component directly, and use it only inside the block.

Enforced by: the compiler's `NG8021` `deferTriggerMisconfiguration`, a warning by default, for unreachable or redundant triggers only.

## `@defer` around content in the initial viewport

`warning`. Deferring content visible on first load raises cumulative layout shift. Defer what's below the fold, and remember the `@placeholder` block's dependencies load eagerly, and the server always renders the placeholder.

## `@if (isPlatformBrowser(platformId))` in a template

`warning`. Rendering different content on the server and client breaks hydration. Keep the content the same, and run browser-only work in `afterNextRender`.

## A `<table>` with no `<tbody>`

`warning`. Declare `<tbody>` explicitly to avoid hydration errors.

## `ngSkipHydration` on an element that isn't a component host

`warning`. It works only on component host nodes and is a last-resort workaround. Fix the component's DOM edits instead.

Enforced by: the compiler's `NG8108` `skipHydrationNotStatic`, a warning by default, for a non-static value.

## `{{ count }}` or `(click)="save"` on a signal or function

`warning`. An uninvoked signal or handler renders the function or does nothing. Call it, `{{ count() }}` and `(click)="save()"`.

Enforced by: the compiler's `NG8109` `interpolatedSignalNotInvoked` and `NG8111` `uninvokedFunctionInEventBinding`, warnings by default.

## `([ngModel])="name"`

`warning`. The parentheses and brackets are swapped, so the binding isn't two-way. Write `[(ngModel)]`.

Enforced by: `@angular-eslint/template/banana-in-box`, on by default in `templateRecommended`, and the compiler's `NG8101` `invalidBananaInBox`.

## Heavy logic in a template expression

`info`. One slow computation in a template slows all of change detection. Move the logic into the component's TypeScript code, or into a pure pipe.

Enforced by: `@angular-eslint/template/no-call-expression`, off by default.

## `[ngClass]` and `[ngStyle]`

`info`. The style guide prefers `class` and `style` bindings to `NgClass` and `NgStyle`.

Enforced by: `@angular-eslint/template/prefer-class-binding` and `template/prefer-style-binding`, off by default.
