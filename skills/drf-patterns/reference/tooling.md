# Tooling

No ruff rule reports a DRF serializer, view, permission, or filter; `DJ007` covers a Django `ModelForm` only.

| Tool          | Default rule set                                                                       | Rules to turn on | Runs in                                     |
| ------------- | -------------------------------------------------------------------------------------- | ---------------- | ------------------------------------------- |
| ruff 0.17.6   | Ruff's curated default set, with no `DJ` rule and from `S` only `S102`, `S110`, `S112` | None             | `ruff check`                                |
| Django checks | DRF registers `rest_framework.W001` for `PAGE_SIZE` with no `DEFAULT_PAGINATION_CLASS` | None             | `manage.py check`, and before most commands |
