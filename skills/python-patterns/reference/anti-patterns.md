# Anti-patterns

Severity levels: the report-format skill.

Contents: exceptions, comparisons, imports, async, threads, typing, data at trust boundaries, logging and structlog, and prometheus-client.

## `except:`

`warning`. A bare `except:` also catches `SystemExit` and `KeyboardInterrupt`. Name the exceptions you handle.

Enforced by: `ruff` `E722`, on by default.

## `except Exception: pass`

`warning`. The failure vanishes with no trace. Handle it, log it, or let it propagate.

Enforced by: `ruff` `S110`, on by default.

## `except Exception:` deep inside the code

`warning`. Kit choice. Catch the specific types a call raises; `except Exception` belongs only at the top of a request or job boundary.

Enforced by: `ruff` `BLE001`, on by default, unless the handler re-raises or logs with `exc_info`.

## `raise NewError(...)` inside `except` with no `from`

`warning`. Write `raise NewError(...) from original`, so the cause is chained explicitly, or `from None` to hide it.

Enforced by: `ruff` `B904`, off by default.

## `logger.error(str(e))` inside `except`

`warning`. It drops the traceback. `logger.exception("message")` logs at ERROR with the exception info.

Enforced by: `ruff` `TRY400`, off by default.

## `def add(item, items=[]):`

`warning`. A default is evaluated once, so the list is shared across calls. Default to `None` and build the list inside.

Enforced by: `ruff` `B006`, on by default.

## `if value == None:`

`warning`. Compare to `None` with `is` or `is not`, never `==`.

Enforced by: `ruff` `E711`, off by default.

## `if value:` where `0` or `""` is valid

`warning`. Empty containers, `0`, and `""` are all false. Write `if value is not None` when that's what you mean.

## `from module import *`

`warning`. Wildcard imports make it unclear which names are present. Import the names, or the module, outside the REPL.

Enforced by: `ruff` `F403`, off by default.

## `time.sleep()`, `requests.get()`, or `open()` in `async def`

`warning`. A blocking call stops the event loop. Use `await asyncio.to_thread(func, ...)` or the library's async API.

Enforced by: `ruff` `ASYNC251`, `ASYNC210`, `ASYNC230`, on by default.

## `asyncio.run(...)` inside a running loop

`failure`. `asyncio.run()` can't be called while another loop runs in the same thread. Inside a coroutine, `await` the call.

## `asyncio.create_task(job())` with no reference kept

`warning`. The loop keeps only weak references, so an unreferenced task can disappear mid-run and its exception is never retrieved. Keep the task, or start it in a `TaskGroup`.

Enforced by: `ruff` `RUF006`, off by default.

## `except asyncio.CancelledError:` that doesn't re-raise

`warning`. A `TaskGroup` or `asyncio.timeout()` misbehaves when a coroutine swallows cancellation. Clean up in `try`/`finally`, and re-raise a caught `CancelledError`.

## `_cache: dict = {}` mutated by worker threads

`warning`. Module-level mutable state, lazy-init sentinels, and mutable class attributes need a `threading.Lock`, or `threading.local` for per-thread state, rather than the internal locks of built-in types. The free-threaded build aims for the GIL build's Python-level thread safety, no more.

Enforced by: `ruff` `RUF012`, on by default, for mutable class attributes only.

## `List[int]` and `Dict[str, int]` from `typing`

`warning`. The `typing` aliases are deprecated; use `list[int]` and `dict[str, int]`.

Enforced by: `ruff` `UP006`, on by default.

## `# type: ignore` with no error code

`warning`. Write `# type: ignore[arg-type]`, so a different error on the line still shows.

Enforced by: `ruff` `PGH003`, off by default; mypy `ignore-without-code`, off by default and outside `--strict`.

## `def load(data: Any) -> Any:` in a public API

`failure`. Kit choice. No `Any` in a public signature; for an argument of unknown type, the typing docs prefer `object`. Internal `Any` only where interop needs it, with a one-line comment.

Enforced by: `ruff` `ANN401`, off by default.

## `cast(User, value)` with no stated invariant

`warning`. Kit choice. `cast` checks nothing at runtime, so document the invariant that makes it true next to the call.

## `TypedDict` for untrusted JSON

`warning`. A `TypedDict` isn't checked at runtime. Validate data from an HTTP body, file, queue, or config with a Pydantic v2 model.

## `Model.parse_obj(data)` and `instance.dict()` in Pydantic v2

`warning`. The v1 methods are deprecated and emit `DeprecationWarning`. Use `model_validate()`, `model_validate_json()` in place of `parse_raw()`, `model_dump()`, and `model_dump_json()`.

## `logging.config.dictConfig(config)` with no `"disable_existing_loggers": False`

`failure`. The key defaults to true, so every non-root logger created before the call is disabled and its records vanish. `fileConfig` has the same default.

## A handler on a logger and on one of its ancestors

`warning`. Propagation passes the record up, so it may be emitted more than once. Attach handlers high in the hierarchy and leave `propagate` true.

## `logging.basicConfig(...)` after the first logging call

`warning`. It does nothing once the root logger has handlers, unless `force=True`, and a module-level call such as `logging.info` adds them. Call it once, at the entry point, from the main thread before other threads start.

## `logging.basicConfig()` or `addHandler` in library code

`warning`. The docs strongly advise adding no handler other than `NullHandler` to a library's loggers, since handlers are the application's to configure.

```python
logging.basicConfig(level=logging.INFO)                  # in mylib/__init__.py
logging.getLogger(__name__).addHandler(logging.NullHandler())
```

## `logging.info(...)` in a library

`warning`. Logging to the root logger makes it hard or impossible for the application to set the library's level or handlers. Use `logging.getLogger(__name__)`.

Enforced by: `ruff` `LOG015`, on by default.

## `logger.warning(f"msg: {a}")`

`warning`. Building the message with an f-string, `%`, `.format()`, or `+` formats it even when the level is off; the stdlib defers formatting of arguments until it cannot be avoided. Pass the arguments: `logger.warning("msg: %s", a)`.

Enforced by: `ruff` `G004`, `G001`, `G002`, and `G003`, off by default.

## `print()` for diagnostics in server code

`warning`. Ruff's rationale: `print` output can leak sensitive information and isn't configurable the way logging is. Use a logger.

Enforced by: `ruff` `T201`, off by default.

## `extra={"name": ...}`

`failure`. Keys in `extra` must not clash with the keys the logging system uses, such as `name`, `msg`, or `levelname`.

Enforced by: `ruff` `G101`, on by default.

## `logger.exception(...)` outside an `except` block

`warning`. The docs say to call it only from an exception handler; elsewhere the record carries no traceback.

Enforced by: `ruff` `LOG004`, off by default; `LOG014` reports `exc_info=` outside a handler, on by default.

## `logger.level = logging.DEBUG`

`warning`. The docs say never to set the attribute directly. Call `setLevel()`.

## `logging.getLogger(f"conn.{conn_id}")`

`warning`. Loggers are never freed, so a logger per connection or request grows memory without bound. Pass the context with a `LoggerAdapter`, a filter, or contextvars.

## Two `FileHandler`s, or two processes, writing one file

`warning`. The output can interleave, and deleting the file during rotation silently fails. Logging to one file from several processes is not supported; send records through a `QueueHandler` or `SocketHandler` to one process.

## A logging call inside `Handler.emit`

`warning`. Calling logging APIs from `emit` can deadlock with a concurrent configuration call.

## A `FileHandler` or `SocketHandler` in `async def` code

`warning`. Its I/O blocks the event loop. Attach a `QueueHandler` and run the real handlers in a `QueueListener` thread.

## `cache_logger_on_first_use=True` with loggers passed through `multiprocessing`

`warning`. A cached structlog bound logger is not pickleable. Leave caching off for loggers that cross processes.

## `ProcessorFormatter` with `render_to_log_kwargs()` in the chain

`failure`. With structlog's `ProcessorFormatter`, the chain must not use `render_to_log_kwargs()` or `render_to_log_args_and_kwargs()`, and must end with `ProcessorFormatter.wrap_for_formatter`.

## `bind_contextvars` in a sync view of a Starlette or FastAPI app

`warning`. Context variables set in a synchronous context don't appear in logs from an async context, and the reverse. Bind in the same kind of code that logs.

## `prometheus_client.Summary(...)` for p50, p95, or p99

`warning`. The Python client does not compute quantiles locally, so a Summary exposes only `_count` and `_sum`. Use a `Histogram`.

## `app.mount("/metrics", make_asgi_app())` in FastAPI

`info`. A mount is a path prefix, so `/metrics` answers 307 to `/metrics/`. Point the scrape at `/metrics/`, or use `add_route` on a prometheus-client release newer than 0.26.0.

## `PROMETHEUS_MULTIPROC_DIR` left from the last run

`failure`. The directory must be wiped between process or Gunicorn runs, before startup, or stale files are exported. Call `mark_process_dead` from Gunicorn's `child_exit` hook. Custom collectors, `set_function` on a Gauge, and Info and Enum metrics don't work in multiprocess mode.
