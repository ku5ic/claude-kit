# Upgrades and defaults

## Autoloading (Zeitwerk)

- A file's path must match its constant: `app/models/admin/user.rb` defines `Admin::User`. `bin/rails zeitwerk:check` reports a mismatch.
- Never cache a reloadable class or module, and never reference one from an initializer. Use `config.to_prepare`, which must be safe to run twice.
- Since 7.1, `config.autoload_lib(ignore: ...)` autoloads `lib/`.

## Defaults in new apps

| Since | Default                                                                                                |
| ----- | ------------------------------------------------------------------------------------------------------ |
| 8.0   | Solid Queue for jobs in production. Development's `async` adapter loses jobs on a crash                |
| 8.0   | Solid Cache as the cache store, `--skip-solid` to opt out                                              |
| 8.0   | Propshaft replaces Sprockets                                                                           |
| 8.0   | The authentication generator                                                                           |
| 7.2   | Jobs enqueued in a transaction wait for the commit and are dropped on rollback                         |
| 7.2   | `allow_browser`, Brakeman, rubocop-rails-omakase, a GitHub CI workflow, and YJIT on Ruby 3.3 and later |
| 7.0   | Import maps for JavaScript. 7.2 removed `@rails/ujs` in favor of Turbo                                 |

## 8.1

- Deprecated: an order-dependent finder such as `first` on a relation with no `order`, `update_all` with `WITH`, `WITH RECURSIVE`, or `DISTINCT`, `insert_all` and `upsert_all` with unsaved association records, `String#mb_chars`, `ActiveSupport::Configurable`, and the built-in `sidekiq` adapter.
- Removed: semicolons as query separators, leading brackets skipped in param names, routing one route to several paths, the SQLite3 `:retries` option, `bin/rake stats`, the Azure storage service, `Benchmark.ms`, and the SuckerPunch adapter.
- `schema.rb` now sorts columns alphabetically, so the first dump after the upgrade reorders them. `structure.sql` keeps the order.
- Added: Job Continuations, the Event Reporter, `bin/ci` with `config/ci.rb`, and deprecated associations.

## 8.0

- Removed: the keyword form of `enum`, `config.read_encrypted_secrets`, `form_with(model: nil)`, content passed to void tags, and `ActiveSupport::ProxyObject`.

## 7.2

- Removed: `Rails.application.secrets`, comparing `ActionController::Parameters` with a Hash, `alias_attribute` on a missing attribute, `:exponentially_longer` in `retry_on`, and a rollback on `return`, `break`, or `throw` out of a transaction block.
- A `queue_adapter` other than `:test` now applies in tests too.

## Credentials

- Edit with `bin/rails credentials:edit`. The key is `config/master.key` or `ENV["RAILS_MASTER_KEY"]`, and the key file must never be committed.
