# java-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Java SE 27 documentation: https://docs.oracle.com/en/java/javase/27/
- Language changes by release: https://docs.oracle.com/en/java/javase/27/language/java-language-changes-release.html
- Release 27 migration guide: https://docs.oracle.com/en/java/javase/27/migrate/index.html
- Removed APIs and tools: https://docs.oracle.com/en/java/javase/27/migrate/removed-apis.html and https://docs.oracle.com/en/java/javase/27/migrate/removed-tools-components.html
- Deprecated API list: https://docs.oracle.com/en/java/javase/27/docs/api/deprecated-list.html

### Version notes

Checked: 2026-12-20 against https://docs.oracle.com/en/java/javase/27/migrate/index.html

- 27 (September 2026): G1 and compact object headers by default, JVMCI and `ThreadPoolExecutor.finalize()` removed. Primitive patterns, structured concurrency, lazy constants, and PEM still preview; the Vector API still incubating.
- 26: `Thread.stop`, applets, and `jrunscript` removed; final-field mutation warnings.
- 25: compact source files, flexible constructor bodies, module imports, and `ScopedValue` final; the Graal JIT removed.
- LTS releases are 25, 21, 17, 11, and 8, per https://adoptium.net/support/. JDK 28 isn't released.
- Could not verify, since openjdk.org answered 403: the exact GA dates and the JEP pages.

### Claims

- LTS: https://adoptium.net/support/
- Default 27: https://docs.oracle.com/en/java/javase/27/migrate/index.html

## reference/upgrades.md

### Claims

- 27 rows: https://docs.oracle.com/en/java/javase/27/migrate/significant-changes-jdk-27-release.html and https://docs.oracle.com/en/java/javase/27/migrate/removed-tools-components.html
- 26 rows: https://docs.oracle.com/en/java/javase/27/migrate/removed-apis.html, https://docs.oracle.com/en/java/javase/26/migrate/significant-changes-jdk-26-release.html, https://docs.oracle.com/en/java/javase/27/migrate/preparing-final-field-mutation-restrictions.html
- 25, `ScopedValue`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/ScopedValue.html
- 25, Graal JIT: https://docs.oracle.com/en/java/javase/25/migrate/significant-changes-jdk-25.html. The removed-tools page lists the open-source Graal JIT under 16; the 25 page removes Oracle's optional experimental one.
- 25, permission classes: https://docs.oracle.com/en/java/javase/27/migrate/removed-tools-components.html
- 24 rows: https://docs.oracle.com/en/java/javase/24/migrate/significant-changes-jdk-24.html and https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/System.html. Enabling it at startup is an error: https://docs.oracle.com/en/java/javase/24/security/security-manager-is-permanently-disabled.html
- 24, `--enable-native-access`: https://docs.oracle.com/en/java/javase/27/migrate/migrating-from-jdk-8-later-jdk-releases.html
- 23 rows: https://docs.oracle.com/en/java/javase/27/migrate/removed-apis.html and https://docs.oracle.com/en/java/javase/27/migrate/removed-tools-components.html
- 23, string templates: https://docs.oracle.com/en/java/javase/27/language/java-language-changes-release.html
- 22 rows: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/foreign/package-summary.html and https://docs.oracle.com/en/java/javase/27/migrate/removed-tools-components.html
- 18, UTF-8: https://docs.oracle.com/en/java/javase/18/migrate/significant-changes-jdk-release.html and https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/nio/charset/Charset.html

## reference/anti-patterns.md

### Claims

- Deserialization: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/io/ObjectInputStream.html and https://docs.oracle.com/en/java/javase/27/core/addressing-serialization-vulnerabilities.html
- `Runtime.exec(String)`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Runtime.html
- `equals` and `hashCode`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Object.html
- `BigDecimal`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/math/BigDecimal.html
- Boxed `Integer`, value-based locks: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Integer.html and https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/doc-files/ValueBased.html
- `URL`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/net/URL.html
- `InterruptedException`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Thread.html
- Virtual thread pools and `ThreadLocal` caches: https://docs.oracle.com/en/java/javase/27/core/virtual-threads.html
- `ExecutorService`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/concurrent/ExecutorService.html
- `ConcurrentHashMap`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/concurrent/ConcurrentHashMap.html
- Synchronized wrappers: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/Collections.html
- `SimpleDateFormat`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/text/SimpleDateFormat.html
- `toMap`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/stream/Collectors.html
- Unmodifiable lists: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/stream/Stream.html and https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/List.html
- `Files.lines`, `walk`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/nio/file/Files.html
- `toLowerCase`, `replaceAll`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/String.html
- `*Exact`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Math.html
- `nanoTime`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/System.html
- `Random`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/Random.html
- `Cipher`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/javax/crypto/Cipher.html
- `Optional`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/util/Optional.html
- `serialVersionUID`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/io/Serializable.html
- `finalize()`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Object.html
- Error Prone checks: https://errorprone.info/bugpatterns
- Find Security Bugs patterns: https://find-sec-bugs.github.io/bugs.htm
- `javac` lint keys: https://docs.oracle.com/en/java/javase/27/docs/specs/man/javac.html

## reference/practices.md

### Claims

- Preview features and the 27 previews: https://docs.oracle.com/en/java/javase/27/docs/specs/man/java.html and https://docs.oracle.com/en/java/javase/27/migrate/significant-changes-jdk-27-release.html
- `java.time`: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/time/package-summary.html
- Virtual threads: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Thread.html and https://docs.oracle.com/en/java/javase/27/core/virtual-threads.html
- Records: https://docs.oracle.com/en/java/javase/27/docs/api/java.base/java/lang/Record.html

## reference/tooling.md

### Claims

- `javac` lint defaults: https://docs.oracle.com/en/java/javase/27/docs/specs/man/javac.html
- Error Prone 2.54.0: https://github.com/google/error-prone/releases and https://errorprone.info/docs/installation
- SpotBugs 4.10.5: https://github.com/spotbugs/spotbugs/releases and https://spotbugs.readthedocs.io/en/latest/running.html
- Find Security Bugs 1.14.0: https://github.com/find-sec-bugs/find-sec-bugs/releases
- PMD 7.30.0: https://github.com/pmd/pmd/releases, https://docs.pmd-code.org/latest/pmd_userdocs_cli_reference.html, https://maven.apache.org/plugins/maven-pmd-plugin/pmd-mojo.html, https://docs.gradle.org/current/dsl/org.gradle.api.plugins.quality.PmdExtension.html
