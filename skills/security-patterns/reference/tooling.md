# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| gitleaks 8.30 | The built-in config: provider rules plus `generic-api-key`, `private-key`, and `jwt`; its allowlist skips lockfiles, `node_modules`, and vendored directories. Security patches only now | None; add custom rules with `[extend] useDefault = true` | The `gitleaks` pre-commit hook (`gitleaks git --pre-commit --redact --staged --verbose`); `gitleaks git --redact` or `gitleaks/gitleaks-action@v3` in CI |
| trufflehog 3.100 | Every built-in detector, with live verification on; `--results` defaults to `verified,unverified,unknown` | `--results=verified,unknown`, and `--fail` for exit 183 on a finding | `trufflehog git file://. --results=verified,unknown --fail` |
| OSV-Scanner 2.7 | `scan source` finds lockfiles, SBOMs, and git directories, skipping `.gitignore`d files | `-r` to recurse | `osv-scanner scan source -r .`; exit 1 on a finding |
| Semgrep CE 1.187 | The `p/default` registry set, with rules per language | `p/owasp-top-ten`, and `--error`, since findings exit 0 without it | `semgrep scan --config p/default --error` |
| CodeQL 2.27 | The `default` suite: security queries at high or very-high precision | `security-extended`, which adds medium-precision queries | `github/codeql-action/init` with `queries: security-extended` |
| Ecosystem audits | Each checks the lockfile or module graph against its ecosystem's advisories | None | `npm audit --audit-level=moderate`, `pip-audit -r requirements.txt` (2.10), `bundle-audit check --update` (0.9.3), `govulncheck ./...` (1.10), `cargo audit` |
