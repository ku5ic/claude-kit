# angular-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Releases and support: https://angular.dev/reference/releases
- Version requirements: https://angular.dev/reference/versions
- Release notes: https://github.com/angular/angular/releases
- Detection, the CLI: https://angular.dev/tools/cli/setup-local
- Detection, the builders: https://angular.dev/reference/configs/workspace-config

### Version notes

Checked: 2026-12-20 against https://angular.dev/reference/releases, https://registry.npmjs.org/@angular/core, https://github.com/angular/angular/releases

- 22 (2026-06-03, latest 22.3.4 on 2026-12-16): active to 2027-06, LTS to 2028-06. TypeScript 6.0. `OnPush` by default, `resource`, `httpResource`, and Signal Forms stable. Majors now come every 12 months.
- 21 (2025-11-19): LTS to 2027-06. Zoneless and Vitest by default for new projects.
- 20 (2025-05-28): LTS ended 2026-11-28. Signal primitives stable, `*ngIf` and its siblings deprecated.
- The release blog posts at blog.angular.dev answered 403, so the GitHub release notes stand in for them.

### Claims

- 22.3 latest, support dates: https://angular.dev/reference/releases, https://registry.npmjs.org/@angular/core
- Row gating, TypeScript left to typescript-patterns: kit choice, cbefc4d7

## reference/upgrades.md

### Claims

- 22.3.3 security fixes: https://github.com/angular/angular/releases/tag/v22.3.2, https://github.com/angular/angular/releases/tag/v22.3.3, https://github.com/angular/angular-cli/releases/tag/v22.3.1, https://github.com/angular/angular-cli/releases/tag/v22.3.2
- 22.3 deprecations: https://github.com/angular/angular-cli/releases/tag/v22.3.0
- 22.1: https://github.com/angular/angular/releases/tag/v22.1.0, https://angular.dev/guide/http/interceptors (JSONP and XSS)
- 22.0 rows: https://github.com/angular/angular/releases/tag/v22.0.0, https://github.com/angular/angular-cli/releases/tag/v22.0.0, https://angular.dev/reference/versions, https://angular.dev/api/common/http/withFetch, https://angular.dev/guide/http/making-requests, https://angular.dev/guide/incremental-hydration, https://angular.dev/best-practices/skipping-subtrees
- 22.0 stable APIs: https://angular.dev/api/core/resource, https://angular.dev/api/common/http/httpResource, https://angular.dev/api/forms/signals/form
- 20.0 stable APIs: https://angular.dev/api/core/effect, https://angular.dev/api/core/linkedSignal, https://github.com/angular/angular/releases/tag/20.0.0
- `Eager` alias in 21.2: https://github.com/angular/angular/releases/tag/21.2.0
- The build system: https://angular.dev/tools/cli/build-system-migration
- 21.0 rows: https://github.com/angular/angular/releases/tag/21.0.0, https://github.com/angular/angular-cli/releases/tag/21.0.0, https://angular.dev/guide/zoneless
- Vitest and Karma: https://angular.dev/guide/testing/migrating-to-vitest, https://angular.dev/guide/testing/karma
- 20.3: https://github.com/angular/angular/releases/tag/20.3.0
- 20.2: https://github.com/angular/angular/releases/tag/20.2.0, https://angular.dev/api/core/provideZonelessChangeDetection, https://angular.dev/guide/animations
- 20.0 rows: https://github.com/angular/angular/releases/tag/20.0.0, https://angular.dev/api/common/NgIf. `prefer-control-flow`: https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/eslint-plugin-template/docs/rules/prefer-control-flow.md
- Control flow and `@defer` stable in 18: https://angular.dev/roadmap
- 19.0: https://github.com/angular/angular/releases/tag/19.0.0
- 18.0: https://github.com/angular/angular/releases/tag/18.0.0

## reference/anti-patterns.md

### Claims

- Sanitization, `innerHTML`, DOM access, template injection, AOT, CSP nonces, XSRF, `AngularNodeAppEngine`: https://angular.dev/best-practices/security, https://angular.dev/api/platform-browser/DomSanitizer, https://angular.dev/guide/http/setup
- `nativeElement`: https://angular.dev/api/core/ElementRef
- SSRF, `withXhr` on the server, repeat subscriptions, unsubscribed mutations, aborted requests, response types: https://angular.dev/guide/http/making-requests, https://angular.dev/guide/http/setup
- Interceptor bodies: https://angular.dev/guide/http/interceptors
- Transfer cache: https://angular.dev/guide/ssr, https://angular.dev/guide/signals/resource
- Effects: https://angular.dev/guide/signals/effect
- Deep mutation of signals: https://angular.dev/guide/signals
- `toSignal`: https://angular.dev/ecosystem/rxjs-interop
- Subscriptions: https://angular.dev/ecosystem/rxjs-interop/take-until-destroyed
- `OnPush` and `Object.is`: https://angular.dev/best-practices/skipping-subtrees
- Browser globals, server providers: https://angular.dev/guide/ssr
- Hydration: https://angular.dev/guide/hydration
- Guards: https://angular.dev/guide/routing/route-guards, https://github.com/angular/angular/releases/tag/v22.2.0
- `resource` for reads: https://angular.dev/api/core/resource
- Impure pipes: https://angular.dev/guide/templates/pipes
- Output names: https://angular.dev/guide/components/outputs
- Rules: `no-global-document`, `no-implicit-take-until-destroyed`, `no-uncalled-signals`, `no-pipe-impure`, `no-output-native`, under https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/eslint-plugin/docs/rules/; their defaults, https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/angular-eslint/src/configs/ts-recommended.ts

## reference/practices.md

### Claims

- Standalone: https://github.com/angular/angular/releases/tag/19.0.0, https://angular.dev/guide/ngmodules/overview
- `inject()`, `protected`, `readonly`: https://angular.dev/style-guide, https://angular.dev/guide/di/dependency-injection-context
- `OnPush` and zoneless: https://angular.dev/best-practices/skipping-subtrees, https://angular.dev/guide/zoneless
- Effects as a last resort, observers: https://angular.dev/guide/signals/effect
- Input transforms, `model()`: https://angular.dev/guide/components/inputs
- Signal Forms: https://angular.dev/guide/forms/signals/overview, https://angular.dev/api/forms/signals/form
- Functional interceptors: https://angular.dev/guide/http/interceptors
- Platform providers, `afterNextRender`: https://angular.dev/guide/ssr
- `PendingTasks`, `fixture.detectChanges()`: https://angular.dev/guide/zoneless
- Resolvers: https://angular.dev/guide/routing/data-resolvers
- Zone pollution: https://angular.dev/best-practices/zone-pollution
- Rules: `prefer-standalone`, `prefer-inject`, `prefer-signals`, `prefer-on-push-component-change-detection`, under https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/eslint-plugin/docs/rules/

## reference/templates.md

### Claims

- `track`: https://angular.dev/guide/templates/control-flow. `NG8115`: https://angular.dev/extended-diagnostics/NG8115
- `@defer`: https://angular.dev/guide/templates/defer. `NG8021`: https://angular.dev/extended-diagnostics/NG8021
- `isPlatformBrowser` in templates: https://angular.dev/guide/ssr
- `<tbody>`, `ngSkipHydration`: https://angular.dev/guide/hydration. `NG8108`: https://angular.dev/extended-diagnostics/NG8108
- Uninvoked signals and handlers: https://angular.dev/extended-diagnostics/NG8109, https://angular.dev/extended-diagnostics/NG8111
- Banana in a box: https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/eslint-plugin-template/docs/rules/banana-in-box.md, https://angular.dev/extended-diagnostics/NG8101
- Template logic: https://angular.dev/style-guide, https://angular.dev/best-practices/slow-computations. `no-call-expression`: https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/eslint-plugin-template/docs/rules/no-call-expression.md
- `NgClass` and `NgStyle`: https://angular.dev/style-guide. `prefer-class-binding`, `prefer-style-binding`: under https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/eslint-plugin-template/docs/rules/

## reference/tooling.md

### Claims

- angular-eslint 22.8.0 and its configs: https://registry.npmjs.org/angular-eslint/latest, https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/angular-eslint/src/configs/ts-recommended.ts, https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/angular-eslint/src/configs/template-recommended.ts, https://raw.githubusercontent.com/angular-eslint/angular-eslint/main/packages/angular-eslint/src/configs/template-accessibility.ts
- `ng lint`: https://angular.dev/cli/lint
- `no-deprecated`: https://typescript-eslint.io/rules/no-deprecated/
- Compiler checks: https://angular.dev/tools/cli/template-typecheck, https://angular.dev/extended-diagnostics
