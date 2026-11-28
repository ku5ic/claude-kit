# Anti-patterns

Severity rubric: `skills/report-format`.

- An f-string in a log call, `logger.warning(f"msg: {a}")`: `failure`. Use `logger.warning("msg: %s", a)` in stdlib, `logger.warning("msg", key=a)` in structlog.
- A long-running loop that catches all exceptions, logs them with `logger.exception`, and doesn't re-raise: `failure`. Re-raise, or catch a specific exception type.
- Library code that calls `basicConfig`, `addHandler`, or `setLevel` at module level: `warning`. Configure logging only at the application entry point; a library adds a `NullHandler` to its top-level logger and nothing else.
- `print()` for diagnostic output in server code: `warning`. Use a logger at the right level.
- A library module that logs through the root logger, `logging.info(...)`: `warning`. Use `logging.getLogger(__name__)`.
- An error log with no identifiers, such as `"payment failed"`: `info`. Add them: `logger.error("payment.failed", order_id=order.id, amount=amount)`.
