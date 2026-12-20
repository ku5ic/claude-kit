# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 3.15.3, 3.14.11 | Security releases of 2026-12-08: `socket.getaddrinfo()` rejects a null byte in the host or port, and `http.cookies` raises `CookieError` on a value with `;` | One of these or later on its line |
| uv 0.14 | Removed: the global `--isolated`, `uv init --virtual`, `uv venv --system`, `--python-fetch`, and the `native-tls` options. `UV_LOCKED` and `UV_FROZEN` now need a script's lockfile too, and an invalid `exclude-newer` is an error | `--no-config` for `--isolated`, `uv init --no-package` for `--virtual`, and `--tls-ca-store` for `native-tls`; commit a script's lockfile where `UV_LOCKED` or `UV_FROZEN` is set |
| uv 0.14 | System certificates are used by default on macOS and Windows | `--tls-ca-store bundled` for the old store |
| uv 0.14 | `UV_SYSTEM_PYTHON` is deprecated, and so is an `exclude-newer` date with no UTC offset | `UV_PIP_SYSTEM_PYTHON`; a date with an offset |
| uv 0.13.17 | Security fix: an installed wheel could change cached files through a hardlink or symlink | 0.13.17 or later |
| prometheus-client 0.27.0 | Python 3.9 is dropped, and creating a metric rejects duplicate label names, repeated or NaN histogram bounds, and repeated `Enum` states | Python 3.10 or later; strictly increasing buckets, and unique label names and `Enum` states |
| mypy 2.5 | `--no-fixed-format-cache` is deprecated, and inference combines types with `Any` differently | Expect new errors on upgrade, and drop the flag |
| 3.15 | `open()` and other text I/O with no `encoding` use UTF-8 whatever the locale (PEP 686) | `encoding="utf-8"` always, or `encoding="locale"` where the locale is meant |
| 3.15 | `datetime.strptime()` raises `ValueError` on a `%d` format with no year directive, deprecated since 3.13 | Add `%Y` to the format |
| 3.15 | Every `sqlite3.connect()` parameter after `database` is keyword-only | `sqlite3.connect(path, timeout=5.0)` |
| 3.15 | A module's `__cached__` is removed | `module.__spec__.cached` |
| ruff 0.17 | With no `target-version` or `requires-python`, ruff assumes Python 3.11, not 3.10 | Set `requires-python` |
| ruff 0.16 | The default rule set grows from 59 rules to 413 | Expect new findings on upgrade; see `tooling.md` |
| mypy 2.0 | `--local-partial-types` and `--strict-bytes` are on by default, so `bytearray` and `memoryview` no longer pass as `bytes` | `bytes \| bytearray \| memoryview` where all three are accepted |
| 3.14 | Annotations are evaluated lazily (PEP 649), and `from __future__ import annotations` is deprecated, to be removed after 3.13's end of life in 2029 | Drop the import once 3.14 is the floor |
| 3.14 | `asyncio.get_event_loop()` raises `RuntimeError` when there is no current loop, instead of creating one | `asyncio.run(main())` |
| 3.14 | `asyncio.iscoroutinefunction()` is deprecated | `inspect.iscoroutinefunction()` |
| 3.14 | On Unix other than macOS, multiprocessing and `ProcessPoolExecutor` start workers with `forkserver`, not `fork` | Code that needs `fork` passes `mp_context=multiprocessing.get_context("fork")`; the rest follows the forkserver restrictions |
| 3.14 | `return`, `break`, or `continue` leaving a `finally` block emits `SyntaxWarning` (PEP 765) | Move it out of `finally` |
| 3.14 | `codecs.open()` is deprecated | `open()` |
| 3.14 | The free-threaded build is officially supported (PEP 779), at roughly 5-10% single-threaded cost, and still not the default build | Lock shared mutable state; see `anti-patterns.md` |
| 3.14 | A custom logging handler taking a `strm` argument is deprecated, and removal is scheduled for 3.16 | Name the argument `stream` |
| 3.14 | `logging.handlers.QueueListener.start()` raises `RuntimeError` when the listener is already running | Start it once, or use it as a context manager |
| structlog 26.1.0 | Support for better-exceptions is deprecated, to be removed within a year of this release on 2026-06-06; Python 3.8 and 3.9 are dropped | The Rich integration for pretty tracebacks |
| structlog 25.5.0 | `ConsoleRenderer(pad_event=...)` is deprecated, renamed `pad_event_to` | `pad_event_to` |
| structlog 25.4.0 | Python 3.14, and 3.13.4, make `logging.Logger.isEnabledFor()` return False while a record is in flight, which mainly affects `filter_by_level()` | structlog 25.4.0 or later on Python 3.13.4+ |
| structlog 25.3.0 | `TimeStamper` with a custom format string and `utc=True` uses UTC again | structlog 25.3.0 or later for UTC custom times |
| uv 0.8.18 | `tool.uv.dev-dependencies` is deprecated | `[dependency-groups]` with a `dev` group |
| Poetry 2.0 | Poetry reads PEP 621 `[project]`, and the docs point `tool.poetry.dependencies` to `project.dependencies` | `[project]` `dependencies` |
| 3.13 | The free-threaded build is experimental (`python3.13t`, PEP 703), and C-extension packages need pip 24.1 or newer | The default build in production |
| 3.13 | The PEP 594 modules are removed: `cgi`, `cgitb`, `crypt`, `telnetlib`, `nntplib`, `pipes`, `imghdr`, `uu`, and others | The replacements the 3.13 notes name, such as `telnetlib3` from PyPI |
| prometheus-client 0.22.0 | Python 3.8 support is removed | Python 3.9 or later, until 0.27 |
| prometheus-client 0.21.0 | The exporters reject HTTP methods other than GET and OPTIONS | Probe and scrape `/metrics` with GET |
| prometheus-client 0.21.0 | `None` as a label value raises an error | Pass a string for every label value |
| 3.12 | `datetime.utcnow()` and `utcfromtimestamp()` are deprecated, in favor of timezone-aware objects | `datetime.now(tz=UTC)`, `datetime.fromtimestamp(ts, tz=UTC)` |
