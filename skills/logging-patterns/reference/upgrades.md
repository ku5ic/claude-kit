# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| semconv 1.40 | `error.message` is deprecated in favor of domain-specific attributes | A domain attribute, such as `feature_flag.error.message` |
| spec 1.42 | `exception.escaped` is deprecated | Drop it; record only the exception attributes |
| semconv 1.31 | `code.namespace` is deprecated | The fully qualified name in `code.function.name` |
| spec 1.41 | The Events API and SDK are removed in favor of the Logs API | Emit events through the Logs API with an event name |
| semconv 1.30 | `code.function`, `code.lineno`, `code.column`, and `code.filepath` are renamed; the `event.name` attribute is deprecated for the record's event name | `code.function.name`, `code.line.number`, `code.column.number`, `code.file.path`; the top-level event name |
| semconv 1.24 | `event.domain` is removed, and `event.name` includes the namespace | A namespaced `event.name` |
