# Controllers

Traps and practices for `app/controllers/`.

## `params.expect(person: {})`, or `permit!`

`warning`. Every current and future attribute is let through to the model, so a user can set columns the form never offered. List the attributes. `Person.create(params[:person])` with nothing permitted raises `ForbiddenAttributesError`.

Enforced by: `brakeman` `CheckMassAssignment`, on by default, for `permit!`.

## `params.expect(author: [:name, books_attributes: [[:title, :id]]])`

`info`. An array of hashes takes double brackets in `expect`. Keep the permitted list in a private method.

## `redirect_to params[:return_to], allow_other_host: true`

`failure`. An open redirect: `redirect_to` refuses another host by default, and `allow_other_host: true` with a value from the request undoes that. Use `url_from(params[:return_to])`, which accepts only a URL on the same host, or check the target against an allowlist; don't let the user supply any part of the URL. `action_on_open_redirect` sets what a refused redirect does: `:log`, `:notify`, or `:raise`.

Enforced by: `brakeman` `CheckRedirect`, on by default.

## `send_file("/var/www/uploads/" + params[:filename])`

`failure`. It serves any file the process can read. Name stored files by record id, and check the resolved path stays in its directory.

Enforced by: `brakeman` `CheckSendFile`, on by default.

## `skip_before_action :verify_authenticity_token`

`failure`. Skip the CSRF check only for an action that serves JavaScript to a `script` tag, and an XSS hole defeats CSRF protection anyway. New apps get forgery protection through `default_protect_from_forgery`; without it, add `protect_from_forgery with: :exception` to the application controller. Keep `csrf_meta_tags` in the layout, which Turbo reads.

Enforced by: `brakeman` `CheckForgerySetting`, on by default, when `protect_from_forgery` is missing; `CheckSkipBeforeFilter`, on by default, when the skip lists `except:`.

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
