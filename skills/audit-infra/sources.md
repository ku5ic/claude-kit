# audit-infra sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Trivy misconfiguration scan: https://trivy.dev/latest/docs/scanner/misconfiguration/
- Kubernetes Pod Security Standards, Baseline: https://kubernetes.io/docs/concepts/security/pod-security-standards/

### Version notes

Checked: 2026-12-22 against the Baseline policy and by running trivy 0.77.0. With `--skip-check-update`, trivy falls back to its embedded checks. It downloads a registry module that a `.tf` file names.
