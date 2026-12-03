# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: unsafe input (deserialization, `Runtime.exec`), equality and hashing (`equals`, `BigDecimal`, boxed values, `URL`), threads (interrupts, virtual threads, `ThreadLocal`, value-based locks, executors, `ConcurrentHashMap`, synchronized wrappers, `SimpleDateFormat`), collections and streams (`toMap`, unmodifiable lists, `Files.lines`), strings and numbers (locale, `replaceAll`, overflow, `nanoTime`), randomness and ciphers, `Optional`, serialization, and finalization.

## `new ObjectInputStream(in).readObject()` on untrusted data

`failure`. Deserializing untrusted data is inherently dangerous and should be avoided, and no filter is set by default. When it can't be avoided, set an `ObjectInputFilter` that allows only the expected classes.

Enforced by: Find Security Bugs `OBJECT_DESERIALIZATION`, once the plugin is added.

## `Runtime.exec("convert " + file)`

`warning`. Deprecated since 18, since it splits the command on whitespace only, so a filename with a space breaks. Use `exec(String[])` or `ProcessBuilder`.

Enforced by: `javac` `-Xlint:deprecation`, off by default; Find Security Bugs `COMMAND_INJECTION` for a concatenated command.

## `equals` overridden without `hashCode`

`failure`. Equal objects must return the same hash code. Override both.

Enforced by: Error Prone `EqualsHashCode`, on by default.

## `bigDecimal.equals(other)`

`warning`. `equals` compares value and scale, so `2.0` doesn't equal `2.00`. Compare values with `compareTo(...) == 0`.

Enforced by: Error Prone `BigDecimalEquals`, on by default.

## `new BigDecimal(0.1)`

`warning`. The `double` constructor gives the binary value, 0.1000000000000000055511151231257827021181583404541015625. Use `new BigDecimal("0.1")` or `BigDecimal.valueOf(double)`.

Enforced by: Error Prone `BigDecimalLiteralDouble`, on by default.

## `==` on boxed `Integer` values

`warning`. `Integer.valueOf` caches only -128 to 127 for certain, so equal values outside that range can be different objects. Compare with `equals`, or unbox.

Enforced by: Error Prone `BoxedPrimitiveEquality`, on by default.

## `url.equals(other)` or a `Set<URL>`

`warning`. `URL.equals` and `hashCode` resolve host names, so they block on the network. Use `URI`.

Enforced by: Error Prone `URLEqualsHashCode`, on by default.

## An `InterruptedException` caught and dropped

`warning`. A method that throws it clears the interrupted status first. Rethrow it, or call `Thread.currentThread().interrupt()` before going on.

## A pool of virtual threads

`warning`. Virtual threads aren't scarce, so they should never be pooled. Create one per task, and limit concurrency with a `Semaphore`.

## A `ThreadLocal` cache under virtual threads

`warning`. A per-thread cache of reusable objects is fundamentally at odds with virtual threads, which are never reused. Share an immutable object instead, such as a `DateTimeFormatter`, and pass data down with `ScopedValue`.

## `synchronized` on an `Integer`, an `Optional`, or another value-based class

`warning`. Their docs say not to synchronize on them, since a future release may make it fail. Lock on a private object.

Enforced by: `javac` `-Xlint:identity`, on by default; Error Prone `LockOnBoxedPrimitive`, on by default.

## An `ExecutorService` never shut down

`warning`. An unused executor should be shut down so its resources are reclaimed. Since 19, open it in `try`-with-resources, whose `close` waits for submitted tasks.

## `map.computeIfAbsent(k, f)` on a `ConcurrentHashMap` where `f` updates the map

`warning`. The function must not modify the map, and a recursive update throws `IllegalStateException`. Keep the function short and free of map writes.

## Iterating a `Collections.synchronizedList` without locking it

`warning`. Traversal through an `Iterator`, `Spliterator`, or `Stream` needs a manual `synchronized (list)` block.

## A shared `SimpleDateFormat`

`warning`. Date formats aren't synchronized. Use `DateTimeFormatter`, which is immutable and thread-safe.

Enforced by: Error Prone `DateFormatConstant`, on by default.

## `Collectors.toMap(k, v)` on keys that can repeat

`warning`. Duplicate keys throw `IllegalStateException` when the stream runs. Pass a merge function as the third argument.

## Adding to `stream.toList()` or `List.of(...)`

`warning`. Both lists are unmodifiable and throw `UnsupportedOperationException` on a mutator, and `List.of` throws `NullPointerException` on a `null` element. Copy into an `ArrayList` when the list must change.

## `Files.lines(path)` or `Files.walk(dir)` outside `try`-with-resources

`warning`. The stream holds an open file or directory until it's closed. Open it in `try`-with-resources.

## `"TITLE".toLowerCase()` on an identifier or protocol key

`warning`. Case conversion uses the default locale, so it gives `"tıtle"` in a Turkish locale. Pass `Locale.ROOT`.

## `s.replaceAll(regex, userValue)`

`warning`. `\` and `$` in the replacement are special. Wrap a literal replacement in `Matcher.quoteReplacement`.

## `a + b` on `int` or `long` values that can overflow

`warning`. Where overflow must be caught, use `Math.addExact`, `multiplyExact`, and the other `*Exact` methods, which throw `ArithmeticException` on overflow.

## `System.nanoTime() >= start + timeout`

`warning`. The sum can overflow. Compare `System.nanoTime() - start >= timeout`.

## `new Random()` for a token or key

`failure`. `java.util.Random` isn't cryptographically secure. Use `SecureRandom`.

Enforced by: Find Security Bugs `PREDICTABLE_RANDOM`, once the plugin is added.

## `Cipher.getInstance("AES")`

`failure`. Leaving out the mode and padding lets the provider pick defaults that may not meet the application's security needs. Name all three, as in `"AES/GCM/NoPadding"`.

Enforced by: Find Security Bugs `ECB_MODE` and `CIPHER_INTEGRITY`, once the plugin is added.

## An `Optional` field, parameter, or `null` Optional

`warning`. `Optional` is meant as a return type, and a variable of type `Optional` should never be `null`. Don't compare one with `==`; use `isEmpty()` or `isPresent()`, and `orElseThrow()` over `get()`.

Enforced by: Error Prone `NonApiType` for parameters, `NullOptional`, and `OptionalEquality`, each on by default.

## A `Serializable` class with no `serialVersionUID`

`warning`. The computed default depends on compiler details, so a rebuild can break deserialization with `InvalidClassException`. Declare a `private static final long serialVersionUID`.

Enforced by: `javac` `-Xlint:serial`, off by default.

## `finalize()`

`warning`. Finalization is deprecated for removal. Use a `Cleaner`, or `AutoCloseable` with `try`-with-resources.

Enforced by: `javac` `-Xlint:removal`, on by default; Error Prone `Finalize`, on by default.
