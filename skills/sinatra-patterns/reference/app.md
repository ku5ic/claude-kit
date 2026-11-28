# The app

## Classic and modular

- Classic style allows one Sinatra app per Ruby process, and its DSL lands in the main namespace.
- `Sinatra::Base` is a blank slate, with most options off, the built-in server included. Subclass `Sinatra::Application` to get the classic defaults in a modular app.

| Setting            | Classic and `Sinatra::Application` | `Sinatra::Base`             |
| ------------------ | ---------------------------------- | --------------------------- |
| `run`              | when the file is the one started   | `false`                     |
| `logging`          | `true`                             | `false`                     |
| `method_override`  | `true`                             | `false`                     |
| `inline_templates` | `true`                             | `false`                     |
| `static`           | `true`                             | when `public_folder` exists |

- A `config.ru` is for another Rack handler, several `Sinatra::Base` subclasses, or Sinatra as middleware. Moving to modular style doesn't need one.
- Since 4.0, an app that starts its own server needs the `rackup` gem. Puma is the default server since 3.1.

## Routes and filters

- `halt` stops the request in a route or filter, with an optional status, headers, and body.
- `pass` leaves the route and tries the next match. With none left, the response is 404.
- A `before` filter runs before every request and an `after` filter after it. An `after` filter reaches the body only through `body`. Both take a path pattern and conditions.
- `not_found` runs on `Sinatra::NotFound` or a 404. `error` runs for an exception from a route or filter.

## Settings

- `configure :production do ... end` runs in that environment only. `configure` with no argument runs in all of them.
- `environment` comes from `APP_ENV`, then `RACK_ENV`, else development. `show_exceptions` is on in development and `raise_errors` in test.
- `bind` is `localhost` in development and `0.0.0.0` otherwise, for the built-in server only.

## Responses

- `default_content_type` is `text/html`. Register other types with `mime_type`.
- `send_file` serves through `Rack::Files`, calls `not_found` for a missing file, and takes the type from the extension, else `application/octet-stream`.
- `stream` depends on the web server. Check `out.closed?`, since the client can disconnect.

## Extensions

- `register` adds a module to the class and calls its `registered(self)`.
- sinatra-contrib holds `sinatra/json`, `content_for`, `cookies`, `namespace`, `respond_with`, `config_file`, `required_params`, and more. `require 'sinatra/contrib'` loads the common set.
- In modular style, each extension is included by hand, `register Sinatra::Namespace` or `helpers Sinatra::ContentFor`.
- sinatra-contrib's reloader is deprecated since 3.0.
