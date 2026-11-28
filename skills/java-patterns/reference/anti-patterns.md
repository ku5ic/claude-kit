# Anti-patterns

Severity rubric: `skills/report-format`.

## `equals` overridden without `hashCode`

`failure`. Objects equal by `equals` must return the same hash code, and the docs say to override `hashCode` whenever `equals` is. Override both.

## `ObjectInputStream.readObject` on untrusted data

`failure`. The docs call deserializing untrusted data inherently dangerous and say to avoid it. When it can't be avoided, set an `ObjectInputFilter`.

## `Runtime.exec(String)`

`warning`. Deprecated since 18. It splits the command on whitespace only. Use `exec(String[])` or `ProcessBuilder`.

## An `InterruptedException` caught and dropped

`warning`. A method that throws it clears the interrupted status first. Rethrow it, or call `Thread.currentThread().interrupt()` before returning.

## `new BigDecimal(0.1)`

`warning`. The `double` constructor gives the binary value, 0.1000000000000000055511151231257827021181583404541015625. Use `new BigDecimal("0.1")` or `BigDecimal.valueOf(double)`.

## `==` on boxed `Integer` values

`warning`. `Integer.valueOf` caches only -128 to 127 for certain, so two equal values outside that range can be different objects. Compare with `equals` or unbox.

## A shared `SimpleDateFormat`

`warning`. Date formats aren't synchronized. Use `DateTimeFormatter`, which is immutable and thread-safe.

## `java.util.Date` or `Calendar` in new code

`info`. `java.time` replaces them with immutable types. Use `Instant` or `ZonedDateTime`.

## An `Optional` field, parameter, or `null` Optional

`warning`. `Optional` is meant as a return type, and a variable of type `Optional` must never be null. Don't synchronize on one or compare it with `==`. Use `isEmpty()` or `isPresent()`.

## A `ThreadLocal` cache under virtual threads

`warning`. The virtual threads guide calls a per-thread cache of reusable objects fundamentally at odds with virtual threads. Use a `ScopedValue` for data passed down.

## `finalize()`

`warning`. Finalization is deprecated for removal. Use a `Cleaner` or `AutoCloseable`.

## `synchronized` on an `Integer` or an `Optional`

`warning`. Both are value-based classes, and their docs say not to synchronize on them. Lock on a private object.
