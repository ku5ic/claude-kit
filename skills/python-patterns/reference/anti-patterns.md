# Anti-patterns

Severity levels: the report-format skill.

Contents: exceptions, comparisons, imports, async, threads, typing, and data at trust boundaries.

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
