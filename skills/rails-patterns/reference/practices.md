# Practices

From the Rails guides and API docs.

## `Book.includes(:author)`

`info`. Prefer `includes`, which picks separate queries or a `LEFT OUTER JOIN`. `preload` takes no conditions on the association, and `eager_load` always joins. `strict_loading` raises `StrictLoadingViolationError` on a lazy load, and `strict_loading_by_default` turns it on for the app.

## `where.associated(:author)` and `where.missing(:author)`

`info`. They select records by the presence or absence of an association.

## `in_order_of(:status, %w[open closed])`

`info`. It orders by a list of values; `filter: false` keeps the rows not in the list too.

## `find_each`

`info`. It reads in batches of 1,000 and forces its own order, so an `order` on the relation is ignored with a warning. `pluck` returns values without building models.

## `where("title LIKE ?", "%#{Book.sanitize_sql_like(term)}%")`

`info`. Placeholders don't escape the `LIKE` wildcards `%` and `_`. Pass input through `sanitize_sql_like`.

## `app/models/admin/user.rb` defines `Admin::User`

`info`. A file's path must match the constant it defines, with directories as namespaces. Never cache a reloadable class or module, and never reference one during initialization; wrap that code in `config.to_prepare`, which may run twice and must be idempotent.

## `config.autoload_lib(ignore: %w[assets tasks])`

`info`. It autoloads and eager loads `lib/`. Pass the subdirectories that shouldn't be autoloaded, relative to `lib`, in `ignore`.

## `bin/rails credentials:edit`

`info`. Credentials live encrypted in `config/credentials.yml.enc`, which can be committed. The key is `config/master.key` or `ENV["RAILS_MASTER_KEY"]`.

## `config.filter_parameters += [:password]`

`info`. Keep passwords and other secrets out of the request logs.

## `Rails.application.config.content_security_policy do |policy|`

`info`. The Security guide recommends a Content-Security-Policy header. Use nonces over `'unsafe-inline'`, and `Content-Security-Policy-Report-Only` while moving legacy content.

## A job that takes a record

`info`. Active Job passes a record as a GlobalID. A record deleted before `perform` runs raises `ActiveJob::DeserializationError`, so handle it.
