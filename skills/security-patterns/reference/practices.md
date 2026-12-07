# Practices

Contents: finding severity, built-in protection, input validation, middleware order, headers and CSP (nonces, `'strict-dynamic'`, hashes, leaving `'unsafe-inline'`), sessions and JWTs, refresh rotation, CSRF on bearer APIs, `__Host-` cookies, supply chain (lockfile, update bot, audits, OSV-Scanner, SLSA, install scripts, provenance), and secrets (history, detection, rotation).

## A security finding's severity

`info`. Kit choice. `failure` is exploitable, a direct leak of credentials, or missing CSRF on an authenticated state-changing endpoint. `warning` is mitigated but weak, such as a CSP with `'unsafe-inline'`, or a pattern that becomes exploitable if misused. `info` is a hardening opportunity, not exploitable now.

## The framework's built-in protection

`info`. Use the framework's own CSRF protection, default output encoding, CSP support, and validators before building one. Built-in defenses are maintained by the framework's authors; configure them explicitly rather than trusting defaults.

## Input validated at the route's entry

`info`. Validate the body, query, and headers with the framework's validators or a schema validator where the request enters, before the handler runs, and on the server even when the browser checks the same fields. Reject an invalid request; don't go on with partly validated data, and don't trust the `Content-Type` header.

## Middleware order

`info`. Middleware that sets security headers runs first, sessions load before authentication, and CSRF checks run before any handler that mutates.

## Security headers

`info`. Set them explicitly on every response: `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `Strict-Transport-Security`, and the CSP `frame-ancestors` directive over `X-Frame-Options`. Turn `X-XSS-Protection` off with `0`, since it can create XSS in safe sites.

## `script-src 'nonce-{RANDOM}' 'strict-dynamic'; object-src 'none'; base-uri 'none'`

`info`. A strict CSP built on nonces or hashes is the current practice; an allowlist policy is hard to get right. A server-rendered app generates a fresh, unpredictable nonce per response and puts it in `script-src` and on every trusted `<script>` its templates write.

## `'strict-dynamic'`

`info`. It lets a trusted script load further scripts that carry no nonce, which bundler-emitted dynamic loads need. It also trusts any script those scripts create from an XSS source, so it weakens the policy where a trusted script builds `<script>` elements from input.

## `'sha256-...'` hashes

`info`. A static page uses a hash-based policy (`sha256-`, `sha384-`, `sha512-`). Any change inside the script, whitespace included, breaks its hash, and an external script must carry the matching `integrity` attribute.

## Migrating off `'unsafe-inline'`

`info`. Add the nonce or hash to the same directive, and keep `'unsafe-inline'` only as a fallback for older browsers, which ignore it in a directive that has a nonce or hash. Roll a new policy out with `Content-Security-Policy-Report-Only` first.

## A server-managed session over a JWT

`info`. Kit choice. A single-tenant first-party login uses a plain server-managed session, not a JWT; keep JWTs for genuinely stateless contexts, such as token federation across services.

## A bearer JWT in memory

`info`. Kit choice. A short-lived session's bearer JWT may live in memory (module scope), never in web storage.

## Refresh token rotation

`info`. When a JWT is the right call, rotate the refresh token on every use, revoke any reused refresh token as theft, and persist per-token state for revocation. RFC 9700 requires a public client's refresh tokens to be sender-constrained or rotated.

## A bearer-token API and CSRF

`info`. An API that takes its token in `Authorization: Bearer ...`, not a cookie, isn't directly CSRF-vulnerable. Review it for token theft, such as XSS reading web storage, and replay instead.

## `__Host-` on the session cookie

`info`. A `__Host-` cookie must be `Secure`, with no `Domain` and `Path=/`, so a subdomain can't set or overwrite it. Use it for session IDs, and `__Secure-` only where subdomains must share the cookie.

## A lockfile

`info`. Commit the lockfile, so each dependency stays at the version it was tested with.

## An update bot

`info`. Kit choice. Keep Dependabot, Renovate, or an equivalent enabled or acknowledged, over updating dependencies by hand.

## Dependency audit findings

`info`. Kit choice. Flag `npm audit`, `pnpm audit`, `pip-audit`, `bundler-audit`, `govulncheck`, or `cargo audit` findings at moderate or above.

## An unexpected package in the manifest

`info`. Check new and transitive dependencies for unexpected scoped packages and typosquats before adopting them.

## The ecosystem audit and OSV-Scanner

`info`. Run both: the ecosystem's own audit for fast feedback, and OSV-Scanner across ecosystems. `npm audit` checks the lockfile's resolved packages against the registry's advisories, which only flags advisories triaged into the npm advisories feed. OSV-Scanner queries the OSV database, which aggregates the GitHub, PyPI, Go, and Rust advisory databases among others, with more findings to triage.

## SLSA build levels

`info`. SLSA 1.2 grades build provenance. Build L0 is no requirements. L1 means provenance exists and documents the build; it's trivial to bypass or forge, so it catches mistakes, not an adversary. L2 means a hosted build platform signs the provenance. L3 means a hardened build platform, with isolation between runs and signing secrets protected from user-defined steps. A build on GitHub Actions with artifact attestations reaches L2. SLSA 1.2 also has a Source track, L1 version controlled through L4 two-party review. Use the levels in a supply-chain review, or when a build pipeline must resist compromise.

## A package's install scripts

`info`. A package's `preinstall`, `install`, and `postinstall` scripts run on install, before npm 12 and wherever they're approved. npm's docs call compilation for the target architecture the only valid use of `install` or `preinstall`, so read any other install script before adopting the package.

## Provenance

`info`. npm provenance links a published version to its source repo and build, signed through Sigstore, and `npm audit signatures` verifies it. It says where the package came from, never that its code is safe.

## A secret in history: rotate, don't redact

`info`. A secret in history that anyone outside the trust boundary could see is compromised, and rotation is the only remediation. Revoke the old credential at the issuer and issue a new one, update every consumer (deployment configs, CI secrets, local `.env` files), then optionally rewrite history with `git filter-repo`, which is cosmetic and destructive (`skills/kit-rules/reference/workflow.md` section 2). Add a pre-commit gitleaks hook to prevent a repeat.

## Secret detection in pre-commit and CI

`info`. Run gitleaks as a pre-commit hook and in CI on every PR, and trufflehog where live verification of a found credential helps. Turn on GitHub secret scanning push protection at the repo or org level: it's off by default for repositories, needs Secret Protection on private ones, blocks pushes matching supported patterns, and lets users with write access bypass it with a reason.

## Rotation and short-lived credentials

`info`. Use short-lived credentials wherever the platform offers them, such as cloud IAM roles, OIDC federation, or dynamic secrets. Rotate a long-lived secret through an automated workflow, at once on suspected exposure and on personnel changes, at a frequency set by its privilege, exposure, and the provider's lease policy rather than a fixed calendar.
