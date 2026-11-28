# Features

## Final in

Suggest one only when the project's release level is at least its version.

| Final in | Feature                                                                             |
| -------- | ----------------------------------------------------------------------------------- |
| 25       | Compact source files and instance `main` methods, with `IO` in `java.lang`          |
| 25       | Flexible constructor bodies                                                         |
| 25       | Module import declarations                                                          |
| 25       | `ScopedValue`, preferred to `ThreadLocal` for one-way data                          |
| 22       | Unnamed variables and patterns, `_`                                                 |
| 22       | The Foreign Function and Memory API, `java.lang.foreign`, in place of JNI glue code |
| 21       | Virtual threads, `Thread.ofVirtual()` and `Thread.startVirtualThread`               |
| 21       | Record patterns, and pattern matching for `switch`                                  |
| 21       | Sequenced collections, `SequencedCollection`                                        |
| 17       | Sealed classes                                                                      |
| 16       | Records, pattern matching for `instanceof`, and `Stream.toList()`                   |
| 15       | Text blocks                                                                         |
| 14       | Switch expressions                                                                  |
| 10       | `var` for locals, and for lambda parameters since 11                                |

- Still preview in 27: primitive types in patterns, `instanceof`, and `switch`, and structured concurrency (`StructuredTaskScope`).
- String templates were withdrawn. They were preview in 21 and 22 and aren't in 23 or later.
- `Stream.toList()` returns an unmodifiable list, and its implementation type isn't guaranteed.

## Virtual threads

- One JVM can run millions of virtual threads. Think hard before a `ThreadLocal`, and never cache a reusable object such as a `SimpleDateFormat` in one. Use a `ScopedValue` to pass data down.
- `ScopedValue`'s docs prefer it to `ThreadLocal`, whose values live as long as the thread and are costly to inherit.
- On 25, the virtual threads guide names native methods and foreign functions as what still pins a virtual thread to its carrier. The `jdk.VirtualThreadPinned` JFR event reports it.

## Dates and times

- `java.time` classes are immutable and thread-safe. `Instant` is the nearest to `java.util.Date`, and `ZonedDateTime` to `GregorianCalendar`.
- `DateTimeFormatter` is the immutable, thread-safe alternative to `SimpleDateFormat`.
