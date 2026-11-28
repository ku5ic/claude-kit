# Controllers

## Strong parameters

- Since 8.0, `params.expect(person: [:name, :age])` replaces `params.require(:person).permit(:name, :age)`. A missing or wrongly shaped key returns 400.
- An array of hashes takes double brackets in `expect`.
- `Person.create(params[:person])` with unpermitted params raises `ForbiddenAttributesError`.
- The guide asks for extreme care with `permit!` and `expect(key: {})`.

## Redirects

- `redirect_to` refuses another host by default. `allow_other_host: true` with a value from the request is unsafe.
- `url_from(params[:return_to])` returns the URL only when it's internal, else nil.
- `action_on_open_redirect` sets what a refused redirect does, `:log`, `:notify`, or `:raise`.

## CSRF

- New apps get `protect_from_forgery with: :exception` through `default_protect_from_forgery`. Keep `csrf_meta_tags` in the layout, which Turbo reads.
- Skip the check only for an action that serves JavaScript to a `<script>` tag. An XSS hole defeats CSRF protection anyway.

## Sessions and login

- Call `reset_session` after a successful login, which stops session fixation.
- Set `config.force_ssl = true`. Keep the cookie session under 4 kB and free of secrets, and expire sessions on the server.
- Changing `secret_key_base` logs every user out.
- Since 8.0, `bin/rails generate authentication` builds session-based login. `has_secure_password` validates neither length nor complexity and caps passwords at 72 bytes.
- Throttle login with the built-in `rate_limit`.
