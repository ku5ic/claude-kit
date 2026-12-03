# Practices

From the Python docs, PEPs, and the tools' docs; the kit's own choices are marked.

Contents: typing, async, errors, the standard library, Pydantic at trust boundaries, packaging, logging and structlog, and prometheus-client.

## `type Pair[T] = tuple[T, T]` and `class Repo[T: Base]:`

`info`. On a 3.12 floor, PEP 695 syntax replaces `TypeVar` and `Generic[T]`; supporting 3.11, keep `TypeVar("T", bound=Base)` with `Generic[T]`.

Enforced by: `ruff` `UP040`, `UP046`, `UP047`, on by default, when the target is 3.12 or later.

## `def with_name(self, name: str) -> Self:`

`info`. On 3.11 and later, return `typing.Self` (PEP 673) from a fluent method or factory, not a `TypeVar` bound to the class.

Enforced by: `ruff` `PYI019`, on by default.

## `def total(items: Iterable[Item]) -> list[Item]:`

`info`. For arguments, prefer protocols and abstract types such as `Iterable`, `Mapping`, and `Protocol`; for return values, concrete types.

## `PositiveInt = Annotated[int, Gt(0)]`

`info`. `Annotated` attaches metadata that type checkers and runtime tools such as Pydantic read.

## `strict = true` under `[tool.mypy]`

`info`. Kit choice. First-party code runs under mypy `--strict` or pyright `strict`, and new code under a non-strict package is a finding. mypy's docs call passing `--strict` the goal.

## `[[tool.mypy.overrides]]` with `module = ["legacy.*"]`

`info`. When strictness can't be uniform, first-party code stays strict and legacy modules and unstubbed libraries get per-module overrides. To raise it, turn the flag on globally, override the modules that fail, and remove the overrides one at a time. Precedence runs from an inline comment, to a concrete module name, a wildcard, the command line, and global config. pyright does the same with per-path `executionEnvironments`.

## `async with asyncio.TaskGroup() as tg:`

`info`. On 3.11 and later, a `TaskGroup` awaits every task at exit, cancels the rest when one fails, and raises the failures together as an `ExceptionGroup`. `asyncio.gather` leaves the siblings running after one raises, so use it only when that is the goal.

## `anyio` in a library that runs under asyncio and trio

`info`. Kit choice. anyio only where code must run on both backends, or needs its timeout discipline; application code that owns its loop uses `asyncio.TaskGroup`.

## `with anyio.move_on_after(5.0):`

`info`. `move_on_after` exits the block on timeout and `fail_after` raises `TimeoutError`. Cancellation is level-triggered, so a task in a cancelled scope gets cancelled at every yield point until it leaves it, and cancelling a scope cancels every scope nested in it.

## `class NotFoundError(AppError):`

`info`. Kit choice. A base `AppError` with named subclasses, so callers catch a category and never match a message string. Derive from `Exception`, never `BaseException`.

## `with open(path) as f:`

`info`. `with` releases a context-managed resource; `try`/`finally` cleans up anything else.

## `@dataclass(frozen=True, slots=True)`

`info`. Kit choice. Value objects are frozen, with `slots` on 3.10 and later; a mutable dataclass only when mutation is the point.

## `for chunk in itertools.batched(rows, 100):`

`info`. On 3.12 and later, `batched` replaces a hand-rolled chunking loop.

## `for a, b in itertools.pairwise(points):`

`info`. On 3.10 and later, `pairwise` replaces a hand-rolled pairs loop.

Enforced by: `ruff` `RUF007`, on by default, for `zip(xs, xs[1:])`.

## `class Color(StrEnum):`

`info`. On 3.11 and later, an enum whose values must serialize as plain strings, in JSON, query parameters, or logs, is a `StrEnum`; other closed sets are `Enum`.

## `@functools.cache`

`info`. `cache` is unbounded; `lru_cache(maxsize=N)` is bounded. On a method, the cache holds `self`, so instances stay alive until they age out of it.

Enforced by: `ruff` `UP033`, on by default, for `lru_cache(maxsize=None)`.

## `Path("dir") / "file.txt"`

`info`. Kit choice. `pathlib.Path` for paths, not `os.path`, though pathlib isn't a drop-in replacement for it.

Enforced by: `ruff` `PTH` rules such as `PTH118`, off by default.

## `@contextlib.contextmanager`

`info`. Kit choice. A generator with `@contextmanager` for one-off setup and teardown; a class with `__enter__` and `__exit__` for reusable infrastructure.

## `Model.model_validate(data)` at a trust boundary

`info`. Kit choice. Data crossing a trust boundary, an HTTP body, file, queue message, or config file, is validated by a Pydantic v2 model before it propagates. Untrusted input and trusted internal values get two models with a parse step between them.

## `age: Annotated[int, Field(ge=0, le=150)]`

`info`. Field constraints go in `Annotated` metadata.

## `pet: Annotated[Cat | Dog, Field(discriminator="kind")]`

`info`. A union of models is discriminated, with each member declaring `kind: Literal["cat"]` and so on; it's faster and more predictable than an untagged union.

## `src/package/` layout

`info`. Kit choice. A library or anything packaged uses the `src/` layout, which helps prevent accidental use of the in-development copy; flat layout is fine for scripts and small applications.

## `[build-system]` and `[project]` in `pyproject.toml`

`info`. A new project declares its build backend and metadata in `pyproject.toml`, keeping `setup.py` only for programmatic configuration.

## `[tool.ruff]`, `[tool.mypy]`, and `[tool.pytest.ini_options]`

`info`. Kit choice. Tool config goes in these tables, not separate files; a `pytest.ini` or `pyrightconfig.json` beside it takes precedence.

## `uv lock` with `uv.lock` committed

`info`. Kit choice. uv, which replaces pip, pip-tools, pipx, poetry, pyenv, twine, and virtualenv, or Poetry. uv's docs say to commit `uv.lock`; Poetry's, to commit `poetry.lock` for an application. `requirements.txt` is a deployment artifact, never the development workflow.

## `from package.util import helper`

`info`. Absolute imports are recommended; explicit relative ones are acceptable.

## `from . import sibling`

`info`. Kit choice. Relative imports only for tight intra-package coupling.

Enforced by: `ruff` `TID252`, off by default.

## `__init__.py` and `__all__`

`info`. Kit choice. `__init__.py` stays empty unless it re-exports on purpose, which is an API promise to document, and `__all__` appears only when publishing a public API.

## A circular import

`info`. Restructure so the recursive import isn't needed, such as by moving the shared names to a third module; moving the import into a function is sometimes necessary. `pydeps --show-cycles` finds them, and no ruff rule does.

## `py.typed` in the package root

`info`. A package that ships annotations has an empty `py.typed` marker (PEP 561), included in the wheel, and it covers every subpackage. A stub-only `<package>-stubs` distribution needs no marker unless it's partial, when `py.typed` holds `partial\n`. A library without `py.typed` gets checked through a stub package.

## A directory with no `__init__.py`

`info`. It's an implicit namespace package (PEP 420). Every distribution sharing the namespace must omit `__init__.py`, or the namespace fails.

## A namespace package under a shared parent name

`info`. Kit choice. Only when several distributions share one parent name, such as plugins under `mycompany.plugins`; otherwise a regular package.

## `logger = logging.getLogger(__name__)`

`info`. Create one module-level logger and log through it, so the logger hierarchy follows the package layout.

## `logging.config.dictConfig(config)` at the entry point

`info`. The docs call `dictConfig` the recommended configuration method for new applications. Configure once, where the application starts.

## `logging.raiseExceptions = False` in production

`info`. The HOWTO advises it: with the default true, an error inside a handler prints a traceback to stderr.

## `structlog.configure(processors=[...])`

`info`. Put `contextvars.merge_contextvars` first, then `processors.add_log_level`, `processors.StackInfoRenderer()`, `dev.set_exc_info`, and `processors.TimeStamper(...)`, with the renderer last when structlog prints itself: `dev.ConsoleRenderer()` in development, `processors.JSONRenderer()` in production. With `ProcessorFormatter`, the renderer goes in the formatter instead; see "`ProcessorFormatter` with `render_to_log_kwargs()` in the chain" in anti-patterns.md. Wrap with `make_filtering_bound_logger(level)` and set `cache_logger_on_first_use=True`, unless loggers go through `multiprocessing`; see "`cache_logger_on_first_use=True` with loggers passed through `multiprocessing`" in anti-patterns.md.

## `structlog.processors.TimeStamper(fmt="iso", utc=True)`

`info`. Kit choice. ISO 8601 timestamps in UTC, over the docs' default of `"%Y-%m-%d %H:%M:%S"` in local time.

## `structlog.configure(...)` before the first logging call

`info`. Configure structlog before any logging is done. In a Flask app, configure it before instantiating `flask.Flask`.

## `structlog.contextvars.bind_contextvars(request_id=rid)`

`info`. Bind request context with `bind_contextvars` instead of a bound logger's `bind()`, which returns a new immutable logger. Call `clear_contextvars()` at the beginning of the request handler so one request's context doesn't reach the next.

## `await logger.ainfo(...)`

`info`. The `a`-prefixed methods exist on structlog's default bound logger and on `structlog.stdlib.BoundLogger`, and mix freely with the sync ones. The async support has a performance cost, so use it where a blocking logger would stall the event loop.

## `structlog.stdlib.recreate_defaults()`

`info`. It rebuilds structlog's defaults on top of the standard library's `logging`. For records from third-party libraries, format them with `ProcessorFormatter` and a `foreign_pre_chain` that matches the processors passed to `structlog.configure()`.

## `start_http_server(8000)`, `make_asgi_app()`, `make_wsgi_app()`

`info`. prometheus-client's `start_http_server` serves metrics from a daemon thread, for a long-running process with no HTTP server. An ASGI or WSGI app mounts `make_asgi_app()` or `make_wsgi_app()`.

## `Counter("myapp_jobs", ...)`

`info`. prometheus-client strips a `_total` from the name you pass and adds it on exposition, so the exposed series is `myapp_jobs_total` either way.
