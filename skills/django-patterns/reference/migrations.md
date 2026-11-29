# Migrations

Traps and practices for migration files.

## `from myapp.models import User` in a migration

`failure`. A migration that imports models directly may work at first and fail later. Use the historical model: `apps.get_model("auth", "User")`.

## Custom `save()` logic expected in a data migration

`warning`. Historical models don't have custom `save()` methods.

## `RunPython(forwards)` with no reverse

`warning`. With no `reverse_code`, the operation is irreversible. Pass a reverse function, or `migrations.RunPython.noop`.

## Schema changes and `RunPython` in one PostgreSQL migration

`warning`. They fail with "cannot ALTER TABLE ... pending trigger events". Split them.

## `RenameModel` detected as `DeleteModel` plus `CreateModel`

`failure`. A `RenameModel` that `makemigrations` detects as delete and add loses the old table's data.

## `AddField(unique=True)` on a populated table

`failure`. A plain migration fails on a populated table, since the populating value is generated only once.

## A `ManyToManyField` changed to use a `through` model

`failure`. The default migration deletes the existing table, losing the relations.

## `SeparateDatabaseAndState` out of sync

`warning`. State and database out of sync can break the migration framework and lose data.

## `AddField` with a default on an older database

`warning`. It may rewrite the whole table.

## A removed field or `upload_to` function that old migrations reference

`warning`. Keep a stub field, and keep functions used in `upload_to` or `limit_choices_to`, while any migration references them.

## `atomic = False` and migration transactions

`info`. PostgreSQL and SQLite run a migration in one transaction. MySQL and Oracle have no DDL transactions, so a failed MySQL migration leaves changes to undo by hand. A migration that can't run in a transaction, such as a concurrent index on PostgreSQL, sets `atomic = False`.

## `makemigrations --name`

`info`. `makemigrations --name add_product_sku_index` names it instead of a generated name.

## `0042_*.py` edited after it was applied

`info`. Rarely, if ever. Add a new migration instead of changing an applied one.

## `squashmigrations`

`info`. `squashmigrations` cancels operations such as `CreateModel` and `DeleteModel`, but not through `RunPython` or `RunSQL` unless they're `elidable`, and writes a migration with a `replaces` attribute. Keep the old migrations until every deployment has run the squashed one, then remove them in a later release.

## `run_before` and `dependencies`

`info`. Prefer `dependencies` over `run_before`, and run `makemigrations` with the lowest Django version you support.
