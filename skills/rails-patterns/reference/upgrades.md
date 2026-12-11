# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 8.1 | An order-dependent finder such as `first` on a relation with no `order` is deprecated when the model has no order column to fall back on: no primary key, `implicit_order_column`, or `query_constraints`. `load_defaults 8.1` sets `raise_on_missing_required_finder_order_columns`, which raises in that case | Add an `order` |
| 8.1 | Deprecated: `update_all` with `WITH`, `WITH RECURSIVE`, or `DISTINCT`, `insert_all` and `upsert_all` with unsaved association records, `String#mb_chars`, `ActiveSupport::Configurable`, and the built-in `sidekiq` adapter | The `sidekiq` gem's own adapter |
| 8.1 | Removed, most deprecated in 8.0: semicolons as query string separators, skipping leading brackets in param names, routing one route to several paths, the SQLite3 `:retries` option, `bin/rake stats`, the `:azure` storage service, `Benchmark.ms`, and the SuckerPunch adapter | `bin/rails stats`, the SQLite3 `timeout` option, the `benchmark` gem, the `sucker_punch` gem's adapter |
| 8.1 | `schema.rb` sorts columns alphabetically, so the first dump after the upgrade reorders them | Review that diff; `structure.sql` keeps the column order |
| 8.1 | `enqueue_after_transaction_commit` no longer takes `:never`, `:always`, or `:default`, and the `config.active_job.enqueue_after_transaction_commit` setting is removed | `true` or `false` on the job class |
| 8.1 | `load_defaults 8.1` sets `action_on_path_relative_redirect` to `:raise` and `escape_json_responses` to `false`, so JSON responses stop escaping HTML entities | `escape_json_responses = true` where a JSON response is embedded in HTML |
| 8.0 | The keyword form `enum status: {...}` is removed | `enum :status, [:active, :archived]` or `enum :status, active: 0, archived: 1` |
| 8.0 | `params.expect` is added, and returns 400 when the key isn't a hash of the expected shape | `params.expect(person: [:name, :age])` over `params.require(:person).permit(:name, :age)` |
| 8.0 | Removed: `config.read_encrypted_secrets`, `form_with(model: nil)`, content passed to void tags on the `tag` builder, and `ActiveSupport::ProxyObject` | Credentials in place of encrypted secrets |
| 8.0 | New apps use Solid Queue for jobs in production, Solid Cache as the cache store, and Propshaft in place of Sprockets. `--skip-solid` skips Solid Queue, Cache, and Cable together | Keep development's `async` adapter out of production: it loses every outstanding job on a crash |
| 8.0 | `load_defaults 8.0` sets `Regexp.timeout` to 1 second and `action_dispatch.strict_freshness`, so an ETag wins over `Last-Modified` when both are present | Expect `Regexp::TimeoutError` from a slow regexp |
| 8.0 | `db:migrate` on a fresh database loads the schema before running the pending migrations | `db:migrate:reset` to run every migration from the start |
| 7.2 | Jobs enqueued inside a transaction wait for the commit, and are dropped if it rolls back | Don't count on a job running when the transaction fails |
| 7.2 | `@rails/ujs` is removed in favor of Turbo | Turbo |
| 7.2 | Removed: `Rails.application.secrets`, comparing `ActionController::Parameters` with a Hash, `alias_attribute` on a missing attribute, `:exponentially_longer` in `retry_on`, and the rollback on `return`, `break`, or `throw` out of a transaction block | Credentials in place of `secrets` |
| 7.2 | `alias_attribute` bypasses custom methods on the original attribute, reading the raw database value | Define the alias as a method, or use `alias_method` |
| 7.2 | Every test respects a `queue_adapter` other than `:test` | Set `:test` for tests that rely on `TestAdapter` |
| 7.2 | Ruby 3.1 is the minimum | Upgrade Ruby first |
| 7.1 | `load_defaults 7.1` sets Active Record Encryption's digest to SHA256 and turns off SHA1 support, so data encrypted under SHA1 stops decrypting | `support_sha1_for_non_deterministic_encryption = true` until that data is re-encrypted |
