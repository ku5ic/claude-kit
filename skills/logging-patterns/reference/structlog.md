# structlog configuration

- Keep the processors in this order. On a structlog upgrade, check their names and the config shape against the docs.

```python
import logging
import structlog

structlog.configure(
    processors=[
        structlog.contextvars.merge_contextvars,
        structlog.processors.add_log_level,
        structlog.processors.StackInfoRenderer(),
        structlog.dev.set_exc_info,
        structlog.processors.TimeStamper(fmt="iso", utc=True),
        structlog.dev.ConsoleRenderer(),  # JSONRenderer() in production
    ],
    wrapper_class=structlog.make_filtering_bound_logger(logging.DEBUG),
    logger_factory=structlog.PrintLoggerFactory(),
    cache_logger_on_first_use=True,
)
```

- Request-scoped context that must survive awaits and task boundaries: bind it with `structlog.contextvars.bind_contextvars(...)`, which `merge_contextvars` folds into every record. `logger.bind(...)` returns a new logger and doesn't cross task boundaries.
- Async code: use the `a`-prefixed calls (`ainfo`, `aerror`).
- When third-party libraries log too, route structlog through stdlib logging with `structlog.stdlib.recreate_defaults()`.
