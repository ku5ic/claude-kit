# Upgrades

## 22

- TypeScript 6.0 or later.
- Components default to `OnPush` (components.md).
- `FetchBackend` is the default HTTP backend, so `withFetch` is deprecated. `reportProgress` is deprecated for `reportUploadProgress` and `reportDownloadProgress`, and upload progress needs `provideHttpClient(withXhr)`.
- Incremental hydration is on by default with `provideClientHydration()`. `withNoIncrementalHydration()` turns it off.
- Removed: `ComponentFactoryResolver`, `ComponentFactory`, `createNgModuleRef`, `ChangeDetectorRef.checkNoChanges`, `provideRoutes()`, and the Hammer.js integration.

## 21

- New apps are zoneless. Zone-based change detection needs `provideZoneChangeDetection`. To drop zone.js, remove `zone.js` and `zone.js/testing` from `polyfills` in `angular.json`.
- Vitest is the default test runner for new projects, through `@angular/build:unit-test`. Moving an existing project to it is experimental. Karma is still supported.
- TestBed rethrows errors by default.
- Removed: `NgModuleFactory`, `UpgradeAdapter`, `moduleId` and `interpolation` on `@Component`, and `ignoreChangesOutsideZone`.

## 20

- `*ngIf`, `*ngFor`, and `*ngSwitch` are deprecated, to be removed in a later major. So are `@angular/platform-browser-dynamic` and HammerJS support.
- `provideExperimentalZonelessChangeDetection` is `provideZonelessChangeDetection`, stable since 20.2, and `afterRender` is `afterEveryRender`.
- Removed: `TestBed.get`, `InjectFlags`, and `TestBed.flushEffects()`.

## The build system

- The `@angular/build:application` builder, on esbuild and Vite, is the default since 17. The webpack `browser` builder is deprecated. Migrate with `ng update @angular/cli --name use-application-builder`.
