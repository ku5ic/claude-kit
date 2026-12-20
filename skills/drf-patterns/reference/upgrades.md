# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| DRF 3.18.2 | Fixes three advisories: large `Accept` headers, non-text encoding charsets, and a `TokenProxy` deletion that kept the token | Upgrade to 3.18.2 or later |
| DRF 3.18.2 | A `blank=True` field in a unique constraint is no longer treated as required | Expect it to be optional |
| django-filter 26.2 | `LinkWidget` escapes label text, and Python 3.10 is dropped | Python 3.11 or later; `mark_safe()` on a label meant to hold HTML, never on one built from user input |
| DRF 3.18.1 | `FloatField` rejects `nan` and `inf` | Send finite values |
| DRF 3.18.0 | Errors from a `many=True` serializer are a dict keyed by the index of each invalid item; `LIST_SERIALIZER_ERRORS_AS_DICT = False` restores the list format until 3.20 | Read errors by item index |
| DRF 3.18.0 | Django 4.2, 5.0, and 5.1 are dropped | Django 5.2 or later, or stay on DRF 3.17 |
| django-filter 26.1 | The DRF integration requires DRF 3.18 | DRF 3.18 with django-filter 26.1 |
| DRF 3.17.2 | `DATA_UPLOAD_MAX_MEMORY_SIZE` is enforced when parsing `request.data` | Raise it for an endpoint that takes larger bodies |
| DRF 3.17.0 | CoreAPI support is removed, and Python 3.9 is dropped | drf-spectacular for schemas |
| django-filter 25.1 | The built-in API schema generation methods are removed | drf-spectacular |
| DRF 3.15.0 | A partial serializer has no required fields, and a model field's `default` carries over to the serializer field | Expect omitted fields to pass validation on `PATCH` |
| DRF 3.15.0 | The semantics of OR between two composed permission classes change | Re-test composed permissions |
| DRF 3.15.0 | A router raises `ImproperlyConfigured` when a `basename` repeats, and the default path converter is `str` | A unique `basename` per registration |
