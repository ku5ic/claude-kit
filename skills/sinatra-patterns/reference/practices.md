# Practices

From the Sinatra README, rack-protection, and sinatra-contrib.

Contents: the app class, routes and filters, settings and errors, responses, extensions, sessions, and protection.

## `class App < Sinatra::Base`

`info`. `Sinatra::Base` is a blank slate with most options off, the built-in server included: `run`, `logging`, `method_override`, and `inline_templates` are off, and `static` is on only when `public_folder` exists. Subclass `Sinatra::Application` for the classic defaults. Switching to modular style doesn't need a `config.ru`.

## `halt 403` and `pass`

`info`. `halt` stops the request in a route or filter, with an optional status, headers, and body. `pass` leaves the route for the next match, and with none left the response is 404.

## `before '/admin/*' do`

`info`. A `before` filter runs before each request and an `after` filter after it. Both take a path pattern and conditions.

## `not_found do` and `error do`

`info`. `not_found` runs on `Sinatra::NotFound` or a 404, and `error` on an exception from a route or filter. In the test environment `raise_errors` is on, so set it to `false` for a test of an `error` handler.

## `configure :production do`

`info`. A `configure` block with an environment runs only there, and one with none runs in all. `environment` comes from `APP_ENV`, then `RACK_ENV`, else development. `show_exceptions` is on in development, and `bind` is `localhost` in development and `0.0.0.0` otherwise, for the built-in server only.

## `mime_type :foo, 'text/foo'`

`info`. `default_content_type` is `text/html`. Register other types by file extension with `mime_type`.

## `send_file path`

`info`. It serves through `Rack::Files`, calls `not_found` for a missing file, and takes the type from the extension, else `application/octet-stream`.

## `register Sinatra::Namespace`

`info`. `register` adds a module to the class and calls its `registered(self)`. `require 'sinatra/contrib'` loads sinatra-contrib's common extensions; in modular style each one is registered or included by hand, as `register Sinatra::Namespace` or `helpers Sinatra::ContentFor`.

## `set :session_store, Rack::Session::Pool`

`info`. It keeps session data on the server instead of in the cookie. Session-based protection is set up only when sessions are on.

## `use Rack::Protection::AuthenticityToken`

`info`. On by default: `PathTraversal`, `FrameOptions`, `HttpOrigin`, `IPSpoofing`, `JsonCsrf`, `RemoteToken`, and `XSSHeader`. `AuthenticityToken`, `ContentSecurityPolicy`, `StrictTransport`, `ReferrerPolicy`, `CookieTossing`, `EscapedParams`, `FormToken`, `RemoteReferrer`, and `SessionHijacking` are off unless added. `AuthenticityToken` answers a form without its token with 403. Enable the HTTPS headers, such as `StrictTransport`, in production only.

## `set :host_authorization, permitted_hosts: ['example.org']`

`info`. Host authorization checks the `Host`, `X-Forwarded-Host`, and `Forwarded` headers and answers 403 for a host not listed. Entries are hostnames or `IPAddr` objects; a leading dot matches the domain and its subdomains.
