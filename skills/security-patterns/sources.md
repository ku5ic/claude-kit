# security-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

OWASP-X below is `https://cheatsheetseries.owasp.org/cheatsheets/X_Cheat_Sheet.html`, checked against its source at `https://raw.githubusercontent.com/OWASP/CheatSheetSeries/master/cheatsheets/X_Cheat_Sheet.md`.

## SKILL.md

### References

- OWASP Top 10 2025: https://top10.owasp.org/2025
- OWASP ASVS: https://owasp.org/www-project-application-security-verification-standard/, https://github.com/OWASP/ASVS/releases
- OWASP Cheat Sheet Series: https://cheatsheetseries.owasp.org/
- W3C CSP Level 3: https://www.w3.org/TR/CSP3/
- MDN Web Security: https://developer.mozilla.org/en-US/docs/Web/Security
- MDN CSP: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CSP
- MDN Set-Cookie: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie
- MDN CORS: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS
- RFC 9110: https://www.rfc-editor.org/rfc/rfc9110.html
- RFC 9700: https://www.rfc-editor.org/rfc/rfc9700.html
- OWASP Top 10 for LLM Applications 2026: https://genai.owasp.org/resource/owasp-genai-llm-top-10-2026/, https://raw.githubusercontent.com/GenAI-Security-Project/GenAI-LLM-Top10/main/README.md

### Version notes

Checked: 2026-12-20 against https://top10.owasp.org/2025, https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release, https://www.w3.org/TR/CSP3/, and the tool release pages in tooling.md's Claims

- OWASP Top 10 2025 current; ASVS 5.0.0 (2025-05-30); CSP Level 3 still a W3C Working Draft. SLSA 1.2 current, with a Source track.
- 2026-12-22: added shell commands, file paths, deserializers, XML parsers, regexes, random values, cipher modes, and six LLM and agent entries; locked installs and dependency confusion; branch-scan flags for gitleaks, trufflehog, OSV-Scanner, and Semgrep. Every entry made language-agnostic: the SQL example, the HTML and string-as-code sinks, the audit feed, provenance, and install scripts lost their language and npm specifics. The OWASP Top 10 for LLM Applications 2026 (published 2026-08-03 per its resource page, 2026-08-04 per the repo README) replaced the 2025 edition.
- 2026-12-02: rewritten to the pattern skill standard and made language and framework agnostic. `frontend.md`, `backend-django.md`, `backend-node.md`, `dependencies.md`, and `secrets.md` went into the four standard files, each framework entry rewritten as a generic rule; the severity rubric moved to practices.md as a kit choice. Corrected: session cookies prefer `SameSite=Strict`, RFC 9110's safe methods include TRACE, OSV lists no Ruby advisory database, push protection is off by default for repositories, rotation follows risk rather than a 90-day calendar, and npm 12 blocks install scripts. Cut: the N+1 half of the Django query entry, which django-patterns `reference/practices.md` holds; the Django 6.0 CSP middleware specifics, which are now the generic built-in-protection practice.
- 2026-11-26: `SameSite` alone isn't a CSRF defense, the custom header can be any name, and all three simple content types count.

### Claims

- Top 10 2025 categories: https://top10.owasp.org/2025
- ASVS 5.0.0 released 2025-05-30: https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release
- CSP Level 3 a Working Draft: https://www.w3.org/TR/CSP3/
- LLM Top 10 2026 current ("Current release: 2026"): https://raw.githubusercontent.com/GenAI-Security-Project/GenAI-LLM-Top10/main/README.md

## reference/upgrades.md

### Claims

- CodeQL CLI 2.27.7: https://github.com/github/codeql-cli-binaries/releases/tag/v2.27.7
- OSV-Scanner 2.8.0: https://github.com/google/osv-scanner/releases/tag/v2.8.0
- npm 12.0.0 install scripts blocked: https://github.com/npm/cli/releases/tag/v12.0.0
- Top 10 2025 A03, SSRF into A01, A10 new: https://top10.owasp.org/2025/0x00_2025-Introduction
- ASVS 5.0: https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release
- OSV-Scanner 2.0.0 flags: https://github.com/google/osv-scanner/blob/main/docs/migration-guide.md, https://github.com/google/osv-scanner/releases/tag/v2.0.0
- trufflehog 3.86.0 `--results`: https://github.com/trufflesecurity/trufflehog/releases/tag/v3.86.0
- npm 11.0.0 `--ignore-scripts` and the audit endpoint: https://github.com/npm/cli/releases/tag/v11.0.0
- gitleaks 8.19.0: https://github.com/gitleaks/gitleaks/releases/tag/v8.19.0; hidden from `--help`: https://github.com/gitleaks/gitleaks
- npm 12.0.0, `allow-git` and `allow-remote` default to `none`: https://github.com/npm/cli/releases/tag/v12.0.0

## reference/anti-patterns.md

### Claims

- SQL concatenation, admin-only and stored input, identifiers from a fixed list: OWASP-SQL_Injection_Prevention; CodeQL queries: https://codeql.github.com/codeql-query-help/javascript/js-sql-injection/ and the `py`, `java`, `go` pages
- Untrusted HTML in a sink: OWASP-Cross_Site_Scripting_Prevention ("OWASP recommends DOMPurify"), OWASP-DOM_based_XSS_Prevention (`textContent`, `outerHTML`); CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-xss/, https://codeql.github.com/codeql-query-help/javascript/js-xss-through-dom/
- A string run as code: OWASP-DOM_based_XSS_Prevention, Rule 3
- A user-supplied URL: OWASP-Cross_Site_Scripting_Prevention ("Allow-list http and HTTPS URLs only"); CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-incomplete-url-scheme-check/
- A redirect: OWASP-Unvalidated_Redirects_and_Forwards; CodeQL redirect query pages under https://codeql.github.com/codeql-query-help/
- Server-side request forgery: OWASP-Server_Side_Request_Forgery_Prevention
- Web storage: OWASP-Session_Management ("Do not store authentication tokens...")
- CSRF: OWASP-Cross-Site_Request_Forgery_Prevention (built-in protection, Fetch Metadata with the mandatory fallback, `SameSite` as defense in depth, simple content types, custom header); "not fully protected on older browsers": could not verify, kept; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-missing-token-validation/
- A state-changing `GET`: RFC 9110 section 9.2.1; OWASP-Cross-Site_Request_Forgery_Prevention ("will not stop it")
- Naive double-submit, `Origin: null`: OWASP-Cross-Site_Request_Forgery_Prevention
- `'unsafe-inline'`, `'unsafe-eval'`, a reused nonce: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CSP; the header on every response: OWASP-Content_Security_Policy
- CORS: OWASP-HTTP_Headers (credentialed `*`, `null`, `Vary: Origin`); https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-cors-misconfiguration-for-credentials/
- A hardcoded secret: OWASP-Software_Supply_Chain_Security ("secrets should never be committed"); gitleaks rules: https://github.com/gitleaks/gitleaks/blob/master/config/gitleaks.toml
- Cookie attributes: OWASP-Session_Management; https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie (`SameSite=None` needs `Secure`); CodeQL cookie query pages under https://codeql.github.com/codeql-query-help/
- Session fixation, a session ID in the URL: OWASP-Session_Management
- JWT `alg`, keys from the header, HMAC secret (its length: RFC 7518 section 3.2, https://www.rfc-editor.org/rfc/rfc7518.txt), `iss` and `aud`, short expiry, deny list and status list: OWASP-JSON_Web_Token; "never trust decoded claims as auth" and a missing `exp` as `failure`: kit rules, kept from the earlier version; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-jwt-missing-verification/
- Object-level permission: OWASP-Insecure_Direct_Object_Reference_Prevention
- Mass assignment: OWASP-Mass_Assignment
- More fields than the caller may see: could not verify, kept from the earlier version
- Error details: OWASP-Error_Handling
- Uploads: OWASP-File_Upload; the size limit at both layers: could not verify, kept
- Body size limits: OWASP-Input_Validation
- Auth throttling and generic responses: OWASP-Authentication
- Password hashing: OWASP-Password_Storage
- The `Host` header, CR and LF: OWASP-Input_Validation
- A shell command (library API first, separate arguments, `--`, allowlist, separation isn't validation): OWASP-OS_Command_Injection_Defense; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-command-line-injection/ and the `py`, `java`, `go/command-injection` pages
- A file path (no `../` stripping, absolute second argument, resolve and contain, archive entries): OWASP-Path_Traversal_Prevention; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-path-injection/ and the `py`, `java`, `go` pages
- A native deserializer (native formats, safe loader, data choosing the type, can't be secured): OWASP-Deserialization; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-unsafe-deserialization/ and the `py`, `java` pages
- XML (local files, SSRF, resources; DTDs, XInclude, unsupported settings, partial hardening): OWASP-XML_External_Entity_Prevention; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-xxe/ and the `py`, `java` pages
- A regex (evil regex, input-built pattern): https://owasp.org/www-community/attacks/Regular_expression_Denial_of_Service_-_ReDoS; the fix ("remove the ambiguity", short strings): https://codeql.github.com/codeql-query-help/javascript/js-redos/; CodeQL `js/polynomial-redos`, `py/redos` pages
- A non-cryptographic generator, UUID randomness: OWASP-Cryptographic_Storage; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-insecure-randomness/
- ECB, GCM and CCM, Encrypt-then-MAC: OWASP-Cryptographic_Storage; CodeQL: https://codeql.github.com/codeql-query-help/javascript/js-weak-cryptographic-algorithm/ and the `py`, `java` pages
- Untrusted text in a system prompt: https://codeql.github.com/codeql-query-help/javascript/js-system-prompt-injection/ ("bypassing intended restrictions"); OWASP-LLM_Prompt_Injection_Prevention (trusted instructions separate, labels no boundary)
- Model output to a sink: OWASP-LLM_Prompt_Injection_Prevention ("Treat model output as untrusted at every downstream use", keyword filtering); https://genai.owasp.org/llmrisk/llm052025-improper-output-handling/ (parameterized queries, context-aware output encoding)
- Agent tools and approval: OWASP-AI_Agent_Security (minimum tools, authorization outside the agent's context, approval bound to the exact action); OWASP-LLM_Prompt_Injection_Prevention (a review prompt doesn't stop execution)
- A secret in a prompt or context: https://genai.owasp.org/llmrisk/llm072025-system-prompt-leakage/ ("should not be considered a secret, nor should it be used as a security control", externalize it); OWASP-AI_Agent_Security ("Minimize sensitive data in agent context")
- Client history and repo agent settings: OWASP-LLM_Prompt_Injection_Prevention (history untrusted, re-check authorization at execution time); OWASP-AI_Agent_Security (settings files committed to a repository)
- Agent limits: OWASP-AI_Agent_Security (Denial of Wallet, token, cost, retry, and tool-chain limits, costs per session and user)

## reference/practices.md

### Claims

- Severity: kit choice, `skills/report-format` and the earlier version of this skill
- The framework's built-in protection: OWASP-Cross-Site_Request_Forgery_Prevention ("maintained by the framework authors"), OWASP-Cross_Site_Scripting_Prevention (default output encoding), OWASP-Authorization ("explicit configuration should be preferred")
- Input at the route's entry: OWASP-Input_Validation; `Content-Type` untrusted: OWASP-File_Upload; "before the handler": could not verify, kept
- Middleware order: could not verify, kept from the earlier version
- Security headers: OWASP-HTTP_Headers; `frame-ancestors`: OWASP-Content_Security_Policy
- Strict CSP, nonces, `'strict-dynamic'`, hashes and `integrity`, migrating, report-only: https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CSP; OWASP-Content_Security_Policy
- A server-managed session over a JWT: kit choice; OWASP-JSON_Web_Token ("consider if they are really necessary")
- A bearer JWT in memory: kit choice, kept from the earlier version
- Refresh token rotation: RFC 9700 section 2.2.2
- A bearer-token API and CSRF: could not verify, kept from the earlier version
- `__Host-`: OWASP-Session_Management; https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie
- A lockfile: OWASP-Software_Supply_Chain_Security ("limit the application's dependencies to a specific version")
- A locked install: OWASP-NPM_Security (a plain install compensates from the manifest; "Any inconsistency will abort the installation"), generalized from npm and Yarn
- Dependency confusion: OWASP-NPM_Security (scoped names, the registry in config, reserved names), generalized from npm
- An update bot: kit choice, kept from the earlier version
- Audit findings at moderate or above: kit choice, kept
- Unexpected packages and typosquats: could not verify, kept; an AI-suggested package: OWASP-NPM_Security ("before installing any AI-suggested package to confirm it exists")
- An ecosystem audit and OSV: https://docs.npmjs.com/cli/v12/commands/npm-audit, generalized; https://google.github.io/osv.dev/data/
- SLSA: https://slsa.dev/spec/v1.2/build-track-basics, https://slsa.dev/spec/v1.2/source-requirements; GitHub attestations at L2: https://docs.github.com/en/actions/concepts/security/artifact-attestations; "trivial to bypass or forge": could not verify, kept
- Install scripts, compiling as the one valid use: https://docs.npmjs.com/cli/v12/using-npm/scripts, generalized
- Provenance: https://docs.npmjs.com/generating-provenance-statements, generalized
- Rotate, don't redact: OWASP-Secrets_Management, section 9.2; the destructive rewrite: `skills/kit-rules/reference/workflow.md` section 2
- Secret detection: OWASP-Secrets_Management, section 8.1; https://github.com/gitleaks/gitleaks; https://github.com/trufflesecurity/trufflehog; push protection: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
- Rotation and short-lived credentials: OWASP-Secrets_Management, sections 2.4 and 3.2.2; rotation on personnel changes: could not verify, kept

## reference/tooling.md

### Claims

- gitleaks 8.30.1 (2026-03-21), security patches only, the pre-commit hook, default rules and allowlist: https://github.com/gitleaks/gitleaks, https://github.com/gitleaks/gitleaks/blob/master/.pre-commit-hooks.yaml, https://github.com/gitleaks/gitleaks/blob/master/config/gitleaks.toml; the action: https://github.com/gitleaks/gitleaks-action
- trufflehog 3.100.2 (2026-12-17), `--results`, `--fail` exit 183: https://github.com/trufflesecurity/trufflehog
- OSV-Scanner 2.8.0 (2026-12-17), `-r`, exit codes: https://google.github.io/osv-scanner/usage/scan-source, https://google.github.io/osv-scanner/output/
- Semgrep 1.190.0 (2026-12-17), `--error`: https://docs.semgrep.dev/customize-semgrep-ce; `--baseline-commit` and its abort on unstaged changes: https://docs.semgrep.dev/cli-reference
- Branch scans: gitleaks `--log-opts` and `dir` on a file: https://raw.githubusercontent.com/gitleaks/gitleaks/v8.30.1/README.md; trufflehog `--since-commit` from the merge base, staged but not unstaged changes: https://raw.githubusercontent.com/trufflesecurity/trufflehog/v3.100.2/pkg/sources/git/git.go; OSV-Scanner `-L`: https://raw.githubusercontent.com/google/osv-scanner/v2.8.0/cmd/osv-scanner/scan/source/command.go
- CodeQL 2.27.7 (2026-12-14), the suites: https://docs.github.com/en/code-security/code-scanning/managing-your-code-scanning-configuration/codeql-query-suites
- pip-audit 2.10.1: https://github.com/pypa/pip-audit; bundler-audit 0.9.3: https://rubygems.org/gems/bundler-audit; govulncheck 1.11.0: https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck; npm audit: https://docs.npmjs.com/cli/v12/commands/npm-audit; cargo-audit: https://github.com/rustsec/rustsec/blob/main/cargo-audit/README.md
