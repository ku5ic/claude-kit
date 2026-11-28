# Active Record

## Queries and N+1

- Ten books each calling `book.author` run 11 queries. Load the association up front, and prefer `includes`. `preload` takes no conditions on the association, and `eager_load` uses a LEFT OUTER JOIN.
- `strict_loading` raises `StrictLoadingViolationError` on a lazy load. `strict_loading_by_default` turns it on for the app.
- `where.associated(:author)` and `where.missing(:author)` join and test for presence or absence.
- `in_order_of(:status, %w[open closed])` orders by a list of values. `filter: false` keeps the rows not in the list, last.
- `find_each` reads in batches of 1,000 and doesn't work on an ordered relation. `pluck` skips building models.
- A LIKE pattern from input goes through `sanitize_sql_like`.

## Scopes

- `default_scope` is prepended to every `scope` and `where`, isn't applied when a record is updated, and can't set defaults from Array arguments. `unscoped` drops all scoping.
- A scope always returns a Relation. A class method can return nil and break a chain.

## Callbacks

- `after_commit` runs once the data is saved. An exception there can't roll it back, and the later commit callbacks don't run.
- Put side effects outside the database (mail, a job, an API call) in `after_commit`, not `after_destroy` or `after_save`.
- `after_create_commit` and `after_update_commit` naming the same method keep only the last. Use `after_save_commit`.
- Keep callbacks private, don't call `save` or `update` inside one, and halt with `throw :abort`.
- `update_all`, `delete_all`, `update_column(s)`, `insert_all`, `upsert`, and `touch_all` skip callbacks and validations. `delete_all` ignores `:dependent`. Use `destroy_all` when callbacks must run.

## Enums

- Since 8.0, the keyword form `enum status: {...}` is gone. Write `enum :status, [:active, :archived]` or `enum :status, active: 0, archived: 1`.
- `enum` also takes `validate:`, `prefix:`, and `suffix:`.

## Tokens

- `generates_token_for(:password_reset, expires_in: 15.minutes)` signs a token read back with `find_by_token_for`.
- A token with no `expires_in` never expires. The block's value is embedded as readable JSON, so it must not be sensitive, and a change to it voids the token.

## Migrations

- Write `change`. Wrap what Rails can't reverse, such as `change_column`, in `reversible`, or write `up` and `down`.
- `add_reference` adds an index by default.
- The guide advises against changing data in a migration. It suggests the `maintenance_tasks` gem.
- `disable_ddl_transaction!` runs a migration outside a transaction.
