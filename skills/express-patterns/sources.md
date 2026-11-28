# express-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Version support: https://expressjs.com/en/support/
- Releases: https://api.github.com/repos/expressjs/express/releases/latest
- npm dist-tags: https://registry.npmjs.org/express

### Version notes

Checked: 2026-11-28 against https://api.github.com/repos/expressjs/express/releases/latest

- 5.3.0 (2026-10-09): `latest` on npm. Invalid body-parser `limit` values throw.
- 4.22.3 (2026-09-14): `latest-4` on npm. 4.x is still supported.
- 5.2.1 reverted 5.2.0's fix for CVE-2024-51999, which was rejected.

## reference/routing.md

### Claims

- Middleware: https://expressjs.com/en/guide/using-middleware.html
- Error handlers and `NODE_ENV`: https://expressjs.com/en/guide/error-handling.html
- Async errors in 5: https://expressjs.com/en/guide/migrating-5.html
- Routers: https://expressjs.com/en/guide/routing.html and https://expressjs.com/en/5x/api/express/
- Body parsing and static files: https://expressjs.com/en/5x/api/express/
- 5.3 `limit`: https://raw.githubusercontent.com/expressjs/express/master/History.md
- Behind a proxy: https://expressjs.com/en/guide/behind-proxies.html
- Locals: https://expressjs.com/en/5x/api/response/ and https://expressjs.com/en/5x/api/application/

## reference/upgrades.md

### Claims

- Every row: https://expressjs.com/en/guide/migrating-5.html

## reference/anti-patterns.md

### Claims

- Redirects, input, brute force, cookies, MemoryStore, Helmet, ReDoS: https://expressjs.com/en/advanced/best-practice-security.html
- Synchronous calls, `console.log`, `uncaughtException`, `NODE_ENV`: https://expressjs.com/en/advanced/best-practice-performance.html
- `.catch(next)`: https://expressjs.com/en/guide/migrating-5.html
