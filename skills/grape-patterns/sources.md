# grape-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- README at the release tag: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/README.md
- UPGRADING at the release tag: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/UPGRADING.md
- CHANGELOG at the release tag: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/CHANGELOG.md
- Security advisories: https://github.com/ruby-grape/grape/security/advisories
- grape-entity README: https://raw.githubusercontent.com/ruby-grape/grape-entity/master/README.md
- Versions: https://rubygems.org/api/v1/versions/grape.json

### Version notes

Checked: 2026-12-20 against https://rubygems.org/gems/grape and https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/grape.gemspec

- 4.2.0 (2026-12-17, latest 4.2.2 on 2026-12-18): Rack 3.1 and ActiveSupport 8.0, registrations reach every route of their scope, a mounted API keeps its superclass's declarations, and GHSA-5xm8-8cc5-hhjg is fixed, as in 4.1.1, 4.0.2, and 3.3.6.
- 4.1.0 (2026-10-31): Ruby 3.3.1 or later, `error!` raises `Grape::Exceptions::Halt`, stricter params coercion, `Rack::Head` around the router.
- 4.0.0 (2026-09-07), 4.0.1 (2026-09-15): `http_digest` and the 3.x deprecations removed, registrations below a route no longer reach it.

### Claims

- Supported versions: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/SECURITY.md
- Default 4.2, Ruby 3.3.1, ActiveSupport 8.0, Rack 3.1: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/grape.gemspec and https://rubygems.org/gems/grape

## reference/upgrades.md

### Claims

- GHSA-5xm8-8cc5-hhjg: https://github.com/ruby-grape/grape/security/advisories/GHSA-5xm8-8cc5-hhjg
- 4.2, 4.1, 4.0, 3.3, and 3.0 rows: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/UPGRADING.md
- 4.1 `raise_rescue_handler_errors`: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/CHANGELOG.md
- 3.3 generic 500: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/README.md, "Re-raising from a `rescue_from` block"

## reference/anti-patterns.md

### Claims

- `declared(params)`, `before` filters, `allow_blank`, `values:`, `regexp:`, `mutually_exclusive`, `given` and `as:`, custom validator names and freezing, `error!` and `Halt`, `rescue_from` order and above its routes, `:all`, `after` and `finally`, version mount order, `strict:` and `cascade`, `Rack::Cascade`, the catch-all 404, dotted path values, `http_basic`: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/README.md
- A registration below a route on 4.0, 4.1, and 4.2, and `configuration` always truthy in a class body: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/UPGRADING.md
- A Float version turned into a String before 4.2: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/UPGRADING.md, "`version` raises `ArgumentError` on a positional options Hash, or any version that is not a String, Symbol or Integer"
- Remounting runs the blocks once per mount, and a mounted Rack app skips the API's authentication: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/README.md, "Mounting"
- Duplicate exposures: https://raw.githubusercontent.com/ruby-grape/grape-entity/master/README.md

## reference/practices.md

### Claims

- `declared`, `include_missing`, `evaluate_given`, coercion, `Array[JSON]`, `MissingGroupType`, `IncompatibleOptionValues`, reusable params, route params, `before` and `after` inherited around `mount`, `rescue_from :grape_exceptions`, versioning, formats, status codes, `body false`, grape-entity, `http_basic`, OAuth2: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/README.md
- Unknown `use` name raises at class definition in 4.1, at compile in 4.2: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/UPGRADING.md, "no longer raises `Params :name not found!` as the API class is defined"
- `version`, `format`, `content_type`, and `prefix` apply to what's declared after them: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/README.md; `status` after `body false`: could not verify, no sentence found in the README at the tag
- `present` and a top-level `::Entity`: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/CHANGELOG.md, #2825
- `rescue_from :grape_exceptions` since 4.0: https://raw.githubusercontent.com/ruby-grape/grape/v4.2.2/UPGRADING.md

## reference/tooling.md

### Claims

- rubocop-grape 0.5.0 and its defaults: https://rubygems.org/gems/rubocop-grape and https://raw.githubusercontent.com/kakubin/rubocop-grape/master/config/default.yml
- Brakeman checks Rails apps: https://github.com/presidentbeef/brakeman
