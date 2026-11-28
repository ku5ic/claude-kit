# java-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Java SE 27 documentation: https://docs.oracle.com/en/java/javase/27/
- Language changes by release: https://docs.oracle.com/en/java/javase/27/language/java-language-changes-release.html
- Release 27 migration guide: https://docs.oracle.com/en/java/javase/27/migrate/index.html
- Deprecated API list: https://docs.oracle.com/en/java/javase/27/docs/api/deprecated-list.html

### Version notes

Checked: 2026-11-28 against https://docs.oracle.com/en/java/javase/27/migrate/index.html

- 27 (September 2026): G1 default everywhere, compact object headers default, JVMCI removed, no API removals. Primitive patterns and structured concurrency still preview.
- 26: `Thread.stop`, applets, and `jrunscript` removed. Final-field mutation warnings.
- 25: compact source files, flexible constructor bodies, module imports, and `ScopedValue` final. Graal JIT removed.
- Not yet guidance here: the LTS releases and their support dates, since the Oracle support roadmap page couldn't be fetched.

## reference/features.md

### Claims

- Final in, language rows, preview and withdrawn features: https://docs.oracle.com/en/java/javase/27/language/java-language-changes-release.html
- Final in, virtual threads: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Thread.html
- Final in, sequenced collections: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/SequencedCollection.html
- Final in, `Stream.toList()`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/stream/Stream.html
- Final in, `ScopedValue`, and Virtual threads, the `ThreadLocal` comparison: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/ScopedValue.html
- Final in, FFM API: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/foreign/package-summary.html
- Still preview, structured concurrency: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/concurrent/StructuredTaskScope.html
- Virtual threads, thread-locals and pinning: https://docs.oracle.com/en/java/javase/25/core/virtual-threads.html
- Dates and times: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/time/package-summary.html and https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/text/SimpleDateFormat.html

## reference/upgrades.md

### Claims

- Removed, 22 through 27: https://docs.oracle.com/en/java/javase/27/migrate/removed-apis.html and https://docs.oracle.com/en/java/javase/27/migrate/removed-tools-components.html
- Removed, applets in 26: https://docs.oracle.com/en/java/javase/26/migrate/significant-changes-jdk-26-release.html
- Removed, Graal JIT in 25: https://docs.oracle.com/en/java/javase/25/migrate/significant-changes-jdk-25.html
- Removed, non-generational ZGC in 24, and Disabled, the Security Manager and `Unsafe` warnings: https://docs.oracle.com/en/java/javase/24/migrate/significant-changes-jdk-24.html
- Disabled or deprecated, `finalize`, `ThreadDeath`, permission classes: https://docs.oracle.com/en/java/javase/27/docs/api/deprecated-list.html
- Warnings, final-field mutation and the 27 defaults: https://docs.oracle.com/en/java/javase/27/migrate/significant-changes-jdk-27-release.html
- Warnings, JNI: https://docs.oracle.com/en/java/javase/24/migrate/significant-changes-jdk-24.html
- Warnings, dynamic agents: https://docs.oracle.com/en/java/javase/21/migrate/significant-changes-jdk-release.html

## reference/anti-patterns.md

### Claims

- `equals` without `hashCode`: https://docs.oracle.com/en/java/javase/25/docs/api/java.base/java/lang/Object.html
- `ObjectInputStream`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/io/ObjectInputStream.html
- `Runtime.exec(String)`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Runtime.html
- `InterruptedException`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Thread.html
- `new BigDecimal(0.1)`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/math/BigDecimal.html
- `==` on boxed `Integer`, `synchronized` on an `Integer`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Integer.html
- A shared `SimpleDateFormat`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/text/SimpleDateFormat.html
- `java.util.Date` in new code: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/time/package-summary.html
- `Optional`, `synchronized` on an `Optional`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/Optional.html
- A `ThreadLocal` cache: https://docs.oracle.com/en/java/javase/25/core/virtual-threads.html
- `finalize()`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Object.html
