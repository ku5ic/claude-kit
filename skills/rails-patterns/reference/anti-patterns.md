# Anti-patterns

Severity rubric: `skills/report-format`. Controller, model, and migration Traps are in their area files.

## `order(params[:sort])`

`failure`. The docs call a raw `order` string a source of SQL injection and allow only plain column names. Allow known column names and directions, and wrap vetted SQL in `Arel.sql`.

## `sanitize` output in an attribute value

`failure`. Its output is markup, safe only as element content. Use `strip_tags`, or a tag helper such as `tag.a(title: ...)`.

## `books.each { |book| book.author.name }`

`warning`. Ten books run 11 queries. Load the association with `includes`, and turn on `strict_loading` where a lazy load must never happen.

## `take` where one record is expected

`info`. With no `ORDER BY`, the record returned may vary by database engine. Add an `order`, or use `first`.

## `Rails.cache.write(key, Product.all.to_a)`

`warning`. The guide says to avoid caching a list of Active Record objects. Cache the ids or other primitive data.

## `config.action_dispatch.perform_deep_munge = false`

`warning`. `deep_munge` keeps Rails secure by default, and the guide turns it off only for an app that is aware of the risk and knows how to handle it. Leave it on.

## No `config.hosts` in production

`warning`. Host authorization guards against DNS rebinding, and production has to list the allowed hosts to turn it on.

## `config/master.key` in git

`failure`. The key decrypts the credentials and must never be committed. Pass it through `RAILS_MASTER_KEY` instead.

## Active Storage files behind a `before_action` login check

`warning`. Every Active Storage controller is public by default, and anyone with the blob URL can fetch the file. Serve it through your own authenticated controller, with `config.active_storage.draw_routes = false`.

## `image.variant(params[:transform])`

`failure`. The guide calls user-supplied transformations or parameters to variant processors unsafe, a possible command injection. Allow only fixed variants.
