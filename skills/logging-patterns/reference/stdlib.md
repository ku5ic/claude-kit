# stdlib gotchas

- `basicConfig`: call it once, at the entry point. It's a no-op once the root logger has handlers; pass `force=True` to replace them, as in tests.
- Set `propagate = False` only on a logger you deliberately attached a handler to.
- A noisy dependency: raise its own logger's level by name, `logging.getLogger("httpx").setLevel(logging.WARNING)`, never the global level.
