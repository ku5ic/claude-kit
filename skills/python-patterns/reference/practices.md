# Practices

From the Python docs, PEPs, and the tools' docs; the kit's own choices are marked.

## `strict = true` under `[tool.mypy]`

`info`. Kit choice. First-party code runs under mypy `--strict` or pyright `strict`, and new code under a non-strict package is a finding. mypy's docs call passing `--strict` the goal.

## `anyio` in a library that runs under asyncio and trio

`info`. Kit choice. anyio only where code must run on both backends, or needs its timeout discipline; application code that owns its loop uses `asyncio.TaskGroup`.

## `class NotFoundError(AppError):`

`info`. Kit choice. A base `AppError` with named subclasses, so callers catch a category and never match a message string. Derive from `Exception`, never `BaseException`.

## `@dataclass(frozen=True, slots=True)`

`info`. Kit choice. Value objects are frozen, with `slots` on 3.10 and later; a mutable dataclass only when mutation is the point.

## `Path("dir") / "file.txt"`

`info`. Kit choice. `pathlib.Path` for paths, not `os.path`, though pathlib isn't a drop-in replacement for it.

Enforced by: `ruff` `PTH` rules such as `PTH118`, off by default.

## `@contextlib.contextmanager`

`info`. Kit choice. A generator with `@contextmanager` for one-off setup and teardown; a class with `__enter__` and `__exit__` for reusable infrastructure.

## `Model.model_validate(data)` at a trust boundary

`info`. Kit choice. Data crossing a trust boundary, an HTTP body, file, queue message, or config file, is validated by a Pydantic v2 model before it propagates. Untrusted input and trusted internal values get two models with a parse step between them.

## `src/package/` layout

`info`. Kit choice. A library or anything packaged uses the `src/` layout, which helps prevent accidental use of the in-development copy; flat layout is fine for scripts and small applications.

## `[tool.ruff]`, `[tool.mypy]`, and `[tool.pytest.ini_options]`

`info`. Kit choice. Tool config goes in these tables, not separate files; a `pytest.ini` or `pyrightconfig.json` beside it takes precedence.

## `uv lock` with `uv.lock` committed

`info`. Kit choice. uv, which replaces pip, pip-tools, pipx, poetry, pyenv, twine, and virtualenv, or Poetry. uv's docs say to commit `uv.lock`; Poetry's, to commit `poetry.lock` for an application. `requirements.txt` is a deployment artifact, never the development workflow.

## `from . import sibling`

`info`. Kit choice. Relative imports only for tight intra-package coupling.

Enforced by: `ruff` `TID252`, off by default.

## `__init__.py` and `__all__`

`info`. Kit choice. `__init__.py` stays empty unless it re-exports on purpose, which is an API promise to document, and `__all__` appears only when publishing a public API.

## A namespace package under a shared parent name

`info`. Kit choice. Only when several distributions share one parent name, such as plugins under `mycompany.plugins`; otherwise a regular package.

## `structlog.processors.TimeStamper(fmt="iso", utc=True)`

`info`. Kit choice. ISO 8601 timestamps in UTC, over the docs' default of `"%Y-%m-%d %H:%M:%S"` in local time.
