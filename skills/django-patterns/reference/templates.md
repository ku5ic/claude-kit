# Templates

Traps and practices for template files.

## `|safe`, `{% autoescape off %}`, or `mark_safe()` on user-controlled content

`failure`. Cross-site scripting. Output it as plain `{{ comment }}`. A filter after `safe` can make the content unsafe again, and `safe` never goes on `striptags` output.

Enforced by: `ruff` `S308`, for `mark_safe`, off by default.

## `<div class={{ var }}>`

`failure`. An unquoted attribute can run attacker JavaScript despite auto-escaping. Quote it.

## `escapejs` inside a JavaScript template literal

`warning`. `escapejs` doesn't make a string safe there. Use `json_script`.

## A POST form without `{% csrf_token %}`, or with it on a form to an external URL

`failure`. Every POST form to your own site needs the tag inside it. On a form posting elsewhere, the tag leaks the token.

## `{% for o in orders %}{{ o.customer.name }}{% endfor %}`, or a tag that calls the ORM

`failure`. Templates call callables without showing it, so each pass can query the database. Fetch with `select_related` or `prefetch_related` in the view.

## `{% url my_view %}` without quotes

`warning`. Quote the URL pattern name: `{% url "my_view" %}`.

## `{{ a|add:b }}` on numeric strings

`warning`. Numeric strings are summed, not concatenated.

## A `{% block %}` inside `{% if %}`

`warning`. Blocks are evaluated first, so the block is always overridden, whatever the condition.

## `{{ misspelled_var }}`

`info`. It renders as `string_if_invalid`, an empty string by default, with no error.

## `Template(user_text)` from an untrusted author

`warning`. The template system isn't safe against untrusted template authors.

## `{{ var }}` auto-escaping

`info`. Every variable tag escapes `<`, `>`, `'`, `"`, and `&`. String literals in tags and filters aren't escaped.

## `{% extends %}` and `{% include %}`

`info`. `{% extends %}` is the first tag in its template, and child templates fill the base's blocks. `{% include %}` renders a partial with no shared state between included templates.

## `{{ obj.method }}` that needs an argument

`info`. A template can't pass arguments to a method. Calculate the data in the view.

## `TEMPLATES["OPTIONS"]["context_processors"]`

`info`. For data shared by all templates. View-specific data goes in that view's context.
