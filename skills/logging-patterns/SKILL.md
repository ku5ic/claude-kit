---
name: logging-patterns
description: Python logging patterns for stdlib config, structlog, levels, handlers, and JSON logs. Load before any edit to Python logging or structlog code, however small, and for logging questions.
---

# Logging Patterns

Review checklist plus the configuration shapes that are easy to get wrong. Level semantics and handler constructors are in the stdlib docs.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                             | Read                                                     |
| ------------------------------------------------------------------ | -------------------------------------------------------- |
| Calling `basicConfig`, setting a level, or turning off propagation | [reference/stdlib.md](reference/stdlib.md)               |
| Configuring structlog, or binding request context                  | [reference/structlog.md](reference/structlog.md)         |
| Writing, changing, or reviewing logging code                       | [reference/anti-patterns.md](reference/anti-patterns.md) |
