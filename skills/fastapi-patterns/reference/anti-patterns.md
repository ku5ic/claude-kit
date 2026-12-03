# Anti-patterns

Severity levels: the report-format skill.

Contents: async, routes and responses, errors, dependencies, auth, Pydantic, and app setup.

## `async def` route calling a blocking library

`failure`. A sync ORM query or `requests` call in an `async def` route blocks the server. Make the route `def`, which FastAPI runs in a threadpool and awaits, or switch to an async client.

Enforced by: `ruff` `ASYNC210`, `ASYNC230`, `ASYNC251`, on by default, for HTTP calls, `open`, and `time.sleep` only; no rule reports a sync database driver.

## `return HTTPException(status_code=404)`

`failure`. `HTTPException` is an exception, so raise it, never return it.

## A route returning an ORM object with no `response_model` and no return type

`failure`. The declared response type is what limits the output to its fields and keeps `hashed_password` out. Declare `-> UserRead` or `response_model=UserRead`.

## `raise HTTPException(500, detail=str(exc))`

`failure`. A database or third-party message leaks internals to the client. Log it with `logger.exception(...)` and raise with a generic `detail`.

## `class Config: orm_mode = True` and `@validator` in Pydantic v2

`warning`. Both are deprecated v1 forms, and their `PydanticDeprecatedSince20` warning is a `DeprecationWarning`. Use `model_config = ConfigDict(from_attributes=True)`, `@field_validator`, and `@model_validator`.

## `q: str | None` with no default

`warning`. `str | None` allows `None` as a value but doesn't make the query parameter optional, so omitting it is a 422. Give it `= None`.

## `name: Optional[str]` in a Pydantic v2 model

`warning`. An `Optional[T]` field with no default is required and accepts `None`. Add `= None` for a field callers may omit.

## `assert` inside a validator

`warning`. Asserts are skipped under `python -O`, so the check vanishes. Raise `ValueError`.

## `Model.model_construct(**request_data)`

`warning`. `model_construct()` skips validation, so use it only with data already validated.

## `except Exception: pass` after `yield` in a dependency

`warning`. FastAPI can't see the swallowed exception and logs nothing. Re-raise it, or raise another `HTTPException`.

## `app.dependency_overrides[get_db] = override_get_db` never reset

`warning`. The override stays on the app for every later test. Reset with `app.dependency_overrides = {}` at the end of the test that set it.

## `@app.on_event("startup")` alongside `lifespan=`

`failure`. With a `lifespan` parameter, `startup` and `shutdown` handlers are no longer called. Move them into the lifespan.

## A `lifespan` that a mounted sub-application relies on

`warning`. Lifespan events run only for the main application, never for a mount.

## `CORSMiddleware(allow_origins=["*"], allow_credentials=True)`

`failure`. With `allow_credentials=True`, none of `allow_origins`, `allow_methods`, or `allow_headers` may be `["*"]`; list each origin.

## A mutating route with no auth dependency

`warning`. A `POST`, `PUT`, `PATCH`, or `DELETE` route open to anyone, unless it's meant to be public. Depend on the auth dependency, on the route or on its `APIRouter(dependencies=[...])`.

## `api_key: str = Depends(APIKeyQuery(name="key"))`

`warning`. A key in the URL lands in server logs. Read it with `APIKeyHeader(name="X-API-Key")`.

## `if credentials.password == stored_password:`

`failure`. `==` stops at the first differing character, so response time leaks how much matched. Compare UTF-8 bytes with `secrets.compare_digest()`.

## `SECRET_KEY = "09d25e094faa..."` in source

`failure`. Never ship the docs' example key or any key in source. Generate one with `openssl rand -hex 32` and read it from settings.

Enforced by: `ruff` `S105`, off by default.
