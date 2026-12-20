# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 22.3.3 | Security fixes: `window.opener` exposure in sanitized HTML links (22.3.2), and CSS property injection through `@angular/platform-server`'s domino. `@angular/ssr` 22.3.2 hardens host and proxy header checks and rejects backslashes and dot segments in request paths | Upgrade, server-rendered apps first |
| 22.3 | The `@angular/build:ng-packagr` builder and the schematics' `testRunner` option are deprecated | `@angular/build:library`; Vitest for a new project |
| 22.1 | `HttpClient.jsonp` and `HttpClientJsonpModule` are deprecated, and the docs warn JSONP can cause XSS | Move the call off JSONP |
| 22.0 | TypeScript 6.0 is required, and Node `^22.22.3`, `^24.15.0`, or `^26.0.0`; Node 20 is dropped | Upgrade TypeScript and Node first |
| 22.0 | A component with no `changeDetection` setting is `OnPush` | `ChangeDetectionStrategy.Eager`, aliased since 21.2, where a component needs the old behavior |
| 22.0 | `FetchBackend` is the default, so `withFetch` is deprecated; `reportProgress` is deprecated, and the fetch backend throws on `reportUploadProgress` | `reportUploadProgress` or `reportDownloadProgress`; `provideHttpClient(withXhr())` for upload progress, in the browser only |
| 22.0 | `resource`, `httpResource`, and Signal Forms `form()` are stable | Use them without the experimental caveat |
| 22.0 | Incremental hydration is on by default with `provideClientHydration()` | `withNoIncrementalHydration()` to opt out |
| 22.0 | `paramsInheritanceStrategy` defaults to `'always'` | Set it explicitly where a route relied on the old default |
| 22.0 | Template checks tightened: `data-` attributes no longer bind, `in` expressions throw, and multiple matching selectors fail; strict templates are the CLI default | Fix the template the build reports |
| 22.0 | The webpack builders and `CommonEngine` are deprecated, and the experimental Jest and Web Test Runner builders are gone | `@angular/build:application`, via `ng update @angular/cli --name use-application-builder`; `AngularNodeAppEngine`; Vitest |
| 22.0 | Removed: `ComponentFactoryResolver`, `ComponentFactory`, `createNgModuleRef`, `ChangeDetectorRef.checkNoChanges`, `provideRoutes()`, and the Hammer.js integration | Move off them |
| 21.0 | New apps are zoneless | `provideZoneChangeDetection()` for a zone-based app; to drop zone.js, remove `zone.js` and `zone.js/testing` from the `build` and `test` targets |
| 21.0 | Vitest is the default test runner for new projects, through `@angular/build:unit-test`; moving an existing project is experimental, and Karma is still supported | Keep Karma, or migrate with the `ng update` migration |
| 21.0 | TestBed rethrows application errors, with zone change detection too | Fix the errors; `rethrowApplicationErrors: false` opts out |
| 21.0 | Removed: `NgModuleFactory`, `UpgradeAdapter`, `moduleId` and `interpolation` on `@Component`, and `ignoreChangesOutsideZone`; `HttpResponseBase.statusText` is deprecated | Drop them |
| 20.3 | `bootstrapApplication` on the server takes a `BootstrapContext`, and `getPlatform()` returns null there | Pass the `BootstrapContext` to `bootstrapApplication` |
| 20.2 | Zoneless is stable. `@angular/animations` and the component `animations` field are deprecated. `Router.getCurrentNavigation` is deprecated | `provideZonelessChangeDetection()`; `animate.enter` and `animate.leave`; the `currentNavigation` signal |
| 20.0 | `*ngIf`, `*ngFor`, and `*ngSwitch` are deprecated, with intent to remove them in a future major | `@if`, `@for`, and `@switch`, stable since 18; `@angular-eslint/template/prefer-control-flow`, on by default, reports the old form |
| 20.0 | `@angular/platform-browser-dynamic`, HammerJS support, and `@angular/platform-server/testing` are deprecated; `ng-reflect-*` attributes are no longer produced by default | Move off them; don't test against `ng-reflect-*` |
| 20.0 | `provideExperimentalZonelessChangeDetection` is `provideZonelessChangeDetection`, `afterRender` is `afterEveryRender`, and `provideExperimentalCheckNoChangesForDebug` is `provideCheckNoChangesConfig` | The new names |
| 20.0 | `effect`, `linkedSignal`, `toSignal`, `toObservable`, `PendingTasks`, `afterEveryRender`, and incremental hydration are stable | Use them without the preview caveat |
| 20.0 | Removed: `TestBed.get`, `InjectFlags`, and `TestBed.flushEffects()`. Reading a resource in the error state throws, and `reload` is on `WritableResource` only | `TestBed.tick()` for `flushEffects`; handle a resource's error state before reading its value |
| 19.0 | Components, directives, and pipes are standalone by default; `input`, `output`, `model`, signal queries, `takeUntilDestroyed`, and `@let` are stable; `allowSignalWrites` is a no-op | `standalone: false` only for a class an NgModule declares; drop `allowSignalWrites` |
| 18.0 | `HttpClientModule`, `HttpClientXsrfModule`, and `HttpClientJsonpModule` are deprecated, and the transfer cache no longer caches requests with auth headers | `provideHttpClient()` with its `with*` features |
| 18.0 | `@if`, `@for`, `@switch`, and `@defer` are stable | They replace the structural directives; see the 20.0 row |
