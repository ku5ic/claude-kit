# Practices

From the FastAPI and Pydantic docs; the kit's own choices are marked.

Contents: async, dependencies, responses, errors, schemas, auth, OpenAPI, and app setup.

## `def` for a route or dependency that calls a blocking library

`info`. FastAPI runs a `def` route or dependency in an external threadpool and awaits it, and calls an `async def` one directly. Use `async def` only when it awaits an async library such as httpx or asyncpg; when unsure, use `def`. Both mix freely in one app.

## Heavy computation in a task queue, not the route

`info`. A CPU-bound or long job belongs in a separate worker such as Celery. `BackgroundTasks` suits small work that needs the same app's objects, such as sending an email.

## `user: Annotated[User, Depends(get_current_user)]`

`info`. The docs recommend `Annotated` over a `= Depends(...)` default for every dependency and parameter, and `Query` inside `Annotated` takes no `default`.

Enforced by: `ruff` `FAST002`, off by default.

## `yield db` inside `try`/`finally` in a dependency

`info`. The code after `yield` runs after the response is sent, so a streamed response can still use the resource. `Depends(get_db, scope="function")` closes it before the response instead.

## `commons: Annotated[CommonQueryParams, Depends()]`

`info`. A class is a dependency too; `Depends()` with no argument calls the annotated class.

## `Depends(get_nonce, use_cache=False)`

`info`. FastAPI calls a dependency once per request and shares the result; `use_cache=False` calls it at every use.

## `@lru_cache` on `get_settings()`

`info`. Settings read from the environment or a `.env` file are built once, and a test overrides them with `app.dependency_overrides[get_settings]`.

## `-> UserRead`, or `response_model=UserRead` when the function returns another type

`info`. The return type alone validates, filters, and documents the response. When the function returns an ORM object or a `dict`, declare `response_model=UserRead`, which takes priority over the annotation.

## `UserCreate` as the body and `UserRead` as the response

`info`. Separate input and output models keep `password` out of the response. `response_model_include` and `response_model_exclude` still publish the full model's schema, so the docs prefer separate classes.

## `item.model_dump(exclude_unset=True)` for a PATCH

`info`. Apply only the fields the client sent, with `stored.model_copy(update=update_data)`. `response_model_exclude_unset=True` returns only the fields set on the returned object.

## `status_code=status.HTTP_201_CREATED`

`info`. Kit choice. A `fastapi.status` constant for every status code, on the decorator and in `HTTPException`, never a bare integer.

## `raise HTTPException(status_code=401, detail="...", headers={"WWW-Authenticate": "Bearer"})`

`info`. A 401 carries a `WWW-Authenticate` header: `Bearer` for a token, `Basic` for HTTP Basic.

## `@app.exception_handler(StarletteHTTPException)`

`info`. Register a handler for Starlette's `HTTPException`, so it also catches the ones Starlette's routing and middleware raise. An application error many routes raise gets its own `@app.exception_handler(MyError)` returning a `JSONResponse`.

## `@app.exception_handler(RequestValidationError)`

`info`. FastAPI answers a validation failure with 422 and per-field errors on its own. Override this handler only to change the body's shape, and never return `str(exc)`, which carries file names and lines.

## `model_config = ConfigDict(from_attributes=True)`

`info`. A schema read from a SQLAlchemy object needs `from_attributes=True`. Other `ConfigDict` options include `validate_by_name=True`, `validate_default=True`, since defaults aren't validated otherwise, and `str_strip_whitespace=True`.

## `age: Annotated[int, Field(ge=0, le=150)]`

`info`. `Field()` carries constraints (`gt`, `ge`, `lt`, `le`, `min_length`, `max_length`, `pattern`) and metadata (`default_factory`, `title`, `description`).

## `@field_validator("name")` with `@classmethod`

`info`. The default `mode="after"` gets the coerced value and must return it; `mode="before"` gets raw input of any type.

## `@model_validator(mode="after")` returning `self`

`info`. An `after` model validator is an instance method that returns the validated instance. A `before` one is a `@classmethod` that gets the raw data as `Any`.

## `oauth2_scheme = OAuth2PasswordBearer(tokenUrl="token")`

`info`. `tokenUrl` is the relative path of the token route, which takes `Annotated[OAuth2PasswordRequestForm, Depends()]` and returns `access_token` and `token_type`. `get_current_user` runs `jwt.decode(token, SECRET_KEY, algorithms=[ALGORITHM])` and loads the user from the string `sub` claim.

## `password_hash = PasswordHash.recommended()`

`info`. Hash passwords with `pwdlib`, whose recommended algorithm is Argon2. Never store plaintext.

## `verify_password(password, DUMMY_HASH)` for an unknown username

`info`. Run the hash check even when the user doesn't exist, so the response time doesn't reveal which usernames exist.

## `OAuth2PasswordBearer(tokenUrl="token", auto_error=False)`

`info`. With no credentials the dependency gets `None` instead of a 401, for optional auth. Type it `str | None`.

## `openapi_url=settings.openapi_url`, empty in production

`info`. An empty `openapi_url` disables the schema and both docs UIs. The docs warn that hiding them is security through obscurity, not protection.

## `license_info={"name": "Apache 2.0", "identifier": "Apache-2.0"}`

`info`. On FastAPI 0.99.0 and later, an SPDX `identifier` replaces `url`; the two are mutually exclusive.

## `FastAPI(openapi_tags=[...])` with `tags=["orders"]` on each route

`info`. Tag metadata takes `name`, `description`, and `externalDocs`. A route's `summary`, `description`, and `response_description` fill its docs, and `include_in_schema=False` hides it.

## `FastAPI(lifespan=lifespan)`

`info`. Startup and shutdown code goes in one `lifespan` async context manager, which the docs recommend over the deprecated `startup` and `shutdown` events.
