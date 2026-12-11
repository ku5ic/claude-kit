# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| Brakeman 8.1.1 | Every check but the optional ones, such as `CheckUnscopedFind`; `brakeman --optional-checks` lists them | None for the Traps here; `brakeman -A` runs every check | `brakeman`, in the CI workflow of a 7.2 or later app |
| rubocop-rails 2.38.0 | The `Rails` cops its `config/default.yml` enables; cops added since the last major RuboCop version are pending and stay off | `Rails/DefaultScope` | `rubocop` with rubocop-rails loaded |
| rubocop-rails-omakase 1.1.0 | Style only: it turns off the `Rails`, `Security`, and `Lint` departments, then turns selected layout and style cops back on | `Rails/OutputSafety`, `Rails/SkipsModelValidations`, `Rails/EnumHash`, `Rails/UniqueValidationWithoutIndex`, `Rails/ReversibleMigration`, `Rails/DefaultScope` | `rubocop`, in the CI workflow of a 7.2 or later app |
| `bin/rails zeitwerk:check` | Checks that every file's path matches the constant it defines | None | CI |
