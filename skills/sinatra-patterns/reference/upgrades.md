# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Sinatra 4.2.2 | `PathTraversal` runs before the other protections, so they and their `allow_if` hooks see the normalized path: an `allow_if` matching `/webhooks/[^/]+` no longer matches `/webhooks/a%2Fb`, since it gets `/webhooks/a/b` | Write `allow_if` patterns for the normalized path |
| Sinatra 4.2.2 | A leading-dot `permitted_hosts` entry needs a dot before the domain: `.example.org` no longer permits `evilexample.org` | List each domain the app serves |
| Sinatra 4.2.2 | `RemoteToken`, `JsonCsrf`, and `RemoteReferrer` no longer treat a missing `Referer` as same-origin when `Sec-Fetch-Site` says cross-site or same-site | Expect such requests to be refused |
| Rack 3.2.9, 3.1.24 | Security fixes, on top of those in 3.2.8 and 3.1.23: multipart boundary parsing that let a request past a WAF, denial of service in the multipart and query parsers, and `Rack::Directory` listing folders outside its root | 3.2.9 or later in `Gemfile.lock`, or 3.1.24 or later on 3.1 |
| Rack 3.2.9 | An unquoted multipart `boundary` with a character outside the token grammar, such as `=` or `/`, raises | Quote the boundary in clients and tests |
| Sinatra 4.2.0 | A ReDoS in `etag_matches?` is fixed | Sinatra 4.2.0 or later |
| Sinatra 4.1.0 | The `host_authorization` setting is added, for CVE-2024-21510. Outside development its `permitted_hosts` is empty, which permits every host | Set `permitted_hosts` in production |
| Sinatra 4.0.0 | Rack 2 is dropped and Ruby 2.7.8 is the minimum. Starting the server from Sinatra needs the `rackup` gem | Add `rackup` to the `Gemfile` |
| Sinatra 4.0.0 | `session_hijacking` protection is off by default, `Rack::Protection::EncryptedCookie` is removed, and the `IndifferentHash` initializer is removed | Add `SessionHijacking` explicitly if the app relied on it |
| Rack 3.2 | `Rack::Logger` is removed, and invalid cookie keys raise | A logger of your own; valid cookie names |
| Rack 3.1 | `Rack::Request#[]` is removed, and `Rack::Logger` is deprecated | `request.params[key]` |
| Rack 3.0 | Response header keys can't include uppercase characters, and `Rack::Session` moved to the rack-session gem | Lowercase header names, and add `rack-session` |
| rack-session 2.1.2 | The session coder no longer falls back to an unencrypted coder when encryptors are present, CVE-2026-39324 | rack-session 2.1.2 or later |
| rack-session 2.1.1 | `Rack::Session::Pool` no longer recreates deleted sessions, CVE-2025-46336 | rack-session 2.1.1 or later |
