# sinatra-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- README: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- CHANGELOG: https://raw.githubusercontent.com/sinatra/sinatra/main/CHANGELOG.md
- gemspec: https://raw.githubusercontent.com/sinatra/sinatra/main/sinatra.gemspec
- rack-protection: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/README.md and https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection.rb
- Rack CHANGELOG: https://raw.githubusercontent.com/rack/rack/main/CHANGELOG.md
- rack-session releases: https://raw.githubusercontent.com/rack/rack-session/main/releases.md
- Versions: https://rubygems.org/gems/sinatra

### Version notes

Checked: 2026-12-20 against https://rubygems.org/gems/sinatra and the CHANGELOG

- 4.2.2 (2026-11-17): `PathTraversal` runs first, stricter leading-dot `permitted_hosts`, missing `Referer` checked against `Sec-Fetch-Site`. 4.2.0 (2025-10-08) fixed a ReDoS in `etag_matches?`.
- 4.1.0 (2024-11-18): `host_authorization`, for CVE-2024-21510.
- 4.0.0 (2024-01-19): Rack 3 only, Ruby 2.7.8 or later, `rackup` gem needed to start a server, `SessionHijacking` off by default. 4.0.1 (2025-05-24) backports compatibility fixes.

### Claims

- Default 4.2 on Rack 3 and Ruby 2.7.8: https://raw.githubusercontent.com/sinatra/sinatra/main/sinatra.gemspec and https://rubygems.org/gems/sinatra

## reference/upgrades.md

### Claims

- Sinatra rows: https://raw.githubusercontent.com/sinatra/sinatra/main/CHANGELOG.md, the sections for 4.2.2, 4.2.0, 4.1.0, and 4.0.0
- `permitted_hosts` empty outside development: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- Rack 3.2.9, 3.2.8, 3.1.24, and 3.1.23, and the other Rack rows: https://raw.githubusercontent.com/rack/rack/main/CHANGELOG.md
- rack-session rows: https://raw.githubusercontent.com/rack/rack-session/main/releases.md

## reference/anti-patterns.md

### Claims

- `session_secret`, a secret value in the session, `permitted_hosts`, `disable :protection`, symlinks, classic style, `after` filters, `stream`, `logger`: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- 64 bytes: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md and https://raw.githubusercontent.com/rack/rack-session/main/lib/rack/session/encryptor.rb
- Session data over 4 KB, `coder:`: https://raw.githubusercontent.com/rack/rack-session/main/lib/rack/session/cookie.rb
- The protections `disable :protection` drops: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection.rb
- The reloader: https://raw.githubusercontent.com/sinatra/sinatra/main/sinatra-contrib/lib/sinatra/reloader.rb

## reference/practices.md

### Claims

- `Sinatra::Base` defaults, `config.ru`, `halt`, `pass`, filters, `not_found`, `error`, `raise_errors` in test, `configure`, `default_content_type`, `mime_type`, `stream`, `session_store`, session-based protection, `host_authorization` options: https://raw.githubusercontent.com/sinatra/sinatra/main/README.md
- `environment` fallback, `show_exceptions`, `bind`, `send_file`, `register`: https://raw.githubusercontent.com/sinatra/sinatra/main/lib/sinatra/base.rb
- sinatra-contrib extensions: https://raw.githubusercontent.com/sinatra/sinatra/main/sinatra-contrib/README.md
- Default and opt-in protections: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection.rb; `AuthenticityToken` 403: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection/authenticity_token.rb; HTTPS headers in production: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/README.md
- Leading-dot hosts: https://raw.githubusercontent.com/sinatra/sinatra/main/rack-protection/lib/rack/protection/host_authorization.rb

## reference/tooling.md

### Claims

- Brakeman checks Rails only: https://github.com/presidentbeef/brakeman
- No Sinatra RuboCop plugin: https://docs.rubocop.org/rubocop/latest/plugins.html and https://rubygems.org/search?query=rubocop-sinatra
