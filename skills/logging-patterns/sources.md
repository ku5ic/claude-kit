# logging-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- OWASP Logging Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
- OWASP Logging Vocabulary: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Vocabulary_Cheat_Sheet.html
- CWE-117: https://cwe.mitre.org/data/definitions/117.html; CWE-532: https://cwe.mitre.org/data/definitions/532.html
- Twelve-Factor logs: https://12factor.net/logs
- OpenTelemetry logs: https://opentelemetry.io/docs/specs/otel/logs/
- Specification releases: https://github.com/open-telemetry/opentelemetry-specification/releases
- Semantic conventions releases: https://github.com/open-telemetry/semantic-conventions/releases

### Version notes

Checked: 2026-12-20 against https://github.com/open-telemetry/semantic-conventions/releases, https://github.com/open-telemetry/opentelemetry-specification/releases and https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html

- Semantic conventions 1.46.0 (2026-12-14), specification 1.64.0 (2026-12-18); neither changes a log attribute. The logs data model is stable.
- Rewritten for every language on 2026-12-02; the Python stdlib `logging` and structlog entries moved to python-patterns.
- OWASP Top 10 2025 files logging under A09:2025, Security Logging and Alerting Failures.

### Claims

- Default semconv 1.46 and the stable data model: https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.46.0, https://opentelemetry.io/docs/specs/otel/logs/data-model/

## reference/upgrades.md

### Claims

- semconv rows: https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.40.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.31.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.30.0, https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.24.0
- Specification rows: https://github.com/open-telemetry/opentelemetry-specification/releases/tag/v1.42.0, https://github.com/open-telemetry/opentelemetry-specification/releases/tag/v1.41.0

## reference/anti-patterns.md

### Claims

- Secrets and session IDs: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html, https://cheatsheetseries.owasp.org/cheatsheets/Logging_Vocabulary_Cheat_Sheet.html, https://cwe.mitre.org/data/definitions/532.html
- Log injection: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html, https://cwe.mitre.org/data/definitions/117.html
- Plain-text format: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html, https://opentelemetry.io/docs/concepts/signals/logs/
- Interaction identifier, web-accessible logs: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
- Debug logging in production: https://cwe.mitre.org/data/definitions/532.html
- Rules: https://codeql.github.com/codeql-query-help/python/py-clear-text-logging-sensitive-data/, https://codeql.github.com/codeql-query-help/csharp/cs-log-forging/, https://codeql.github.com/codeql-query-help/python/py-log-injection/, https://codeql.github.com/codeql-query-help/java/java-sensitive-log/

## reference/practices.md

### Claims

- Security events and their vocabulary: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html, https://cheatsheetseries.owasp.org/cheatsheets/Logging_Vocabulary_Cheat_Sheet.html
- stdout: https://12factor.net/logs
- Trace context: https://opentelemetry.io/docs/specs/otel/logs/data-model/, https://opentelemetry.io/docs/specs/otel/compatibility/logging_trace_context/
- ISO 8601 with UTC offset: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Vocabulary_Cheat_Sheet.html
- Severities: https://opentelemetry.io/docs/specs/otel/logs/data-model/
- Exceptions: https://opentelemetry.io/docs/specs/semconv/exceptions/exceptions-logs/

## reference/tooling.md

### Claims

- CodeQL suites: https://raw.githubusercontent.com/github/codeql/main/misc/suite-helpers/code-scanning-selectors.yml, https://docs.github.com/en/code-security/code-scanning/managing-your-code-scanning-configuration/codeql-query-suites, and each query's help page under https://codeql.github.com/codeql-query-help/
