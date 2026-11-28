# Upgrades

What the JDK removed or restricted since 21. Check the project's release level before applying a row.

## Removed

| Removed in | API or tool                                                                                    |
| ---------- | ---------------------------------------------------------------------------------------------- |
| 27         | JVMCI, and the `-noclassgc`, `-noverify`, `-verifyremote`, and `-Xverify:none` options         |
| 27         | `ThreadPoolExecutor.finalize()`                                                                |
| 26         | `Thread.stop()`, `java.applet` and `javax.swing.JApplet`, `jrunscript`, Image I/O `finalize()` |
| 25         | The Graal JIT                                                                                  |
| 24         | Non-generational ZGC                                                                           |
| 23         | `Thread.suspend` and `resume`, `ThreadGroup.stop`, `suspend`, and `resume`                     |
| 22         | `Thread.countStackFrames`, `sun.misc.Unsafe.shouldBeInitialized` and `ensureClassInitialized`  |

## Disabled or deprecated

- The Security Manager has been permanently disabled since 24. Enabling it at startup is an error and installing one at run time throws `UnsupportedOperationException`. Its API stays, does nothing, and is slated for removal. 25 deprecated the permission classes that only it used.
- `Object.finalize()` is deprecated for removal. Use a `Cleaner`, a `PhantomReference`, or a `close` method with `AutoCloseable`. `Runtime.runFinalization()` and `System.runFinalization()` are deprecated since 18.
- `ThreadDeath` is deprecated for removal since 20.
- Since 24, the first use of a `sun.misc.Unsafe` memory-access method prints a warning. Use `VarHandle` or the Foreign Function and Memory API.

## Warnings that come before a restriction

| Since | Warns on                                                                                                                    |
| ----- | --------------------------------------------------------------------------------------------------------------------------- |
| 26    | Deep reflection that mutates a `final` field, set with `--enable-final-field-mutation` and `--illegal-final-field-mutation` |
| 24    | JNI use, before JNI and the FFM API are restricted by default                                                               |
| 21    | Loading an agent into a running JVM                                                                                         |

## Defaults in 27

- G1 is the default collector on every configuration, and compact object headers are on by default.
