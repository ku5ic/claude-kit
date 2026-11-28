# nestjs-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Migration guide: https://docs.nestjs.com/migration-guide
- 11 migration guide: https://docs.nestjs.com/v11/migration-guide
- npm dist-tags: https://registry.npmjs.org/@nestjs/core
- Detection, `main.ts` and the CLI: https://docs.nestjs.com/first-steps and https://docs.nestjs.com/cli/overview

### Version notes

Checked: 2026-11-28 against https://registry.npmjs.org/@nestjs/core

- 12.6.3 (2026-11-26): `latest`. 12.0.0 shipped 2026-08-27. ESM-only, Node 20.19 or 22.12 and later.
- 11.2.12: `legacy`. 11.0.0 shipped 2025-01-20, with Express 5 and Fastify 5.

## reference/building-blocks.md

### Claims

- The request lifecycle: https://docs.nestjs.com/faq/request-lifecycle
- Scopes: https://docs.nestjs.com/fundamentals/injection-scopes
- Lifecycle hooks and shutdown: https://docs.nestjs.com/fundamentals/lifecycle-events
- Circular dependencies: https://docs.nestjs.com/fundamentals/circular-dependency
- Validation: https://docs.nestjs.com/techniques/validation and https://docs.nestjs.com/pipes
- `errorFormat` and `StandardSchemaValidationPipe`: https://docs.nestjs.com/migration-guide
- Config: https://docs.nestjs.com/techniques/configuration
- Serialization: https://docs.nestjs.com/techniques/serialization
- Rate limiting: https://docs.nestjs.com/security/rate-limiting
- Standalone apps: https://docs.nestjs.com/standalone-applications
- Tests: https://docs.nestjs.com/fundamentals/testing

## reference/upgrades.md

### Claims

- 11 to 12: https://docs.nestjs.com/migration-guide
- 12.1 security headers and CSRF: https://docs.nestjs.com/security/helmet and https://docs.nestjs.com/security/csrf
- 10 to 11: https://docs.nestjs.com/v11/migration-guide and https://github.com/nestjs/nest/releases/tag/v11.0.0

## reference/anti-patterns.md

### Claims

- CORS: https://docs.nestjs.com/security/cors
- Serialization: https://docs.nestjs.com/techniques/serialization
- `whitelist`: https://docs.nestjs.com/techniques/validation
- CSRF: https://docs.nestjs.com/security/csrf
- Security headers: https://docs.nestjs.com/security/helmet
- `@Res()`: https://docs.nestjs.com/controllers
- Request scope: https://docs.nestjs.com/fundamentals/injection-scopes
- `forwardRef`: https://docs.nestjs.com/fundamentals/circular-dependency
- Global pipes: https://docs.nestjs.com/pipes
