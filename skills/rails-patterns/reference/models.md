# Models

Traps and practices for `app/models/`.

## A side effect in `after_save` or `after_destroy`

`warning`. Put side effects outside the database (mail, a job, an API call) in `after_commit`, which runs once the data is saved. There, an exception can't roll anything back, the later commit callbacks don't run, and the callback's own code isn't in a transaction.

## `after_create_commit :notify` and `after_update_commit :notify`

`warning`. Both alias to `after_commit`, so only the last one takes effect. Use `after_save_commit :notify`.

## `save` or `update` inside a callback

`warning`. Keep callbacks private, don't call methods with side effects on the record inside one, and halt the chain with `throw :abort`, not an exception.

## `default_scope`

`warning`. It's prepended to every `scope` and `where`, yet isn't applied when a record is updated, and `unscoped` drops all scoping. Use a named scope.

Enforced by: `rubocop` `Rails/DefaultScope`, off by default.

## A class method used as a scope

`info`. A `scope` always returns a Relation, even when its condition is false. A class method can return `nil` and break a chain with `NoMethodError`.

## `enum :status, [:active, :archived]` reordered

`failure`. The array form stores each value's position, so a value moved or inserted anywhere but the end changes the meaning of stored rows. Add new values at the end, and use the hash form to remove one. `enum` also takes `validate:`, `prefix:`, and `suffix:`.

Enforced by: `rubocop` `Rails/EnumHash`, on by default.

## `validates :email, uniqueness: true` with no unique index

`failure`. The validation creates no database constraint, so two concurrent saves can both pass. Add a unique index on the column, or the columns in the scope.

Enforced by: `rubocop` `Rails/UniqueValidationWithoutIndex`, on by default.

## `validates_associated` on both ends of an association

`failure`. The two validations call each other in an infinite loop. Put it on one side.

## `format: { with: /^[a-z]+$/, multiline: true }`

`failure`. The validator refuses `^` and `$` unless `multiline: true` is passed, and with it they match at line breaks, so a value with a newline passes. Use `\A` and `\z`.

## `dependent: :destroy_async` with a foreign key constraint

`warning`. The guide says not to use it when a foreign key constraint backs the association.

## `dependent: :nullify` on a `NOT NULL` column

`warning`. The guide says not to leave `:nullify` on associations with `NOT NULL` database constraints.

## A renamed class behind a polymorphic association

`warning`. The type column still holds the old class name. Update that data when renaming.

## `has_secure_password` with no password validations

`warning`. It validates neither length nor complexity, and caps passwords at 72 bytes. Add the length and complexity validations yourself.

## `generates_token_for(:password_reset, expires_in: 15.minutes)`

`info`. It signs a token read back with `find_by_token_for`. A token with no `expires_in` never expires, and changing `expires_in` voids the tokens already issued. The block's value is embedded as readable JSON, so it must not be sensitive, and a change to it voids the token.
