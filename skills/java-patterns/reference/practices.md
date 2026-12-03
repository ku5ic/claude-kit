# Practices

From the Java SE API docs and the virtual threads guide.

## `--enable-preview`

`warning`. A preview feature needs `--enable-preview` and can change between releases. Never suggest one for code that ships without it. Still preview or incubating in 27: primitive types in patterns, `instanceof`, and `switch`; structured concurrency; lazy constants; the Vector API; and PEM encodings.

## `Instant`, `LocalDate`, and `ZonedDateTime` over `java.util.Date` and `Calendar`

`info`. The `java.time` classes are immutable and thread-safe. `Instant` is the closest to `Date`, and `ZonedDateTime` to `GregorianCalendar`; use `LocalDate`, `LocalTime`, and `LocalDateTime` where no time zone is needed.

Enforced by: Error Prone `JavaUtilDate`, on by default.

## `Thread.ofVirtual()` for blocking tasks

`info`. Virtual threads suit tasks that spend most of their time blocked, such as waiting on IO. They aren't faster threads, and aren't meant for long-running CPU work.

## `record Range(int lo, int hi) { Range { ... } }`

`info`. Declare the canonical or compact constructor of a record to validate its arguments or copy mutable components defensively.
