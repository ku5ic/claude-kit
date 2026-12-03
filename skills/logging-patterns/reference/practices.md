# Practices

From the OWASP Logging and Logging Vocabulary cheat sheets, the Twelve-Factor App, and the OpenTelemetry specification.

## Authentication, authorization, and validation failures logged

`info`. The OWASP cheat sheet says application logging should always include security events: input validation failures, authentication successes and failures, authorization failures, session management failures, and application errors. Name them with a fixed vocabulary, such as `authn_login_fail` and `authz_fail`.

## Events written unbuffered to stdout

`info`. A twelve-factor app never routes or stores its own output and doesn't write or manage log files. The platform collects stdout.

## `trace_id` and `span_id` on each record

`info`. A record made while a span is active carries its `TraceId` and `SpanId`. In a non-OTLP format, name the fields `trace_id`, `span_id`, and `trace_flags`, with IDs in lowercase hex.

## Timestamps in ISO 8601 with a UTC offset

`info`. The OWASP Logging Vocabulary logs every date that way for portability.

## `ERROR` only when something went wrong

`info`. OpenTelemetry's severities: ERROR is an error event, something went wrong; WARN is not an error but more important than INFO; INFO says an event happened; DEBUG and TRACE are for debugging, TRACE typically off.

## The exception passed to the log call, not its fields

`info`. Record an exception as the `exception.type`, `exception.message`, and `exception.stacktrace` attributes, by passing the exception instance rather than setting the attributes by hand. `exception.message` can hold sensitive data.
