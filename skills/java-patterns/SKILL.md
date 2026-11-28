---
name: java-patterns
description: Java patterns for records, pattern matching, virtual threads, java.time, and JDK removals. Load before any edit to a .java file or a Maven or Gradle build, however small, and for Java questions.
---

# Java patterns

Default assumption: Java 27, released September 2026.

- A feature applies only when the project's Java release level has it. The feature table gives the release each became final in.
- Preview features need `--enable-preview` and change between releases. Never suggest one for code that ships without it.
- Spring is spring-boot-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                   | Read                                                     |
| ------------------------------------------------------------------------ | -------------------------------------------------------- |
| Writing a type, a `switch`, a thread, or a feature from a recent release | [reference/features.md](reference/features.md)           |
| Moving to a newer JDK, or calling an API the JDK deprecated              | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Java code                                | [reference/anti-patterns.md](reference/anti-patterns.md) |
