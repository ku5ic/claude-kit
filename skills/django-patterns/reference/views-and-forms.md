# Views and forms

Traps and practices for `views.py` and `forms.py`.

## `@csrf_exempt` on a view that changes state

`failure`. The security docs: be very careful marking a view `csrf_exempt` unless it's absolutely necessary.

## `fields = "__all__"` or `exclude` on a `ModelForm`

`failure`. Every field added to the model later becomes editable, which has led to serious exploits. List the fields in `Meta.fields`.

Enforced by: `ruff` `DJ006` and `DJ007`, off by default.

## A `GET` view that changes data

`failure`. A `GET` is side-effect free. State-changing requests use `POST`.

## A `clean()` that assumes its fields passed

`warning`. `Form.clean()` runs whether or not the field cleaners raised, so a field may be missing from `cleaned_data`. Start from `super().clean()`, which keeps a `ModelForm`'s unique and constraint checks.

## A `clean_<field>()` with no `return`

`warning`. It must return the field's value from `cleaned_data`.

## `form.save(commit=False)` on a form with many-to-many fields

`warning`. Call `form.save_m2m()` after saving the instance.

## A model instance reused after its `ModelForm` failed validation

`info`. Failed validation can leave it inconsistent.

## A field declared on a `ModelForm` by hand

`info`. It doesn't take `max_length` or `required` from the model field.

## A `ModelForm`

`info`. A form that maps to a model is a `ModelForm`, its fields from `Meta.model` and `Meta.fields`. `clean_<field>()` runs after the field's own validation, and not at all when that validation fails.

## Reading `request.POST` after `is_valid()`

`info`. Read `form.cleaned_data`. The unvalidated data is still there, but the validated data is better.

## A database rule in `Form.clean()` alone

`info`. Add it to `Meta.constraints` as well. Constraints are checked during model validation, and a `UniqueConstraint` on fields is a true database constraint.

## A manual `DoesNotExist` catch for one object

`info`. `get_object_or_404(Product, pk=pk)` raises `Http404` instead.

## Rendering a template after a successful `POST`

`info`. Redirect to a `GET`.

## `ListView` or a function-based view

`info`. Class-based views don't replace function-based ones. The generic CRUD views save code, but mixins and a deep inheritance chain make a class harder to read.

## A `def` view longer than the function-size threshold

`warning`. Kit choice. The threshold is the one in `skills/engineering-fundamentals/reference/metric-thresholds.md`. Move its business logic to a model method, manager method, or form, not a longer view.

## `def checkout(request)` that holds the business logic

`info`. Keep business logic in one place, the model or a function it calls. A view parses the request and shapes the response.
