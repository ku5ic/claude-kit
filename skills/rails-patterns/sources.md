# rails-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Rails versions: https://rubygems.org/gems/rails/versions
- Maintenance policy: https://rubyonrails.org/maintenance
- Release notes: https://guides.rubyonrails.org/8_1_release_notes.html, https://guides.rubyonrails.org/8_0_release_notes.html, https://guides.rubyonrails.org/7_2_release_notes.html
- Upgrade guide: https://guides.rubyonrails.org/upgrading_ruby_on_rails.html
- Versioned defaults: https://guides.rubyonrails.org/configuring.html
- Security guide: https://guides.rubyonrails.org/security.html

### Version notes

Checked: 2026-12-02 against https://rubygems.org/gems/rails and https://rubyonrails.org/maintenance

- 8.1 (8.1.0 on 2025-10-22, 8.1.4.1 current on 2026-11-04): Job Continuations, the Event Reporter, `bin/ci`, sorted `schema.rb` columns, order-dependent finders deprecated. The maintenance page lists 8.1 with bug fixes until 2026-10-10 and security fixes until 2027-10-10, and 8.0 until 2026-05-07 and 2026-11-07. 8.0.5.2 shipped on 2026-11-04 and 7.2.4 on 2026-09-24, though 7.2 isn't on the page.
- 8.0 (2024-11-07): `params.expect`, Solid Queue, Cache, and Cable, Propshaft, the authentication generator, keyword `enum` removed.
- 7.2 (2024-08-09): jobs deferred to commit, new-app defaults for `allow_browser`, Brakeman, and CI.
- 8.2 has edge release notes and no release, beta, or RC.

### Claims

- Default 8.1, maintenance dates: https://rubygems.org/gems/rails and https://rubyonrails.org/maintenance

## reference/upgrades.md

### Claims

- 8.1 rows: https://guides.rubyonrails.org/8_1_release_notes.html and https://guides.rubyonrails.org/upgrading_ruby_on_rails.html; the finder-order condition: https://guides.rubyonrails.org/configuring.html, `raise_on_missing_required_finder_order_columns`
- 8.1 and 8.0 `load_defaults` rows: https://guides.rubyonrails.org/configuring.html, "Versioned Default Values"
- 8.0 rows: https://guides.rubyonrails.org/8_0_release_notes.html
- 8.0 `params.expect` and its 400: https://guides.rubyonrails.org/action_controller_overview.html
- 8.0 enum forms: https://api.rubyonrails.org/classes/ActiveRecord/Enum.html
- 8.0 Solid Queue, the `async` adapter: https://guides.rubyonrails.org/active_job_basics.html; Solid Cache, `--skip-solid`: https://guides.rubyonrails.org/caching_with_rails.html
- 7.2 rows: https://guides.rubyonrails.org/7_2_release_notes.html and https://guides.rubyonrails.org/upgrading_ruby_on_rails.html
- 7.1 encryption digest: https://guides.rubyonrails.org/upgrading_ruby_on_rails.html

## reference/anti-patterns.md

### Claims

- SQL with input interpolated: https://guides.rubyonrails.org/security.html
- `order` with a request value, `Arel.sql`: https://api.rubyonrails.org/classes/ActiveRecord/QueryMethods.html
- `raw`, `safe_join`: https://api.rubyonrails.org/v8.1/classes/ActionView/Helpers/OutputSafetyHelper.html; `sanitize` in attributes: https://api.rubyonrails.org/classes/ActionView/Helpers/SanitizeHelper.html
- `update_all` and `delete_all`: https://api.rubyonrails.org/classes/ActiveRecord/Relation.html and https://guides.rubyonrails.org/active_record_callbacks.html
- N+1 and `strict_loading`, `take` with no order: https://guides.rubyonrails.org/active_record_querying.html
- Caching Active Record objects: https://guides.rubyonrails.org/caching_with_rails.html
- `perform_deep_munge`, `config/master.key`: https://guides.rubyonrails.org/security.html
- `config.hosts`: https://guides.rubyonrails.org/security.html and https://guides.rubyonrails.org/configuring.html
- Active Storage public controllers, variant transformations: https://guides.rubyonrails.org/active_storage_overview.html
- `Enforced by` lines: https://raw.githubusercontent.com/rubocop/rubocop-rails/v2.38.0/config/default.yml, and Brakeman's checks at https://github.com/presidentbeef/brakeman/tree/v8.1.1/lib/brakeman/checks

## reference/controllers.md

### Claims

- `permit!`, `expect` with an empty hash, double brackets, `ForbiddenAttributesError`, the private method, sessions, action callbacks overwritten: https://guides.rubyonrails.org/action_controller_overview.html
- Redirects, `url_from`, `action_on_open_redirect`: https://api.rubyonrails.org/v8.1/classes/ActionController/Redirecting.html and https://guides.rubyonrails.org/security.html
- `send_file`, CSRF, `protect_from_forgery with: :exception`, `except:` for security actions, `reset_session`, session size and secrets, `force_ssl`, `secret_key_base`: https://guides.rubyonrails.org/security.html
- `rate_limit`: https://api.rubyonrails.org/classes/ActionController/RateLimiting/ClassMethods.html
- `Enforced by` lines: Brakeman's checks at https://github.com/presidentbeef/brakeman/tree/v8.1.1/lib/brakeman/checks

## reference/models.md

### Claims

- Callbacks: https://guides.rubyonrails.org/active_record_callbacks.html
- `default_scope`, scopes: https://guides.rubyonrails.org/active_record_querying.html
- Enum positions and options: https://api.rubyonrails.org/classes/ActiveRecord/Enum.html
- Uniqueness, `validates_associated`, `\A` and `\z`: https://guides.rubyonrails.org/active_record_validations.html and https://guides.rubyonrails.org/security.html
- `:destroy_async`, `:nullify`, polymorphic renames: https://guides.rubyonrails.org/association_basics.html
- `has_secure_password`: https://guides.rubyonrails.org/security.html; 72 bytes: https://api.rubyonrails.org/classes/ActiveModel/SecurePassword/ClassMethods.html
- Tokens: https://api.rubyonrails.org/classes/ActiveRecord/TokenFor/ClassMethods.html
- `Enforced by` lines: https://raw.githubusercontent.com/rubocop/rubocop-rails/v2.38.0/config/default.yml

## reference/migrations.md

### Claims

- `change`, `reversible`, data in migrations, `add_reference`, schema format: https://guides.rubyonrails.org/active_record_migrations.html
- `disable_ddl_transaction!`: https://guides.rubyonrails.org/active_record_migrations.html, could not verify: the fetch returned only fragments of the section
- `Enforced by` line: https://raw.githubusercontent.com/rubocop/rubocop-rails/v2.38.0/config/default.yml

## reference/practices.md

### Claims

- `includes`, `preload`, `eager_load`, `strict_loading`, `where.associated`, `find_each`, `pluck`, `sanitize_sql_like`: https://guides.rubyonrails.org/active_record_querying.html
- `in_order_of`: https://api.rubyonrails.org/classes/ActiveRecord/QueryMethods.html
- Autoloading, `to_prepare`, `autoload_lib`: https://guides.rubyonrails.org/autoloading_and_reloading_constants.html and https://guides.rubyonrails.org/configuring.html
- Credentials, `filter_parameters`, Content-Security-Policy: https://guides.rubyonrails.org/security.html
- Jobs taking records: https://guides.rubyonrails.org/active_job_basics.html

## reference/tooling.md

### Claims

- Brakeman 8.1.1, optional checks: https://rubygems.org/gems/brakeman, https://brakemanscanner.org/docs/options/, and https://raw.githubusercontent.com/presidentbeef/brakeman/v8.1.1/lib/brakeman/checks/check_unscoped_find.rb
- rubocop-rails 2.38.0: https://rubygems.org/gems/rubocop-rails and https://raw.githubusercontent.com/rubocop/rubocop-rails/v2.38.0/config/default.yml; pending cops: https://docs.rubocop.org/rubocop/latest/versioning.html
- rubocop-rails-omakase 1.1.0: https://rubygems.org/gems/rubocop-rails-omakase and https://raw.githubusercontent.com/rails/rubocop-rails-omakase/main/rubocop.yml
- Brakeman and RuboCop in the 7.2 CI workflow: https://guides.rubyonrails.org/7_2_release_notes.html
- `zeitwerk:check`: https://guides.rubyonrails.org/autoloading_and_reloading_constants.html
