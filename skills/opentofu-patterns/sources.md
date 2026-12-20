# opentofu-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- OpenTofu docs: https://opentofu.org/docs/
- OpenTofu releases and changelogs: https://github.com/opentofu/opentofu/releases, https://github.com/opentofu/opentofu/blob/v1.13/CHANGELOG.md
- Terraform language docs: https://developer.hashicorp.com/terraform/language
- Terraform releases: https://github.com/hashicorp/terraform/releases

### Version notes

Checked: 2026-12-20 against https://github.com/opentofu/opentofu/releases and https://github.com/hashicorp/terraform/releases

- OpenTofu 1.13.12 (2026-12-17); 1.13 supported until 2027-08-01, 1.12 (1.12.14) until 2027-02-01. 1.14 unreleased. The unversioned and v1.13 what's-new pages answer 404, so the changelogs are the release source.
- Terraform 1.17.3 (2026-12-02), for the Terraform rows only.
- 2026-12-02: rewritten to the pattern skill standard. The topic files went into the four standard files; the `kit run-checks` and bash-guard lines were cut as kit routing, which `skills/kit-rules/reference/workflow.md` owns.

### Claims

- OpenTofu 1.13 current: https://github.com/opentofu/opentofu/releases, https://opentofu.org/blog/opentofu-1-13-0/

## reference/upgrades.md

### Claims

- `winrm` removed in 1.13, deprecated in 1.12, SSH instead: https://github.com/opentofu/opentofu/blob/v1.13/CHANGELOG.md, https://github.com/opentofu/opentofu/blob/v1.12/CHANGELOG.md
- `lifecycle { destroy = false }` and `prevent_destroy` referring to symbols, 1.12: https://github.com/opentofu/opentofu/blob/v1.12/CHANGELOG.md, https://opentofu.org/docs/v1.12/intro/whats-new/
- Terraform `destroy = false` on resources, 1.16.0: https://github.com/hashicorp/terraform/blob/v1.16/CHANGELOG.md
- Terraform `lifecycle` takes literals only: https://developer.hashicorp.com/terraform/language/block/resource
- `import` `identity`, 1.12, not every type: https://github.com/opentofu/opentofu/blob/v1.12/CHANGELOG.md, https://opentofu.org/docs/language/import/
- `enabled` in `lifecycle`, 1.11, `null` when false, migration from `count` with no `moved` block: https://opentofu.org/docs/language/meta-arguments/enabled/
- Ephemeral values 1.11: https://opentofu.org/blog/opentofu-1-11-0/; state and plan handling: https://opentofu.org/docs/language/values/variables/; allowed contexts: https://opentofu.org/docs/language/ephemerality/; Terraform 1.10: https://github.com/hashicorp/terraform/blob/v1.10/CHANGELOG.md
- `s3` locking without DynamoDB, 1.10: https://github.com/opentofu/opentofu/blob/v1.10/CHANGELOG.md; DynamoDB kept in OpenTofu: https://opentofu.org/docs/language/settings/backends/s3/; deprecated in Terraform 1.11: https://github.com/hashicorp/terraform/blob/v1.11/CHANGELOG.md
- `moved` across resource types, 1.10: https://github.com/opentofu/opentofu/blob/v1.10/CHANGELOG.md
- Provider `for_each`, 1.9: https://github.com/opentofu/opentofu/blob/v1.9/CHANGELOG.md
- `.tofu` overrides and `use_legacy_workflow` removed, 1.8: https://github.com/opentofu/opentofu/blob/v1.8/CHANGELOG.md, https://opentofu.org/docs/language/files/
- `removed` blocks, `import` `for_each`, and state encryption, 1.7: https://github.com/opentofu/opentofu/blob/v1.7/CHANGELOG.md
- OpenTofu 1.13.12 and 1.12.14: https://github.com/opentofu/opentofu/security/advisories/GHSA-6v8p-grxf-g7q5
- OpenTofu 1.13.11, SSH provisioner connections through a bastion check `bastion_host_key`: https://github.com/opentofu/opentofu/blob/v1.13/CHANGELOG.md

## reference/anti-patterns.md

### Claims

- `moved` blocks, and keeping historical ones: https://opentofu.org/docs/language/modules/develop/refactoring/
- `removed` blocks, the warning without `lifecycle`, no instance keys in `from`: https://opentofu.org/docs/language/resources/syntax/
- `prevent_destroy` and the removed block, `create_before_destroy` propagation: https://opentofu.org/docs/language/resources/behavior/
- `count` by index, `for_each` per item: https://opentofu.org/docs/language/meta-arguments/count/
- `sensitive` in cleartext state, sent to providers: https://opentofu.org/docs/language/values/variables/, https://opentofu.org/docs/language/ephemerality/
- Backend values in `.terraform/` and plan files: https://opentofu.org/docs/language/settings/backends/configuration/
- Saved plans in cleartext, `-target`, `-lock=false`, `-refresh=false`: https://opentofu.org/docs/cli/commands/plan/
- `terraform_remote_state` and sensitivity: https://opentofu.org/docs/language/state/remote-state-data/
- Encryption keys and `fallback`: https://opentofu.org/docs/language/state/encryption/
- Ephemeral values in provisioner output: https://opentofu.org/docs/language/ephemerality/
- Module versions and the lock file: https://opentofu.org/docs/language/files/dependency-lock/, https://opentofu.org/docs/language/modules/syntax/
- TFLint module rules: https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/rules/README.md
- `provider` blocks in shared modules: https://opentofu.org/docs/language/modules/develop/providers/
- Disabled resources and `try()`: https://opentofu.org/docs/language/meta-arguments/enabled/
- `for_each` and sensitive values or impure functions: https://opentofu.org/docs/language/meta-arguments/for_each/
- Configuration generation with `for_each`: https://opentofu.org/docs/language/import/
- Provisioners as a last resort: https://opentofu.org/docs/language/resources/provisioners/syntax/

## reference/practices.md

### Claims

- `import` blocks over `tofu import`: https://opentofu.org/docs/language/import/
- State changed out of band: https://opentofu.org/docs/cli/state/, https://opentofu.org/docs/cli/state/move/
- `validation` blocks: https://opentofu.org/docs/language/expressions/custom-conditions/
- `nullable`, type constraints, descriptions: https://opentofu.org/docs/language/values/variables/
- Provider version constraints: https://opentofu.org/docs/language/providers/requirements/, https://opentofu.org/docs/language/modules/develop/providers/
- Lock file and platform checksums: https://opentofu.org/docs/language/files/dependency-lock/
- `depends_on`: https://opentofu.org/docs/language/meta-arguments/depends_on/
- Reviewing a plan: https://opentofu.org/docs/cli/commands/plan/, https://opentofu.org/docs/cli/commands/apply/
- `s3` bucket versioning: https://opentofu.org/docs/language/settings/backends/s3/
- Flat modules, no thin wrappers: https://opentofu.org/docs/language/modules/develop/, https://opentofu.org/docs/language/modules/develop/composition/
- TFLint rules: https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/rules/README.md

## reference/tooling.md

### Claims

- `tofu fmt`: https://opentofu.org/docs/cli/commands/fmt/
- `tofu validate` and `-lint`: https://opentofu.org/docs/cli/commands/validate/, https://opentofu.org/docs/language/linting/
- TFLint 0.66.0 (2026-11-08) and its `recommended` preset: https://github.com/terraform-linters/tflint/releases, https://github.com/terraform-linters/tflint/blob/master/docs/user-guide/plugins.md, https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/configuration.md
- TFLint `.tofu` support declined: https://github.com/terraform-linters/tflint/issues/2609
- Trivy 0.77.0 (2026-12-01): https://github.com/aquasecurity/trivy/releases; `trivy config`: https://trivy.dev/latest/docs/scanner/misconfiguration/; the S3 ACL and security group checks: https://github.com/aquasecurity/trivy-checks/tree/main/checks/cloud/aws; the secret scanner: https://trivy.dev/latest/docs/scanner/secret/
