# sinatra-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- README: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- CHANGELOG: https://raw.githubusercontent.com/sinatra/sinatra/main/CHANGELOG.md
- gemspec: https://raw.githubusercontent.com/sinatra/sinatra/main/sinatra.gemspec
- Versions: https://rubygems.org/gems/sinatra

### Version notes

Checked: 2026-11-28 against https://rubygems.org/gems/sinatra and the CHANGELOG

- 4.2.2 (2026-11-17): `PathTraversal` runs first, stricter leading-dot `permitted_hosts`, missing `Referer` checked against `Sec-Fetch-Site`.
- 4.1.0 (2024-11-18): `host_authorization`, for CVE-2024-21510.
- 4.0.0 (2024-01-19): Rack 3 only, Ruby 2.7.8 or later, `rackup` gem needed to start a server, `SessionHijacking` off by default.

## reference/app.md

### Claims

- Classic and modular, the defaults table, `config.ru`: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- `rackup` since 4.0, Puma since 3.1: https://raw.githubusercontent.com/sinatra/sinatra/main/CHANGELOG.md
- Routes and filters, settings, `default_content_type`, `stream`: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- `environment` fallback, `send_file`, `register`: https://raw.githubusercontent.com/sinatra/sinatra/main/lib/sinatra/base.rb
- Extensions, sinatra-contrib and its reloader: https://raw.githubusercontent.com/sinatra/sinatra/main/sinatra-contrib/README.md

## reference/protection.md

### Claims

- Sessions, the secret and its length: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- Sessions, the 64-byte secret and the 4 KB cookie: https://raw.githubusercontent.com/rack/rack-session/main/lib/rack/session/cookie.rb
- `Rack::Protection`, default and opt-in lists: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection.rb
- `Rack::Protection`, session-based only with sessions, `except`, `disable`: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- 4.2.2 and 4.0 changes: https://raw.githubusercontent.com/sinatra/sinatra/main/CHANGELOG.md
- `host_authorization`: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md and https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection/host_authorization.rb
- Static files: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md

## reference/anti-patterns.md

### Claims

- `enable :sessions` with no secret, a secret value in the session: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- No `permitted_hosts` in production: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- `disable :protection`: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection.rb
- A symlink in `public_folder`: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- Classic style in a gem: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- An `allow_if` that matches the raw path: https://raw.githubusercontent.com/sinatra/sinatra/main/CHANGELOG.md
