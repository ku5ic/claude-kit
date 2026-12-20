# express-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Version support: https://expressjs.com/en/support/
- Releases: https://github.com/expressjs/express/releases
- npm dist-tags: https://registry.npmjs.org/express
- Changelog: https://raw.githubusercontent.com/expressjs/express/master/History.md

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/express, https://github.com/expressjs/express/releases, https://expressjs.com/en/support/

- 5.3.0 (2026-10-09): `latest` on npm. Invalid body-parser `limit` values throw; `qs` and `proxy-addr` fixes. path-to-regexp 9 is out, and Express stays on 8. 5.x and 4.x are both supported, each in its latest release only.
- 4.22.3 (2026-09-14): `latest-4` on npm, with path-to-regexp 0.1.13 for CVE-2026-4867.
- 5.2.1 (2025-12-01) reverted 5.2.0's fix for CVE-2024-51999, which was rejected. The GitHub releases API answered 403, so the release pages and the npm registry stand in for it.

### Claims

- 5.3 default, support, Node 18: https://registry.npmjs.org/express, https://expressjs.com/en/support/
- Row gating, JavaScript and TypeScript left to their skills: kit choice, the pattern skill standard in `skills/meta-skill/reference/pattern-skill-content.md`

## reference/upgrades.md

### Claims

- body-parser 2.4.0 and 1.20.9: https://github.com/expressjs/body-parser/security/advisories/GHSA-27r3-jxmh-p828
- 5.3 `limit`: https://github.com/expressjs/express/releases/tag/v5.3.0, https://github.com/expressjs/body-parser/security/advisories/GHSA-v422-hmwv-36x6
- 5.3 `qs`, `proxy-addr`, `Content-Disposition`, and redirect HTML: https://github.com/expressjs/express/releases/tag/v5.3.0
- 5.2 redirect warning: https://github.com/expressjs/express/releases/tag/v5.2.0
- path-to-regexp 8.4.0: https://github.com/pillarjs/path-to-regexp/security/advisories/GHSA-27v5-c462-wpq7, https://github.com/pillarjs/path-to-regexp/security/advisories/GHSA-j3q9-mxjg-w52f
- 4.21.2 and 4.22.3: https://github.com/pillarjs/path-to-regexp/security/advisories/GHSA-rhx6-c78j-4q9w, https://github.com/pillarjs/path-to-regexp/security/advisories/GHSA-37ch-88jc-xwx2, https://github.com/expressjs/express/releases/tag/v4.22.3
- 4.21 `back`: https://github.com/expressjs/express/releases/tag/4.21.0
- 4.20 `depth` and `clearCookie`: https://github.com/expressjs/express/releases/tag/4.20.0
- CVE-2024-43796: https://github.com/expressjs/express/security/advisories/GHSA-qw6h-vgh9-j6wx
- CVE-2024-29041: https://github.com/expressjs/express/security/advisories/GHSA-rv95-896h-c2vc
- Every 5.0 row: https://expressjs.com/en/guide/migrating-5.html. Reserved characters: https://expressjs.com/en/guide/routing.html

## reference/anti-patterns.md

### Claims

- Redirects, input, brute force, cookies, `cookie-session`, Helmet, fingerprinting, ReDoS: https://expressjs.com/en/advanced/best-practice-security.html
- `res.location`, `res.sendFile`, `res.download`, `res.render`, `res.locals`, `res.clearCookie`: https://expressjs.com/en/5x/api/response/
- Untrusted `req.body`, `mergeParams`: https://expressjs.com/en/5x/api/express/
- Untrusted `req.query`, signed cookies, decoded `req.params`: https://expressjs.com/en/5x/api/request/
- Unreturned promises, three-argument handlers, `headersSent`, hanging requests, `next(err)` twice: https://expressjs.com/en/guide/error-handling.html, https://expressjs.com/en/4x/guide/error-handling.html, https://expressjs.com/en/guide/using-middleware.html
- `trust proxy`: https://expressjs.com/en/guide/behind-proxies.html
- Sub-app mount paths, `strict routing`, `app.get('env')`: https://expressjs.com/en/5x/api/application/
- `router.use` scope: https://expressjs.com/en/5x/api/router/
- `express-session` defaults, `MemoryStore`, secrets, `resave`: https://expressjs.com/en/resources/middleware/session.html
- multer: https://expressjs.com/en/resources/middleware/multer.html
- Sync calls, CPU work, `console.log`, `uncaughtException`, `NODE_ENV`, cluster state: https://expressjs.com/en/advanced/best-practice-performance.html
- Rules: https://typescript-eslint.io/rules/no-floating-promises/, https://makenowjust-labs.github.io/recheck/docs/usage/as-eslint-plugin, https://github.com/eslint-community/eslint-plugin-security/blob/main/docs/rules/detect-unsafe-regex.md, https://raw.githubusercontent.com/eslint-community/eslint-plugin-n/master/lib/rules/no-sync.js, https://eslint.org/docs/latest/rules/no-console

## reference/practices.md

### Claims

- Middleware order, `next('route')`, `next('router')`: https://expressjs.com/en/guide/using-middleware.html
- Error handlers last: https://expressjs.com/en/guide/error-handling.html
- Routers: https://expressjs.com/en/guide/routing.html
- Body limits, static files: https://expressjs.com/en/5x/api/express/
- `trust proxy`: https://expressjs.com/en/guide/behind-proxies.html, https://expressjs.com/en/resources/middleware/session.html
- Locals: https://expressjs.com/en/5x/api/response/, https://expressjs.com/en/5x/api/application/
- Session regeneration: https://expressjs.com/en/resources/middleware/session.html

## reference/tooling.md

### Claims

- Versions: https://registry.npmjs.org/eslint/latest, https://registry.npmjs.org/typescript-eslint/latest, https://registry.npmjs.org/eslint-plugin-security/latest, https://registry.npmjs.org/eslint-plugin-redos/latest, https://registry.npmjs.org/eslint-plugin-n/latest
- `eslint:recommended`: https://raw.githubusercontent.com/eslint/eslint/main/packages/js/src/configs/eslint-recommended.js
- `recommended-type-checked`: https://raw.githubusercontent.com/typescript-eslint/typescript-eslint/main/packages/eslint-plugin/src/configs/flat/recommended-type-checked.ts
- eslint-plugin-security: https://raw.githubusercontent.com/eslint-community/eslint-plugin-security/main/index.js
- eslint-plugin-redos: https://makenowjust-labs.github.io/recheck/docs/usage/as-eslint-plugin
- eslint-plugin-n: https://github.com/eslint-community/eslint-plugin-n/blob/master/README.md
