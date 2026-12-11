# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| `tofu fmt` 1.13 | The canonical style, with no options; it may change between releases. Reads `.tf`, `.tofu`, `.tfvars`, and test files | None | `tofu fmt -check -recursive`, which exits non-zero and lists unformatted files |
| `tofu validate` 1.13 | Syntax and internal consistency, with no state, backend, or provider API; checks that need state are skipped | `core:count-instead-enabled` and `core:no-type-variable`, experimental, root module only | After `tofu init`, in pre-commit and CI, with `-lint=all`; `tofu plan` runs it implicitly |
| TFLint 0.66 | The bundled `recommended` preset: `terraform_module_version`, `terraform_module_pinned_source`, `terraform_required_providers`, `terraform_required_version`, `terraform_typed_variables`, `terraform_unused_declarations`, the `terraform_deprecated_*` rules, and others | `exact = true` on `terraform_module_version`, so a version range fails | `tflint --recursive`, configured in `.tflint.hcl`; it follows Terraform, and `.tofu` support was declined |
| Trivy 0.77 | `trivy config` runs its built-in Terraform checks, such as public S3 ACLs and open security groups | The secret scanner, which `trivy config` doesn't run | `trivy config <dir>`, or `trivy fs --scanners misconfig,secret <dir>` |
