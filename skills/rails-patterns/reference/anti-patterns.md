# Anti-patterns

Severity rubric: `skills/report-format`.

## A query string with input interpolated

`failure`. `Project.where("name = '#{params[:name]}'")` is SQL injection, and so is the same in `find_by_sql` or `connection.execute`. Pass the value through `?` or a named placeholder, or use the hash form. `find` and `find_by_*` escape on their own.

## `order` with a value from the request

`failure`. `order` sends a string straight to the database. Allow only known column names and directions, and wrap vetted SQL in `Arel.sql`.

## `redirect_to` with a param and `allow_other_host: true`

`failure`. An open redirect. Use `url_from`, or check the target against an allowlist. Never redirect to a `data:` URL.

## `send_file` with a path from the request

`failure`. `send_file("/var/www/uploads/" + params[:filename])` serves any file the process can read. Name stored files by record id, and check the resolved path stays in its directory.

## `raw` on user input

`failure`. The docs advise against `raw` for user input, since the output isn't escaped. Escape with `h`, allow markup through `sanitize(tags:, attributes:)`, and join with `safe_join`, which escapes each part and the separator.

## `permit!`, or `expect(key: {})`

`warning`. Every key is let through to the model, so a user can set columns the form never offered. List the attributes.

## `perform_deep_munge = false`

`warning`. The Security guide calls turning it off risky. Leave it on.

## `update_all` or `delete_all` where callbacks matter

`warning`. Neither builds models, runs callbacks, or validates, `update_all` leaves `updated_at` alone, and `delete_all` ignores `:dependent`. Use `destroy_all` or update each record when the callbacks carry behavior.

## A side effect in `after_save` or `after_destroy`

`warning`. The callbacks guide puts external side effects in `after_commit`, which runs once the data is saved.

## `default_scope`

`warning`. It's prepended to every `scope` and `where`, yet isn't applied when a record is updated. Use a named scope.

## `first` with no `order`

`info`. Deprecated in 8.1 as an order-dependent finder. Add an `order`.

## A lazy-loaded association in a loop

`warning`. N+1 queries. Load it with `includes`, and turn on `strict_loading` where a lazy load must never happen.

## `config/master.key` in git

`failure`. The key decrypts the credentials and must never be committed. Pass it through `RAILS_MASTER_KEY` instead.
