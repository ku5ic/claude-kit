# python-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Python versions and support: https://devguide.python.org/versions/
- Python downloads: https://www.python.org/downloads/
- What's New: https://docs.python.org/3/whatsnew/
- PEP index: https://peps.python.org/
- Typing best practices: https://typing.python.org/en/latest/reference/best_practices.html
- mypy: https://mypy.readthedocs.io/en/stable/
- pyright configuration: https://raw.githubusercontent.com/microsoft/pyright/main/docs/configuration.md
- Ruff: https://docs.astral.sh/ruff/
- uv: https://docs.astral.sh/uv/
- Poetry: https://python-poetry.org/docs/
- PyPA packaging guides: https://packaging.python.org/en/latest/
- Pydantic v2: https://pydantic.dev/docs/validation/latest/

### Version notes

Checked: 2026-12-20 against https://devguide.python.org/versions/, https://www.python.org/downloads/ and https://docs.python.org/3.15/whatsnew/3.15.html

- 3.15 (2026-10-09, latest 3.15.3 on 2026-12-08): UTF-8 default encoding (PEP 686), `strptime` `%d` without a year raises, `sqlite3.connect()` keyword-only, `__cached__` removed. Typing additions (PEP 747, 728, 800), `lazy import` (PEP 810), `sentinel`, and `frozendict` are additions with no entry. 3.11 to 3.13 are security-only; 3.11 ends 2027-10.
- 3.14 (2025-10-07, latest 3.14.11 on 2026-12-08): deferred annotations (PEP 649), the future import deprecated (PEP 749), free-threaded build supported (PEP 779), `forkserver` default on Unix other than macOS, `get_event_loop()` raises.
- 3.13 (2024-10-07, latest 3.13.18): free-threaded build experimental (PEP 703), PEP 594 modules removed.

### Claims

- Default 3.11, 3.15 current: https://devguide.python.org/versions/, https://www.python.org/downloads/

## reference/upgrades.md

### Claims

- 3.15.3 and 3.14.11 security releases: https://docs.python.org/3.15/whatsnew/changelog.html, https://docs.python.org/3.14/whatsnew/changelog.html
- 3.15 rows: https://docs.python.org/3.15/whatsnew/3.15.html
- 3.14 rows: https://docs.python.org/3.14/whatsnew/3.14.html
- 3.13 rows: https://docs.python.org/3.13/whatsnew/3.13.html
- 3.12 row: https://docs.python.org/3.12/whatsnew/3.12.html
- ruff 0.17 and 0.16 rows: https://raw.githubusercontent.com/astral-sh/ruff/main/CHANGELOG.md, https://raw.githubusercontent.com/astral-sh/ruff/main/changelogs/0.16.x.md
- mypy 2.5 and 2.0 rows: https://mypy.readthedocs.io/en/stable/changelog.html
- uv 0.14 rows: https://raw.githubusercontent.com/astral-sh/uv/main/CHANGELOG.md; uv 0.13.17: https://raw.githubusercontent.com/astral-sh/uv/main/changelogs/0.13.x.md
- uv 0.8.18 row: https://raw.githubusercontent.com/astral-sh/uv/main/changelogs/0.8.x.md
- Poetry 2.0 row: https://python-poetry.org/docs/pyproject/
- 3.14 logging rows: https://docs.python.org/3/whatsnew/3.14.html, New deprecations; https://docs.python.org/3/library/logging.handlers.html
- structlog rows: https://raw.githubusercontent.com/hynek/structlog/main/CHANGELOG.md, the sections for 26.1.0, 25.5.0, 25.4.0, and 25.3.0
- prometheus-client rows: https://github.com/prometheus/client_python/releases/tag/v0.27.0, https://github.com/prometheus/client_python/releases/tag/v0.22.0, https://github.com/prometheus/client_python/releases/tag/v0.21.0

## reference/anti-patterns.md

### Claims

- Bare `except`, `== None`, `if value:`, wildcard imports: https://peps.python.org/pep-0008/
- `except Exception: pass`, `except Exception`: kit choice for the boundary rule, 909e23e9; rules: https://docs.astral.sh/ruff/default-rules/
- `raise ... from`: https://docs.python.org/3/tutorial/errors.html
- `logger.exception`: https://docs.python.org/3/library/logging.html
- Mutable default: https://docs.python.org/3/tutorial/controlflow.html
- Blocking calls in `async def`: https://docs.python.org/3/library/asyncio-dev.html, https://docs.python.org/3/library/asyncio-task.html
- `asyncio.run()` in a running loop: https://docs.python.org/3/library/asyncio-runner.html
- Unreferenced tasks, swallowed `CancelledError`: https://docs.python.org/3/library/asyncio-task.html
- Shared mutable state under threads: https://docs.python.org/3/howto/free-threading-python.html
- `typing` aliases: https://docs.python.org/3/library/typing.html
- `# type: ignore` codes: https://mypy.readthedocs.io/en/stable/error_codes.html, https://mypy.readthedocs.io/en/stable/error_code_list2.html
- `Any` in a public signature: kit choice, 909e23e9; https://typing.python.org/en/latest/reference/best_practices.html
- `cast`: kit choice, 909e23e9; https://docs.python.org/3/library/typing.html
- `TypedDict` at runtime: https://docs.python.org/3/library/typing.html
- Pydantic v1 methods: https://pydantic.dev/docs/validation/latest/get-started/migration/
- Rule names and defaults: https://docs.astral.sh/ruff/rules/, https://docs.astral.sh/ruff/default-rules/
- `disable_existing_loggers`, library handlers, root logger in a library, deferred formatting, `exception` only in a handler: https://docs.python.org/3/howto/logging.html
- Propagation duplicates, `basicConfig` no-op and main thread, `extra` keys, setting `level` directly, logging in `emit`: https://docs.python.org/3/library/logging.html
- Loggers never freed, one file from several handlers or processes, blocking handlers in async code: https://docs.python.org/3/howto/logging-cookbook.html
- `print`: https://docs.astral.sh/ruff/rules/print/
- structlog caching and pickling: https://www.structlog.org/en/stable/performance.html; `ProcessorFormatter` chain: https://www.structlog.org/en/stable/standard-library.html; hybrid sync and async context: https://www.structlog.org/en/stable/contextvars.html
- prometheus-client Summary: https://prometheus.github.io/client_python/instrumenting/summary/; FastAPI mount: https://prometheus.github.io/client_python/exporting/http/fastapi-gunicorn/; multiprocess mode: https://prometheus.github.io/client_python/multiprocess/

## reference/practices.md

### Claims

- PEP 695 syntax: https://peps.python.org/pep-0695/
- `Self`: https://peps.python.org/pep-0673/
- Abstract argument types: https://typing.python.org/en/latest/reference/best_practices.html
- `Annotated`: https://docs.python.org/3/library/typing.html
- Strict baseline: kit choice, 909e23e9; https://mypy.readthedocs.io/en/stable/existing_code.html
- mypy overrides and precedence: https://mypy.readthedocs.io/en/stable/config_file.html, https://mypy.readthedocs.io/en/stable/existing_code.html
- `TaskGroup` and `gather`: https://docs.python.org/3/library/asyncio-task.html
- anyio: kit choice, 909e23e9; https://anyio.readthedocs.io/en/stable/cancellation.html
- `AppError`: kit choice, 909e23e9; deriving from `Exception`: https://peps.python.org/pep-0008/
- `with` and `try`/`finally`: https://docs.python.org/3/tutorial/errors.html
- Frozen dataclasses: kit choice, 909e23e9; https://docs.python.org/3/library/dataclasses.html
- `batched`, `pairwise`: https://docs.python.org/3/library/itertools.html
- `StrEnum`: https://docs.python.org/3/library/enum.html
- `cache` and methods: https://docs.python.org/3/library/functools.html, https://docs.python.org/3/faq/programming.html
- `pathlib`: kit choice, 909e23e9; https://docs.python.org/3/library/pathlib.html
- `contextmanager`: kit choice, 909e23e9; https://docs.python.org/3/library/contextlib.html
- Trust boundaries: kit choice, 909e23e9; `Field`, discriminated unions: https://pydantic.dev/docs/validation/latest/concepts/fields/, https://pydantic.dev/docs/validation/latest/concepts/unions/
- `src` layout: kit choice, 909e23e9; https://packaging.python.org/en/latest/discussions/src-layout-vs-flat-layout/
- `pyproject.toml`: https://packaging.python.org/en/latest/guides/writing-pyproject-toml/; tool config: kit choice, 909e23e9; precedence: https://docs.pytest.org/en/stable/reference/customize.html, https://raw.githubusercontent.com/microsoft/pyright/main/docs/configuration.md
- uv, Poetry, lockfiles: kit choice, 909e23e9; `requirements.txt`: kit choice, 909e23e9; https://docs.astral.sh/uv/, https://docs.astral.sh/uv/concepts/projects/layout/, https://python-poetry.org/docs/basic-usage/
- Imports: https://peps.python.org/pep-0008/; relative imports: kit choice, 909e23e9
- `__init__.py` and `__all__`: kit choice, 909e23e9
- Circular imports: https://docs.python.org/3/faq/programming.html, https://github.com/thebjorn/pydeps
- `py.typed`: https://peps.python.org/pep-0561/, https://typing.python.org/en/latest/spec/distributing.html
- Namespace packages: https://peps.python.org/pep-0420/, https://packaging.python.org/en/latest/guides/packaging-namespace-packages/; when to use one: kit choice, 909e23e9
- `getLogger(__name__)`, `dictConfig`, `raiseExceptions`: https://docs.python.org/3/howto/logging.html
- structlog processor order, immutable bound loggers, async methods, `recreate_defaults`: https://www.structlog.org/en/stable/getting-started.html, https://www.structlog.org/en/stable/api.html
- `cache_logger_on_first_use`, async cost: https://www.structlog.org/en/stable/performance.html
- ISO UTC timestamps: kit choice, 909e23e9
- Configure structlog before logging: https://www.structlog.org/en/stable/frameworks.html
- `bind_contextvars`, `clear_contextvars`, `merge_contextvars` first: https://www.structlog.org/en/stable/contextvars.html
- `foreign_pre_chain`, the renderer in `ProcessorFormatter`: https://www.structlog.org/en/stable/standard-library.html
- prometheus-client exporters: https://prometheus.github.io/client_python/exporting/http/; `_total`: https://prometheus.github.io/client_python/instrumenting/counter/

## reference/tooling.md

### Claims

- ruff 0.17.8 and its defaults: https://github.com/astral-sh/ruff/releases/tag/0.17.8, https://docs.astral.sh/ruff/default-rules/; format: https://docs.astral.sh/ruff/formatter/
- mypy 2.5.0 and `--strict`: https://pypi.org/project/mypy/, https://mypy.readthedocs.io/en/stable/command_line.html
- pyright 1.1.414: https://github.com/microsoft/pyright/releases, https://raw.githubusercontent.com/microsoft/pyright/main/docs/configuration.md
- pydeps 3.0.9: https://pypi.org/project/pydeps/
