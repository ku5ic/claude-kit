# Anti-patterns

Severity rubric: `skills/report-format`.

## `enable :sessions` with no `session_secret`

`warning`. The secret is regenerated on every start, so sessions end with each deploy. Set it from the environment, at least 64 bytes.

## A secret value in the session

`warning`. The default store puts every session value in the cookie the client holds. Store an id, or use `Rack::Session::Pool`.

## No `permitted_hosts` in production

`warning`. Outside development the empty default permits any host, so DNS rebinding protection is off. List the hosts the app serves.

## `disable :protection`

`warning`. It drops every default protection, `PathTraversal`, `JsonCsrf`, and `RemoteToken` included. Turn off only the one that's in the way with `except:`.

## A symlink in `public_folder`

`warning`. It's followed even when it leaves the folder, and static files skip filters. Link only public files.

## Classic style in a gem or a reusable component

`info`. Classic style puts its DSL in the main namespace and allows one app per process. Subclass `Sinatra::Base`.

## An `allow_if` that matches the raw path

`info`. Since 4.2.2 protections see the normalized path, so a pattern written for the encoded form can stop matching. Match the decoded path.
