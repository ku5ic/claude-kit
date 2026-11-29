# Admin

Traps and practices for `admin.py`.

## `has_module_permission` or an object-level view permission as access control

`failure`. Overriding `has_module_permission` doesn't restrict the view, add, change, or delete views, and object-level view permissions don't hide objects from the changelist, related choices, or autocomplete. Restrict the querysets, such as `get_queryset()` returning `qs.filter(owner=request.user)` for a non-superuser.

## `has_change_permission` as the only enforcement of a rule

`warning`. `has_add_permission`, `has_change_permission`, `has_delete_permission`, and `has_view_permission` mirror the application's own rules, never replace them.

## Query-string lookups through `lookup_allowed()`

`warning`. Sanitize them to prevent unauthorized data exposure.

## A `save_model` or `delete_model` override that vetoes

`warning`. It must save or delete the object. These hooks aren't for veto.

## Mutating what a `get_*` hook returns

`warning`. The hooks return the class attribute itself, not a copy.

## Untrusted text in `fieldsets` descriptions, or HTML in `list_display`

`warning`. `fieldsets` descriptions aren't escaped. `list_display` output is escaped; build your own markup with `format_html()`.

## Custom URLs in `get_urls()`

`warning`. Admin URL patterns are very permissive, so prepend custom ones.

## `admin.site.register(Model)` with no `ModelAdmin`

`info`. Register a `ModelAdmin` with `@admin.register(Product)`, with `list_display` and `search_fields`.

## `search_fields`, `show_facets`, and `show_full_result_count` on a large table

`info`. `search_fields` uses `icontains` by default, so search only indexed fields on a large table. `show_facets = admin.ShowFacets.NEVER` skips the facet queries, which grow with the number of filters, and `show_full_result_count = False` skips the full-table count.

## `readonly_fields`

`info`. With `fields` or `fieldsets` set, a read-only field shows only when it's listed there too.

## `admin.site` as the product's front end

`info`. The admin is an internal management tool. A process-centric interface needs your own views.
