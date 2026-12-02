# Practices

From the OpenTofu docs.

## An `import` block, then `plan` and `apply`, to adopt an existing object

`info`. Write the `import` block and its `resource` block, check the plan, then apply. Unlike the `tofu import` command, the plan shows what will happen first.

## Refactoring through `moved`, `removed`, and `import` blocks

`info`. Change state through configuration that goes through `plan`. `state mv` and `state rm` change state out of band, which can lose track of resources; keep a state backup when one is unavoidable.

## A `validation` block for an input rule

`info`. A `condition` with an `error_message` on the variable fails the plan at the input, instead of a later failure inside a resource.

## `nullable = false` on a variable the module can't handle as `null`

`info`. The default is `true`, and a caller passing `null` overrides the variable's `default`.

## A type and a description on every variable

`info`. The docs recommend type constraints though they're optional, and descriptions written for the module's user.

Enforced by: TFLint `terraform_typed_variables`, on by default; TFLint `terraform_documented_variables`, off by default.

## A version constraint on every provider

`info`. A shared module states only the minimum, `>= x.y`, and the root module sets the maximum. Not `~>`, since the maximum belongs to the root module.

Enforced by: TFLint `terraform_required_providers`, on by default.

## `.terraform.lock.hcl` committed

`info`. It records provider versions and checksums. Checksums cover only the platform that ran `init`, so pre-populate the others with `tofu providers lock -platform=<os_arch>` when CI runs on a different one.

## `depends_on` as a last resort, with a comment

`info`. It makes plans more conservative. Prefer an expression reference, and say in a comment why the dependency is hidden.

## A plan reviewed before it's applied

`info`. Apply a saved plan after `tofu show` on it, and re-check the final plan before applying.

## The `s3` backend on a versioned bucket

`info`. Bucket versioning allows state recovery after an accidental deletion or human error.

## A flat module tree with no thin wrappers

`info`. Keep one level of child modules where possible, and don't write a module that only wraps one resource type.
