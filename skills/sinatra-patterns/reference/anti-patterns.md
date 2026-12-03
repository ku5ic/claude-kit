# Anti-patterns

Severity rubric: `skills/report-format`.

## `enable :sessions` with no `session_secret`

`warning`. The generated secret changes with every restart, so sessions end with each deploy. Set a secure random secret of at least 64 bytes; never make one up.

## A secret value in the session

`warning`. `enable :sessions` stores all session data in the cookie the client holds. Store an id, or use `Rack::Session::Pool`.

## Session data over 4 KB

`warning`. `Rack::Session::Cookie` warns and doesn't store a cookie whose data passes 4 KB, so the session is lost. Keep the session small, or store it on the server.

## A `coder:` on the cookie session

`failure`. With a `coder:`, `Rack::Session::Cookie` skips both encryption and the HMAC, and its docs say this could create security issues. Leave the coder unset.

## No `permitted_hosts` in production

`warning`. Since 4.1, outside development the list is empty, which permits any hostname, so DNS rebinding and host header protection is off. List the hosts the app serves; before 4.1 there's no setting, so upgrade first.

## `disable :protection`

`warning`. The README says it opens the app to many common vulnerabilities, since it drops every default protection, `PathTraversal`, `JsonCsrf`, and `RemoteToken` included. Skip only the one in the way with `set :protection, except: :path_traversal`.

## A symlink in `public_folder`

`warning`. A symlink is followed even when it points outside the folder, and static files are served without middleware or filters. Link only files meant to be public.

## Classic style in a gem or a reusable component

`info`. Classic style allows one Sinatra application per Ruby process. Subclass `Sinatra::Base`.

## `body` read in an `after` filter

`warning`. When a route returns a String, the body isn't available yet in the `after` filter. Don't build on it there.

## `stream { |out| ... }` that writes without checking

`warning`. The client can disconnect, and some servers don't support streaming at all. Check `out.closed?` before writing.

## `logger` in a `Sinatra::Base` app

`info`. Logging is on only for `Sinatra::Application` by default, and with it off `logger` returns `nil`. Enable `logging`, or use a logger of your own.

## `register Sinatra::Reloader`

`info`. The reloader is deprecated. Use rerun or rack-unreloader.
