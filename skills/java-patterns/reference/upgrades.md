# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 27 | G1 is the default collector in every environment, and compact object headers are the default layout | Check memory use and pause times after the upgrade |
| 27 | JVMCI, the `-noclassgc`, `-noverify`, `-verifyremote`, and `-Xverify:none` options, `ThreadPoolExecutor.finalize()`, and the Linux `VFORK` launch mechanism are removed | Drop the options and the `finalize()` override |
| 26 | `Thread.stop()`, the Applet API (`java.applet`, `javax.swing.JApplet`), `jrunscript`, and the Image I/O `finalize()` methods are removed | Interrupt the thread and let it exit |
| 26 | Deep reflection that mutates a `final` field warns by default; a future release will throw | Stop mutating `final` fields; `--enable-final-field-mutation=<module>` allows it where a module still must |
| 25 | `ScopedValue` is final | `ScopedValue` over a `ThreadLocal` for data passed down the call stack |
| 25 | The experimental Graal JIT is removed | Drop the Graal JIT's options |
| 25 | The permission classes only the Security Manager used are deprecated for removal | Remove the permission checks |
| 24 | The Security Manager is permanently disabled. Enabling it at startup is an error, and `System.setSecurityManager` throws `UnsupportedOperationException` | Remove the Security Manager setup; there is no replacement |
| 24 | `synchronized` no longer pins a virtual thread to its carrier while it blocks | Keep `synchronized` in code that runs on virtual threads |
| 24 | JNI use warns, before JNI and the FFM API are restricted by default | `--enable-native-access` for the modules that need it |
| 24 | The first use of a `sun.misc.Unsafe` memory-access method warns, and non-generational ZGC is removed | `VarHandle` or the FFM API |
| 23 | `Thread.suspend`, `Thread.resume`, and `ThreadGroup.stop`, `suspend`, and `resume` are removed | Coordinate threads with interrupts or `java.util.concurrent` |
| 23 | The legacy JRE locale data is removed, so `COMPAT` or `JRE` in `java.locale.providers` no longer works | Use the CLDR data, and update formats and tests that depended on the JRE data |
| 23 | String templates, a preview in 21 and 22, are withdrawn | `String.format`, `formatted`, or a `StringBuilder` |
| 22 | The FFM API, `java.lang.foreign`, is final | It over JNI glue code in C |
| 22 | `Thread.countStackFrames` and `sun.misc.Unsafe.shouldBeInitialized` and `ensureClassInitialized` are removed | Remove the calls |
| 18 | UTF-8 is the default charset, unless `file.encoding` overrides it; `COMPAT` takes it from `native.encoding` | Name the charset where the platform's encoding was intended |
