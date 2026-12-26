# Categories

- **State management**: local state that should be lifted, global state that should be local, derived state stored instead of computed
- **Security debt**: authn/authz gaps, input validation, exposed secrets, dependency CVEs (if easy to check)
- **Observability debt**: silently swallowed errors, no logging on critical paths, no telemetry where it matters
- **Dead code and duplication**: unused exports, and copies of one thing along a stable axis (copies with divergent lifecycles are correct, per `skills/kit-rules/reference/change.md` section 8). Each finding names the pattern `skills/engineering-fundamentals/reference/design-patterns.md` gives for its signal.
- **Metric thresholds breached**: the numbers in `skills/engineering-fundamentals/reference/metric-thresholds.md` for code and `skills/engineering-fundamentals/reference/design-integrity.md` for structure; lines and complexity come from `files.tsv`, the rest from reading. Each is a smell, not a failure; the audit's value is correlating these with the commits and fixes in `files.tsv`.
