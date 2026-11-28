# angular-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Releases and support: https://angular.dev/reference/releases
- Version requirements: https://angular.dev/reference/versions
- Detection, the CLI: https://angular.dev/tools/cli/setup-local
- Detection, the builders: https://angular.dev/reference/configs/workspace-config

### Version notes

Checked: 2026-11-28 against https://angular.dev/reference/releases

- 22 (2026-06-03): active to 2027-06, LTS to 2028-06. TypeScript 6.0. `OnPush` by default, `resource`, `httpResource`, and Signal Forms stable.
- 21 (2025-11-19): LTS to 2027-06. Zoneless and Vitest by default for new projects.
- 20 (2025-05-28): LTS ends 2026-11-28. Signal primitives stable, `*ngIf` and its siblings deprecated.
- The release blog posts at blog.angular.dev answered 403, so the GitHub release notes stand in for them.

## reference/components.md

### Claims

- `resource`: https://angular.dev/api/core/resource
- `httpResource`: https://angular.dev/api/common/http/httpResource
- Signal Forms: https://angular.dev/api/forms/signals/form and https://angular.dev/guide/forms/signals/overview
- `effect`: https://angular.dev/api/core/effect and https://angular.dev/guide/signals/effect
- `linkedSignal`: https://angular.dev/api/core/linkedSignal
- `output()`, `model()`, `viewChild()`: https://angular.dev/api/core/output
- `takeUntilDestroyed`: https://angular.dev/api/core/rxjs-interop/takeUntilDestroyed
- Standalone: https://github.com/angular/angular/releases/tag/19.0.0 and https://angular.dev/guide/ngmodules/overview
- `inject()`, `NgClass`, template logic: https://angular.dev/style-guide
- `OnPush` by default: https://angular.dev/best-practices/skipping-subtrees
- Control flow and `@defer` stability: https://angular.dev/roadmap
- `track`: https://angular.dev/guide/templates/control-flow
- `@defer`: https://angular.dev/guide/templates/defer

## reference/upgrades.md

### Claims

- 22: https://github.com/angular/angular/releases/tag/v22.0.0 and https://angular.dev/api/common/http/withFetch
- Incremental hydration: https://angular.dev/guide/incremental-hydration
- 21: https://github.com/angular/angular/releases/tag/21.0.0 and https://angular.dev/guide/zoneless
- Vitest: https://angular.dev/roadmap and https://angular.dev/guide/testing/migrating-to-vitest
- Karma: https://angular.dev/guide/testing/karma
- 20: https://github.com/angular/angular/releases/tag/20.0.0 and https://angular.dev/api/common/NgIf
- `provideZonelessChangeDetection`: https://angular.dev/api/core/provideZonelessChangeDetection
- The build system: https://angular.dev/tools/cli/build-system-migration and https://angular.dev/roadmap

## reference/anti-patterns.md

### Claims

- Sanitization, DOM access, XSRF, `AngularNodeAppEngine`: https://angular.dev/best-practices/security
- `nativeElement`: https://angular.dev/api/core/ElementRef
- `effect`: https://angular.dev/guide/signals/effect
- `track`: https://angular.dev/guide/templates/control-flow
- Subscriptions: https://angular.dev/ecosystem/rxjs-interop/take-until-destroyed
- `OnPush` mutation: https://angular.dev/best-practices/skipping-subtrees
- Server rendering: https://angular.dev/guide/ssr
- Hydration: https://angular.dev/guide/hydration
