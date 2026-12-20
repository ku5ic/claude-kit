# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| OpenTofu 1.13.12, 1.12.14 | Security fix: during `tofu init`, a third-party module could read any local file and send its content out through a child module's computed source address (GHSA-6v8p-grxf-g7q5) | Run one of the two or later, and pin remote modules to a commit |
| OpenTofu 1.13.11 | SSH provisioner connections through a bastion check `bastion_host_key`, not `host_key` | Set `bastion_host_key` to the bastion's key |
| OpenTofu 1.13 | The `winrm` connection type for provisioners is removed; 1.12 deprecated it | `ssh` |
| OpenTofu 1.12 | A managed resource takes `lifecycle { destroy = false }`, as a `removed` block does. Terraform has it from 1.16 | Set it to drop the object from state without destroying it; a `removed` block is still the usual way |
| OpenTofu 1.12 | `prevent_destroy` may refer to input variables and other symbols in the module. Terraform's `lifecycle` takes literals only | `prevent_destroy = var.protect`, for protection that differs per environment |
| OpenTofu 1.12 | An `import` block takes `identity`, an object in the resource type's identity schema, as an alternative to `id`; not every resource type supports it yet | `identity` where the type supports it, else `id`; never both |
| OpenTofu 1.11 | `lifecycle { enabled = <bool> }` on a resource or module, which then evaluates to `null` when false. Not with `count` or `for_each`. Terraform's resource docs list no `enabled` | In place of `count = var.x ? 1 : 0`; state moves from `[0]` with no `moved` block |
| OpenTofu 1.11 | Ephemeral variables, outputs, and resources, and write-only attributes. State never stores an ephemeral variable, and the plan holds only its name. Terraform has them from 1.10 | A secret goes in an `ephemeral = true` variable, used only where ephemeral values are allowed, such as ephemeral resources and outputs, providers, and provisioners |
| OpenTofu 1.10 | The `s3` backend locks without DynamoDB through `use_lockfile`. OpenTofu keeps DynamoDB locking supported; Terraform 1.11 deprecated its DynamoDB arguments | `use_lockfile = true`; on Terraform, migrate off `dynamodb_table` |
| OpenTofu 1.10 | `moved` blocks move objects between resource types, migrating the state data | A `moved` block in place of `state rm` and `import` when a resource changes type |
| OpenTofu 1.9 | An aliased provider configuration takes `for_each` | One provider block with `for_each` in place of a copy per region or account |
| OpenTofu 1.8 | A `.tofu` file overrides a `.tf` file of the same name | Check for a `.tofu` twin before editing a `.tf` file |
| OpenTofu 1.8 | `use_legacy_workflow` is removed from the `s3` backend | Drop it |
| OpenTofu 1.7 | `removed` blocks | A `removed` block in place of deleting the resource block or running `state rm` |
| OpenTofu 1.7 | `import` blocks take `for_each` | One `import` block with `for_each` in place of one per instance |
| OpenTofu 1.7 | State and plan encryption, `terraform { encryption {} }` | Encrypt state that holds secrets; see the key-loss trap in `anti-patterns.md` |
