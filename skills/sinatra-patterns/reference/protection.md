# Sessions and protection

## Sessions

- `enable :sessions` stores every value in the cookie, through `Rack::Session::Cookie`. `set :session_store, Rack::Session::Pool` keeps it on the server.
- The default `session_secret` is random per process start, so a restart logs everyone out. Set it from the environment, as in `set :session_secret, ENV.fetch('SESSION_SECRET') { SecureRandom.hex(64) }`.
- A secret needs at least 64 bytes, and never less than 32 bytes of randomness.
- A cookie over 4 KB isn't stored.

## `Rack::Protection`

- On by default: `PathTraversal`, `FrameOptions`, `HttpOrigin`, `IPSpoofing`, `JsonCsrf`, `RemoteToken`, `XSSHeader`.
- Off unless added with `use_these`: `AuthenticityToken`, `ContentSecurityPolicy`, `StrictTransport`, `ReferrerPolicy`, `CookieTossing`, `EscapedParams`, `FormToken`, `RemoteReferrer`, `SessionHijacking`. 4.0 turned `SessionHijacking` off.
- The session-based protections apply only when sessions are on.
- `set :protection, except: :path_traversal` drops one, and `disable :protection` drops all.
- 4.2.2 runs `PathTraversal` first, so the others see the normalized path. An `allow_if` matching the raw path can stop matching an encoded request.
- 4.2.2 no longer treats a missing `Referer` as same-origin when `Sec-Fetch-Site` says otherwise.

## `host_authorization`

- Since 4.1, `permitted_hosts` blocks other hostnames to stop DNS rebinding. Development allows `.localhost`, `.test`, and any IP.
- Outside development the list is empty, which permits every host. Set it in production.
- Entries are a `String` or an `IPAddr`, and anything else is ignored. Since 4.2.2, `.example.org` no longer matches `evilexample.org`.

## Static files

- Static files are served without running middleware or filters.
- A symlink in the public folder is followed even when it points outside it. Link only what's meant to be public.
