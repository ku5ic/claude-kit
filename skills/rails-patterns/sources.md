# rails-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Rails versions: https://rubygems.org/gems/rails/versions
- Maintenance policy: https://rubyonrails.org/maintenance
- Upgrade guide: https://guides.rubyonrails.org/upgrading_ruby_on_rails.html
- Security guide: https://guides.rubyonrails.org/security.html

### Version notes

Checked: 2026-11-28 against https://rubygems.org/gems/rails and https://rubyonrails.org/maintenance

- 8.1 (8.1.0 on 2025-10-22, 8.1.4.1 current on 2026-11-04): Job Continuations, the Event Reporter, `bin/ci`, sorted `schema.rb` columns. The maintenance page lists 8.1 and 8.0 only.
- 8.0 (2024-11-07): `params.expect`, Solid Queue, Cache, and Cable, Propshaft, the authentication generator, keyword `enum` removed.
- 7.2 (2024-08-09): jobs deferred to commit, new-app defaults for `allow_browser`, Brakeman, and CI.

## reference/controllers.md

### Claims

- Strong parameters, `params.expect` added in 8.0: https://raw.githubusercontent.com/rails/rails/v8.0.0/actionpack/CHANGELOG.md
- Strong parameters, 400, double brackets, `ForbiddenAttributesError`, `permit!`: https://guides.rubyonrails.org/action_controller_overview.html
- Redirects: https://api.rubyonrails.org/v8.1/classes/ActionController/Redirecting.html
- CSRF, sessions and login: https://guides.rubyonrails.org/security.html

## reference/active-record.md

### Claims

- Queries and N+1, `strict_loading`, `where.associated`, `find_each`, `pluck`, `sanitize_sql_like`: https://guides.rubyonrails.org/active_record_querying.html
- Queries, `in_order_of`: https://api.rubyonrails.org/classes/ActiveRecord/QueryMethods.html
- Scopes: https://guides.rubyonrails.org/active_record_querying.html
- Callbacks: https://guides.rubyonrails.org/active_record_callbacks.html
- Callbacks, `update_all` and `delete_all`: https://api.rubyonrails.org/classes/ActiveRecord/Relation.html
- Enums, keyword form removed: https://guides.rubyonrails.org/8_0_release_notes.html
- Enums, current form and options: https://api.rubyonrails.org/classes/ActiveRecord/Enum.html
- Tokens: https://api.rubyonrails.org/classes/ActiveRecord/TokenFor/ClassMethods.html
- Migrations: https://guides.rubyonrails.org/active_record_migrations.html

## reference/upgrades.md

### Claims

- Autoloading: https://guides.rubyonrails.org/autoloading_and_reloading_constants.html
- Defaults, 8.0 rows: https://guides.rubyonrails.org/8_0_release_notes.html, https://guides.rubyonrails.org/active_job_basics.html, https://guides.rubyonrails.org/caching_with_rails.html, https://guides.rubyonrails.org/asset_pipeline.html
- Defaults, 7.2 rows: https://guides.rubyonrails.org/7_2_release_notes.html
- Defaults, import maps: https://guides.rubyonrails.org/working_with_javascript_in_rails.html
- 8.1: https://guides.rubyonrails.org/8_1_release_notes.html and https://guides.rubyonrails.org/upgrading_ruby_on_rails.html
- 8.0: https://guides.rubyonrails.org/8_0_release_notes.html
- 7.2: https://guides.rubyonrails.org/7_2_release_notes.html and https://guides.rubyonrails.org/upgrading_ruby_on_rails.html
- Credentials: https://guides.rubyonrails.org/security.html

## reference/anti-patterns.md

### Claims

- A query string with input interpolated, `send_file`, open redirects, `perform_deep_munge`: https://guides.rubyonrails.org/security.html
- `order` with a value from the request: https://api.rubyonrails.org/classes/ActiveRecord/QueryMethods.html
- `allow_other_host`, `url_from`: https://api.rubyonrails.org/v8.1/classes/ActionController/Redirecting.html
- `raw` on user input, `safe_join`: https://api.rubyonrails.org/v8.1/classes/ActionView/Helpers/OutputSafetyHelper.html
- `permit!`: https://guides.rubyonrails.org/action_controller_overview.html
- `update_all` or `delete_all`: https://api.rubyonrails.org/classes/ActiveRecord/Relation.html
- A side effect in `after_save`: https://guides.rubyonrails.org/active_record_callbacks.html
- `default_scope`, a lazy-loaded association: https://guides.rubyonrails.org/active_record_querying.html
- `first` with no `order`: https://guides.rubyonrails.org/8_1_release_notes.html
- `config/master.key`: https://guides.rubyonrails.org/security.html
