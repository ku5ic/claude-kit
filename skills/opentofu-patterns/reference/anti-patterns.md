# Anti-patterns

Severity rubric: `skills/report-format`.

## A resource or module renamed or moved with no `moved` block

`failure`. The plan destroys every instance at the old address and creates new ones at the new address. Add a `moved` block with `from` set to the old address and `to` the new one, and check the plan shows a move.

```hcl
moved {
  from = aws_instance.web
  to   = aws_instance.app
}
```

## A historical `moved` block deleted from a shared module

`failure`. Removing a `moved` block is a breaking change. Keep them all.

## A resource block deleted to stop managing its object

`failure`. Deleting the block destroys the object. Use a `removed` block with `lifecycle { destroy = false }`. A `removed` block without a `lifecycle` block draws a warning, and `from` takes no instance key.

```hcl
removed {
  from = aws_instance.legacy
  lifecycle { destroy = false }
}
```

## `prevent_destroy = true` relied on to protect against removing the block

`warning`. It can't stop the destroy when the `resource` block itself is removed.

## `count` over a list whose items can change

`warning`. Instances are tracked by index, so removing one item replaces every instance after it. Use `count` only for near-identical instances, and `for_each` keyed by the item for one per item.

```hcl
count    = length(var.names)  # wrong
for_each = toset(var.names)   # right
```

## A secret in a plain or `sensitive` variable, treated as protected

`warning`. `sensitive = true` only hides it in output: state and plan hold it in cleartext, and providers receive it unobfuscated. Pass it in an ephemeral variable where the consumer accepts one, treat state as secret, and encrypt it on OpenTofu.

## A secret in the `backend` block

`failure`. OpenTofu writes backend values into `.terraform/` and into plan files. Supply credentials through environment variables, and keep `.terraform/` out of git.

## A saved plan file treated as harmless

`warning`. It can hold sensitive values in cleartext unless plan encryption is on. Treat it as a secret artifact.

## `terraform_remote_state` reading a state with sensitive outputs

`warning`. It doesn't respect the source state's sensitivity, and its reader needs access to the whole state snapshot. Publish the values a consumer needs to a separate store instead.

## A state encryption key changed or lost

`failure`. Encrypted state and plans are unrecoverable without their key. Back the keys up, and change key providers through a `fallback` block, keeping the old method until the migration finishes.

## An ephemeral value in a provisioner `command`

`warning`. Ephemeral values don't suppress provisioner output, so the value prints in the log. Mark it `sensitive` too.

## A remote module without an exact version

`warning`. The lock file tracks providers only, so `init` picks the module version from the constraint each time. Pin a registry module with an exact `version`, and a Git source to a tag.

Enforced by: TFLint `terraform_module_version`, on by default, which passes any `version` unless `exact = true`; TFLint `terraform_module_pinned_source`, on by default, for Git and Mercurial sources.

## A `provider` block inside a module other modules call

`warning`. The module then can't take `count`, `for_each`, or `depends_on`. Declare `required_providers` only, and let the root module pass providers in.

## `aws_instance.example.id` on a resource with `enabled`

`warning`. A disabled resource is `null`, and reading an attribute of it fails the plan. Guard it with `aws_instance.example != null ? aws_instance.example.id : null`; `try()` also works but masks other errors.

## A sensitive value or an impure function in `for_each`

`info`. Sensitive values can't be `for_each` arguments, and keys can't depend on `uuid`, `bcrypt`, or `timestamp`. Key by a known, stable value.

## `create_before_destroy` set on one resource only

`info`. It propagates to every resource that resource depends on, which can't override it to `false`. Check each resource type's constraints first.

## An `import` block with `for_each` and `-generate-config-out`

`info`. Configuration generation doesn't work with `for_each` on an `import` block. Generate per instance, or write the resource block by hand.

## `-target`, `-lock=false`, or `-refresh=false` in a routine run

`warning`. `-target` leaves the rest of the configuration drifted, `-lock=false` is dangerous while others run against the same workspace, and `-refresh=false` plans against stale data. Keep them for one-off recovery.

## A provisioner where a native mechanism exists

`warning`. The docs call provisioners a last resort. Use instance creation data (`user_data`, `custom_data`, `metadata`), cloud-init, an image pre-built with Packer, or the provider's own resources.
