# Practices

## A security finding's severity

`info`. Kit choice. `failure` is exploitable, a direct leak of credentials, or missing CSRF on an authenticated state-changing endpoint. `warning` is mitigated but weak, such as a CSP with `'unsafe-inline'`, or a pattern that becomes exploitable if misused. `info` is a hardening opportunity, not exploitable now.

## A server-managed session over a JWT

`info`. Kit choice. A single-tenant first-party login uses a plain server-managed session, not a JWT; keep JWTs for genuinely stateless contexts, such as token federation across services.

## A bearer JWT in memory

`info`. Kit choice. A short-lived session's bearer JWT may live in memory (module scope), never in web storage.

## An update bot

`info`. Kit choice. Keep Dependabot, Renovate, or an equivalent enabled or acknowledged, over updating dependencies by hand.

## Dependency audit findings

`info`. Kit choice. Flag `npm audit`, `pnpm audit`, `pip-audit`, `bundler-audit`, `govulncheck`, or `cargo audit` findings at moderate or above.

## SLSA build levels

`info`. SLSA 1.2 grades build provenance. Build L0 is no requirements. L1 means provenance exists and documents the build; it's trivial to bypass or forge, so it catches mistakes, not an adversary. L2 means a hosted build platform signs the provenance. L3 means a hardened build platform, with isolation between runs and signing secrets protected from user-defined steps. A build on GitHub Actions with artifact attestations reaches L2. SLSA 1.2 also has a Source track, L1 version controlled through L4 two-party review. Use the levels in a supply-chain review, or when a build pipeline must resist compromise.
