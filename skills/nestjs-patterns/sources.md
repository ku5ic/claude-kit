# nestjs-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

docs.nestjs.com renders in the browser, so its quotes were checked against the docs source, https://github.com/nestjs/docs.nestjs.com/tree/master/content. The 11 migration guide is only in that repo's built `dist/v11`.

## SKILL.md

### References

- Migration guide: https://docs.nestjs.com/migration-guide
- 11 migration guide: https://docs.nestjs.com/v11/migration-guide
- Releases: https://github.com/nestjs/nest/releases
- npm dist-tags: https://registry.npmjs.org/@nestjs/core
- Detection, `main.ts` and the CLI: https://docs.nestjs.com/first-steps and https://docs.nestjs.com/cli/overview

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/@nestjs/core, https://github.com/nestjs/nest/releases

- 12.7.3 (2026-12-18): `latest`. 12.7.0 (2026-12-15) tightened file, array, and guard defaults. 12.0.0 shipped 2026-08-27, ESM-only, on Node 20.19 or 22.12 and later, not 21. 12.1 added `useSecurityHeaders()` and `enableCsrfProtection()`, and 12.5 a batch of default limits and advisory fixes.
- 11.2.14 (2026-12-16): `legacy`, still patched. 11.0.0 shipped 2025-01-16 on npm, with Express 5 and Fastify 5.
- The GitHub releases API answered 403, so the release pages stand in for it. No support or LTS policy page was found.

### Claims

- 12.7 default, `legacy`, Node: https://registry.npmjs.org/@nestjs/core, https://docs.nestjs.com/migration-guide
- Row gating, TypeScript and Express left to their skills: kit choice, the pattern skill standard in `skills/meta-skill/reference/pattern-skill-content.md`

## reference/upgrades.md

### Claims

- 12.7.3, 12.7, 11.2.13: https://github.com/nestjs/nest/releases/tag/v12.7.3, https://github.com/nestjs/nest/releases/tag/v12.7.0, https://github.com/nestjs/nest/releases/tag/v11.2.13
- 12.6.3, 12.6.1, 12.6, 12.5, 12.2, 12.1.3, 12.1, 12.0.2: https://github.com/nestjs/nest/releases/tag/v12.6.3, https://github.com/nestjs/nest/releases/tag/v12.6.1, https://github.com/nestjs/nest/releases/tag/v12.6.0, https://github.com/nestjs/nest/releases/tag/v12.5.0, https://github.com/nestjs/nest/releases/tag/v12.2.0, https://github.com/nestjs/nest/releases/tag/v12.1.3, https://github.com/nestjs/nest/releases/tag/v12.1.0, https://github.com/nestjs/nest/releases/tag/v12.0.2
- Advisories: https://github.com/nestjs/nest/security/advisories/GHSA-c8fr-c7pf-58pf, https://github.com/nestjs/nest/security/advisories/GHSA-9c5c-9qcx-q35q, https://github.com/nestjs/nest/security/advisories/GHSA-c987-fv5x-hmpg, https://github.com/nestjs/nest/security/advisories/GHSA-fvjq-6m4v-mw3m
- 12.1 security headers and CSRF: https://docs.nestjs.com/security/helmet and https://docs.nestjs.com/security/csrf
- 12.0 rows: https://docs.nestjs.com/migration-guide
- `@nestjs/config`: https://github.com/nestjs/config/releases/tag/12.1.0, https://github.com/nestjs/config/releases/tag/12.0.0
- `@nestjs/terminus`: https://github.com/nestjs/terminus/releases/tag/12.2.0, https://github.com/nestjs/terminus/releases/tag/12.0.0
- `@nestjs/throttler`: https://github.com/nestjs/throttler/releases/tag/v6.7.0
- 11.0 rows: https://docs.nestjs.com/v11/migration-guide and https://github.com/nestjs/nest/releases/tag/v11.0.0

## reference/anti-patterns.md

### Claims

- CORS: https://docs.nestjs.com/security/cors
- Serialization, plain objects: https://docs.nestjs.com/techniques/serialization
- CSRF: https://docs.nestjs.com/security/csrf
- Security headers, CSP: https://docs.nestjs.com/security/helmet
- `whitelist`, type-only imports, `@IsOptional()`, `PartialType()`, arrays: https://docs.nestjs.com/techniques/validation, https://docs.nestjs.com/pipes
- `@Res()`, route order: https://docs.nestjs.com/controllers
- `forRoutes` paths: https://docs.nestjs.com/middleware
- Request scope, singletons: https://docs.nestjs.com/fundamentals/injection-scopes
- Hooks in request scope, shutdown: https://docs.nestjs.com/fundamentals/lifecycle-events
- `moduleRef.get()`: https://docs.nestjs.com/fundamentals/module-ref
- `forwardRef`, barrel files: https://docs.nestjs.com/fundamentals/circular-dependency
- Global pipes: https://docs.nestjs.com/pipes
- Authentication guards, secrets: https://docs.nestjs.com/security/authorization, https://docs.nestjs.com/security/authentication
- Throttler: https://docs.nestjs.com/security/rate-limiting
- Filters: https://docs.nestjs.com/exception-filters
- Uploads: https://docs.nestjs.com/techniques/file-upload
- Logs: https://docs.nestjs.com/techniques/logger
- bcrypt: https://docs.nestjs.com/security/encryption-and-hashing
- Standalone apps: https://docs.nestjs.com/standalone-applications
- Config files: https://docs.nestjs.com/techniques/configuration
- Rules: https://raw.githubusercontent.com/darraghoriordan/eslint-plugin-nestjs-typed/main/src/configs/recommended.ts

## reference/practices.md

### Claims

- Guards over middleware, the request lifecycle: https://docs.nestjs.com/guards, https://docs.nestjs.com/faq/request-lifecycle
- Constructor injection: https://docs.nestjs.com/providers
- Cycles: https://docs.nestjs.com/fundamentals/circular-dependency
- Global modules: https://docs.nestjs.com/modules
- Middleware: https://docs.nestjs.com/middleware
- Filters by class: https://docs.nestjs.com/exception-filters
- Validation options, `StandardSchemaValidationPipe`: https://docs.nestjs.com/techniques/validation, https://docs.nestjs.com/pipes, https://docs.nestjs.com/migration-guide
- Config: https://docs.nestjs.com/techniques/configuration
- Rate limiting: https://docs.nestjs.com/security/rate-limiting
- Hashing: https://docs.nestjs.com/security/encryption-and-hashing
- Hybrid apps: https://docs.nestjs.com/faq/hybrid-application
- Tests: https://docs.nestjs.com/fundamentals/testing

## reference/tooling.md

### Claims

- oxlint in new projects: https://docs.nestjs.com/migration-guide, https://raw.githubusercontent.com/nestjs/schematics/master/src/lib/application/files/ts/.oxlintrc.json, https://raw.githubusercontent.com/nestjs/schematics/master/src/lib/application/files/ts/package.json.template, https://raw.githubusercontent.com/nestjs/typescript-starter/master/package.json
- Type-aware rules: https://oxc.rs/docs/guide/usage/linter/type-aware.html, https://oxc.rs/docs/guide/usage/linter/rules/typescript/no-floating-promises.html
- Versions: https://registry.npmjs.org/oxlint/latest, https://registry.npmjs.org/@darraghor/eslint-plugin-nestjs-typed/latest
- nestjs-typed: https://raw.githubusercontent.com/darraghoriordan/eslint-plugin-nestjs-typed/main/src/configs/recommended.ts
- Decorator flags: https://raw.githubusercontent.com/nestjs/typescript-starter/master/tsconfig.json
