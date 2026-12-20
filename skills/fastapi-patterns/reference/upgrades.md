# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Starlette 1.11.2 | Stops regex backtracking on a route with several parameters in one segment, such as `/date/{year}-{month}-{day}`, and `StaticFiles` on Windows rejects a path with a colon. A later parameter in the segment no longer matches the separator before it | 1.11.2 or later in the lockfile; a 404 where a value holds the separator is expected |
| Starlette 1.11.1 | A path that ends in `%0A` no longer matches a literal route | 1.11.1 or later |
| Starlette 1.9 | `TestClient` streams response bodies, so `client.stream()` returns before the app finishes | Read the stream to its end before asserting on side effects |
| FastAPI 0.162.6 | Python 3.10 is dropped | Python 3.11 or later |
| FastAPI 0.162.0 | An omitted `bool` form field uses its declared default or fails as missing, no longer `False` | `remember: Annotated[bool, Form()] = False` for an HTML checkbox |
| Pydantic 2.14.2 | In JSON validation, a key that matches only an unused alias or field name is extra data, no longer dropped silently | Expect it to fail under `extra="forbid"` |
| FastAPI 0.155.0 | `**extra` is removed from `Path`, `Query`, `Header`, `Cookie`, `Body`, `Form`, and `File`, and an unknown keyword raises `TypeError` | `Query(json_schema_extra={"custom": "value"})` |
| FastAPI 0.151.0 | A JSON `null` is no longer an omitted value: a non-nullable `Body` rejects it even with a default | `int \| None` for a body value that may be `null` |
| FastAPI 0.150.0 | An unselected browser file input counts as missing | A default for an optional `File` |
| FastAPI 0.149.0 | An empty string in a form model's scalar field counts as missing | A default for a field a form may leave empty |
| FastAPI 0.148.0 | Defaults of omitted `Query`, `Header`, `Cookie`, and `Form` values aren't validated | `Query(validate_default=True)` or `Field(validate_default=True)` when a validator must run |
| FastAPI 0.146.0 | The `root_path` parameter of `FastAPI()` is deprecated | `fastapi run --root-path /api/v1` |
| FastAPI 0.145.0 | `openapi_prefix` and `**extra` are removed from `FastAPI()` | `fastapi run --root-path` |
| Starlette 1.0 | `TemplateResponse(name, context)` is removed, `Jinja2Templates` autoescapes by default, and `on_startup`, `on_shutdown`, and `on_event()` are removed from Starlette | `templates.TemplateResponse(request, "page.html", context)`, and `lifespan=` |
| FastAPI 0.137.0 | `router.routes` is a tree of intermediate objects, not a plain list of `APIRoute` | Path operation decorators and `include_router()`, never edits to `router.routes` |
| FastAPI 0.136.3 | A header with an underscore is rejected under `convert_underscores=True`, the default | Send `x-token`, not `x_token` |
| FastAPI 0.132.0 | A JSON request needs a valid JSON `Content-Type`, through `strict_content_type`, on by default | `strict_content_type=False` only for clients that can't send it |
| FastAPI 0.131.0 | `ORJSONResponse` and `UJSONResponse` are deprecated | A `response_model` or return type, which Pydantic serializes |
| FastAPI 0.129.0 | Python 3.9 is dropped | Python 3.10 or later |
| FastAPI 0.128.0 | `pydantic.v1` models are no longer supported | Pydantic v2 models |
| FastAPI 0.126.0 | Pydantic v1 is dropped, and Pydantic 2.7 is the minimum | Pydantic v2 |
| FastAPI 0.122.0 | Security classes answer missing credentials with `401`, not `403` | Expect `401` in tests and clients |
| Pydantic 2.12.0 | An `after` model validator written as a class method warns, an error in 2.12.0 to 2.12.2 | An instance method that returns `self` |
| Pydantic 2.11 | `model_fields` and `model_computed_fields` on an instance are deprecated, and `populate_by_name` is not recommended | `type(obj).model_fields`, and `validate_by_name=True` |
| FastAPI 0.118.0 | Exit code after `yield` in a dependency runs after the response is sent again, so a `StreamingResponse` can use the resource | `Depends(get_db, scope="function")` to close it before the response |
| FastAPI 0.112.0 | `pip install fastapi` no longer installs the standard dependencies | `pip install "fastapi[standard]"` |
| FastAPI 0.110.0 | A dependency with `yield` that catches an exception must raise again | `raise` at the end of the `except` block |
