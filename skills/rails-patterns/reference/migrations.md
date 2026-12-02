# Migrations

Traps and practices for `db/migrate/` and the schema file.

## `change_column` in `def change`

`warning`. Rails can't reverse it, so the rollback fails. Wrap it in `reversible`, or write `up` and `down`, with `down` undoing `up` in reverse order.

Enforced by: `rubocop` `Rails/ReversibleMigration`, on by default, for the irreversible forms it knows.

## `User.update_all(...)` in a migration

`warning`. The guide advises against changing data in a migration, since it's hard to roll back safely. It suggests the `maintenance_tasks` gem.

## `add_reference :posts, :user`

`info`. It adds an index by default; pass `index: false` to skip it.

## `disable_ddl_transaction!`

`info`. It runs a migration outside a transaction.

## A trigger or sequence with `schema.rb`

`warning`. `schema.rb` can't express database-specific features such as triggers and sequences. Set the schema format to `:sql`, and check the schema file into source control either way.
