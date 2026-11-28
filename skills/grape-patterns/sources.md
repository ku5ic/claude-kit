# grape-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- README at the release tag: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md
- UPGRADING at the release tag: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/UPGRADING.md
- CHANGELOG: https://raw.githubusercontent.com/ruby-grape/grape/master/CHANGELOG.md
- Versions: https://rubygems.org/api/v1/versions/grape.json

### Version notes

Checked: 2026-11-28 against https://rubygems.org/api/v1/versions/grape.json and https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/grape.gemspec

- 4.1.0 (2026-10-31): Ruby 3.3.1 or later, `error!` raises `Grape::Exceptions::Halt`, stricter params coercion.
- 4.0.0 (2026-09-07): `http_digest` and the 3.x deprecations removed, registrations below a route no longer reach it.
- 4.2.0 is unreleased on master. It raises the floor to Rack 3.1 and ActiveSupport 8.0, applies `rescue_from` and callbacks to every route in scope, and adds `allow_undeclared_params`. Fold it in once it ships.

## reference/params.md

### Claims

- `declared(params)`: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md
- Validators, `given`, `allow_blank`, `exactly_one_of`: https://raw.githubusercontent.com/ruby-grape/grape/master/README.md
- Validators, `@options`, one name per block: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/UPGRADING.md
- Coercion, 4.1 and 4.0 changes: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/UPGRADING.md
- Coercion, `coerce_with`, `Array[JSON]`, `MissingGroupType`: https://raw.githubusercontent.com/ruby-grape/grape/master/README.md
- Reusable params, route params: https://raw.githubusercontent.com/ruby-grape/grape/master/README.md

## reference/endpoints.md

### Claims

- Order of declarations: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md and https://raw.githubusercontent.com/ruby-grape/grape/master/CHANGELOG.md
- Errors, `rescue_from`, `error!`: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md
- Errors, 4.0 and 4.1 changes: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/UPGRADING.md
- Versioning and mounting: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md and https://raw.githubusercontent.com/ruby-grape/grape/master/README.md
- Format, responses, authentication: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md

## reference/upgrades.md

### Claims

- 4.1, 4.0, 3.3: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/UPGRADING.md
- 3.0 to 3.2: https://raw.githubusercontent.com/ruby-grape/grape/master/UPGRADING.md

## reference/anti-patterns.md

### Claims

- `params` passed to a model: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md
- `requires` and `optional` with `values:`: https://raw.githubusercontent.com/ruby-grape/grape/master/README.md
- A bare `rescue` around `error!`, an older version mounted first, `strict: true`, `http_basic`: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/README.md
- `rescue_from` declared below its routes: https://raw.githubusercontent.com/ruby-grape/grape/v4.1.0/UPGRADING.md
- A Float version: https://raw.githubusercontent.com/ruby-grape/grape/master/README.md
- `return` in an endpoint block: https://raw.githubusercontent.com/ruby-grape/grape/master/UPGRADING.md
