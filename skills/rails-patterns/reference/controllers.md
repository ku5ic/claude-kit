# Controllers

Traps and practices for `app/controllers/`.

## `params.expect(author: [:name, books_attributes: [[:title, :id]]])`

`info`. An array of hashes takes double brackets in `expect`. Keep the permitted list in a private method.

## `before_action :require_admin, only: [...]`

`warning`. A newly added action isn't covered. The Security guide says to use `except:` for security-related actions.

## The same `before_action` registered twice with different options

`warning`. The last definition overwrites the earlier ones.

## `reset_session` after login

`info`. Call it after a successful login, which stops session fixation. Changing `secret_key_base` logs every user out.

## `session[:user] = user`

`warning`. The cookie store holds 4 kB and isn't for sensitive data. Store the id, never a model instance or a secret, and expire sessions on the server. Set `config.force_ssl = true`, so the session cookie can't be sniffed on the network.

## `rate_limit to: 10, within: 3.minutes, only: :create`

`info`. Throttle login with the built-in rate limiter, which answers 429 and keys on the IP address by default. It stores counts in the cache store, and several limits in one controller each need a `name:`.
