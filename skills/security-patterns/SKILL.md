---
name: security-patterns
description: Security checks for injection, XSS, auth, sessions, CSRF, CSP, secrets, CVEs, and LLM agents. Load before writing or reviewing code that handles auth, secrets, input, or a model, however small.
---

# Security patterns

Default assumption: the OWASP Top 10 2025, OWASP ASVS 5.0, and the OWASP Top 10 for LLM Applications 2026, per the OWASP project pages, and CSP Level 3, per the W3C Working Draft.

Every entry holds in any language and framework; code in one also follows that stack's pattern skill. A row or entry that names a browser, tool, or standard version applies at or above it.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Writing or reviewing code that handles auth, sessions, cookies, secrets, or input, runs a shell command, reads a path, parses XML or serialized data, calls an LLM or runs an agent, setting a CSP, CORS, or security headers, rating a security finding, or handling a dependency or a leaked secret | [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Upgrading npm, gitleaks, trufflehog, OSV-Scanner, or CodeQL, or moving to a newer standard | [reference/upgrades.md](reference/upgrades.md) |
| Running or configuring gitleaks, trufflehog, OSV-Scanner, Semgrep, CodeQL, or a dependency audit | [reference/tooling.md](reference/tooling.md) |
